package http

import (
	"encoding/json"
	"net/http"
	"time"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/auth"
	"negotiation_room_service/internal/persistence/page"

	"github.com/google/uuid"
)

type Server struct {
	mux         *http.ServeMux
	userService contracts.UserService
}

func NewServer(userService contracts.UserService) *Server {
	mux := http.NewServeMux()
	server := &Server{
		mux:         mux,
		userService: userService,
	}

	mux.HandleFunc("GET /_info", server.handleInfo)
	mux.HandleFunc("POST /dummyLogin", server.handleDummyLogin)
	mux.HandleFunc("GET /rooms/list", server.requireAuth(server.handleListRooms))
	mux.HandleFunc("POST /rooms/create", server.requireAuth(server.handleCreateRoom))
	mux.HandleFunc("POST /rooms/{roomId}/schedule/create", server.requireAuth(server.handleCreateSchedule))
	mux.HandleFunc("GET /rooms/{roomId}/slots/list", server.requireAuth(server.handleListSlots))
	mux.HandleFunc("POST /bookings/create", server.requireAuth(server.handleCreateBooking))
	mux.HandleFunc("GET /bookings/list", server.requireAuth(server.handleListBookings))
	mux.HandleFunc("GET /bookings/my", server.requireAuth(server.handleListMyBookings))
	mux.HandleFunc("POST /bookings/{bookingId}/cancel", server.requireAuth(server.handleCancelBooking))

	return server
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleInfo(writer http.ResponseWriter, request *http.Request) {
	writer.WriteHeader(http.StatusOK)
}

func (s *Server) handleDummyLogin(writer http.ResponseWriter, request *http.Request) {
	var body dummyLoginRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	role := body.Role
	if role != auth.RoleAdmin && role != auth.RoleUser {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	token, _, err := auth.CreateDummyToken(role)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	writeJSON(writer, http.StatusOK, tokenResponse{Token: token})
}

func (s *Server) handleListRooms(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	rooms, err := s.userService.ListRooms(currentAuth(request).UserID)
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, roomsResponse{Rooms: rooms})
}

func (s *Server) handleCreateRoom(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	var body createRoomRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	roomDTO, err := s.userService.CreateRoom(currentAuth(request).UserID, contracts.CreateRoomRequest{
		Name:        body.Name,
		Description: body.Description,
		Capacity:    body.Capacity,
	})
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, roomResponse{Room: roomDTO})
}

func (s *Server) handleCreateSchedule(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	roomID, err := parseUUIDPath(request, "roomId")
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	var body createScheduleRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}
	if body.RoomID == uuid.Nil || body.RoomID != roomID {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	weekdays := make([]time.Weekday, 0, len(body.DaysOfWeek))
	for _, current := range body.DaysOfWeek {
		weekday, err := apiWeekdayToGo(current)
		if err != nil {
			writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
			return
		}
		weekdays = append(weekdays, weekday)
	}

	startHour, startMinute, err := parseScheduleTime(body.StartTime)
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	endHour, endMinute, err := parseScheduleTime(body.EndTime)
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	scheduleDTO, err := s.userService.CreateSchedule(currentAuth(request).UserID, contracts.CreateScheduleRequest{
		RoomID:      roomID,
		Weekdays:    weekdays,
		StartHour:   startHour,
		StartMinute: startMinute,
		EndHour:     endHour,
		EndMinute:   endMinute,
	})
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, scheduleResponse{Schedule: scheduleDTO})
}

func (s *Server) handleListSlots(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	roomID, err := parseUUIDPath(request, "roomId")
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	dateValue := request.URL.Query().Get("date")
	if dateValue == "" {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	slots, err := s.userService.ListAvailableSlots(currentAuth(request).UserID, roomID, date)
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, slotsResponse{Slots: slots})
}

func (s *Server) handleCreateBooking(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	var body createBookingRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	bookingDTO, err := s.userService.CreateBooking(currentAuth(request).UserID, body.SlotID)
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusCreated, bookingResponse{Booking: bookingDTO})
}

func (s *Server) handleListBookings(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	pageNumber, pageSize, err := parsePage(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	result, err := s.userService.ListAllBookings(currentAuth(request).UserID, page.Page{
		Limit:  pageSize,
		Offset: (pageNumber - 1) * pageSize,
	})
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, bookingsResponse{
		Bookings: result.Bookings,
		Pagination: &paginationResponse{
			Page:     pageNumber,
			PageSize: pageSize,
			Total:    result.Total,
		},
	})
}

func (s *Server) handleListMyBookings(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	bookings, err := s.userService.ListMyBookings(currentAuth(request).UserID)
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, bookingsResponse{Bookings: bookings})
}

func (s *Server) handleCancelBooking(writer http.ResponseWriter, request *http.Request) {
	if s.userService == nil {
		writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
		return
	}

	bookingID, err := parseUUIDPath(request, "bookingId")
	if err != nil {
		writeError(writer, http.StatusBadRequest, application.CodeInvalidRequest, "invalid request")
		return
	}

	bookingDTO, err := s.userService.CancelBooking(currentAuth(request).UserID, bookingID)
	if err != nil {
		writeAppError(writer, err)
		return
	}

	writeJSON(writer, http.StatusOK, bookingResponse{Booking: bookingDTO})
}
