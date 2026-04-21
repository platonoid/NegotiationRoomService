//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/auth"
	"negotiation_room_service/internal/domain/user"
	"negotiation_room_service/internal/persistence/postgres"
	presentationhttp "negotiation_room_service/internal/presentation/http"
	"negotiation_room_service/internal/testutil"
)

type testApp struct {
	server *presentationhttp.Server
}

type tokenResponse struct {
	Token string `json:"token"`
}

type roomResponse struct {
	Room *mappers.RoomDTO `json:"room"`
}

type slotsResponse struct {
	Slots []mappers.SlotDTO `json:"slots"`
}

type bookingResponse struct {
	Booking *mappers.BookingDTO `json:"booking"`
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()

	pool := testutil.OpenTestPool(t)

	userRepo := postgres.NewUserRepository(pool)
	roomRepo := postgres.NewRoomRepository(pool)
	scheduleRepo := postgres.NewScheduleRepository(pool)
	slotRepo := postgres.NewSlotRepository(pool)
	bookingRepo := postgres.NewBookingRepository(pool)

	if err := userRepo.Create(user.New(auth.DummyAdminID, "admin@example.com", "", user.RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	if err := userRepo.Create(user.New(auth.DummyUserID, "user@example.com", "", user.RoleUser)); err != nil {
		t.Fatal(err)
	}

	roomService := application.NewRoomService(roomRepo)
	scheduleService := application.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := application.NewSlotService(roomRepo, scheduleRepo, slotRepo, bookingRepo, *scheduleService)
	bookingService := application.NewBookingService(bookingRepo, slotRepo)
	userService := application.NewUserService(userRepo, *roomService, *scheduleService, *slotService, *bookingService)

	return &testApp{
		server: presentationhttp.NewServer(userService),
	}
}

func performRequest(handler http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}

	request := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestInfoEndpointReturns200(t *testing.T) {
	app := newTestApp(t)

	recorder := performRequest(app.server.Handler(), http.MethodGet, "/_info", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func TestDummyLoginReturnsToken(t *testing.T) {
	app := newTestApp(t)

	recorder := performRequest(app.server.Handler(), http.MethodPost, "/dummyLogin", map[string]any{"role": "admin"}, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	var response tokenResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Token == "" {
		t.Fatal("expected token")
	}
}

func TestBookingFlowE2E(t *testing.T) {
	app := newTestApp(t)
	handler := app.server.Handler()

	adminToken, _, err := auth.CreateDummyToken(auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	userToken, _, err := auth.CreateDummyToken(auth.RoleUser)
	if err != nil {
		t.Fatal(err)
	}

	createRoom := performRequest(handler, http.MethodPost, "/rooms/create", map[string]any{"name": "Room 1"}, adminToken)
	if createRoom.Code != http.StatusCreated {
		t.Fatalf("create room expected 201, got %d: %s", createRoom.Code, createRoom.Body.String())
	}

	var roomResp roomResponse
	_ = json.Unmarshal(createRoom.Body.Bytes(), &roomResp)

	targetDate := time.Now().UTC().Add(24 * time.Hour)
	apiWeekday := int(targetDate.Weekday())
	if apiWeekday == 0 {
		apiWeekday = 7
	}

	createSchedule := performRequest(handler, http.MethodPost, "/rooms/"+roomResp.Room.ID.String()+"/schedule/create", map[string]any{
		"roomId":     roomResp.Room.ID,
		"daysOfWeek": []int{apiWeekday},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	if createSchedule.Code != http.StatusCreated {
		t.Fatalf("create schedule expected 201, got %d: %s", createSchedule.Code, createSchedule.Body.String())
	}

	listSlots := performRequest(handler, http.MethodGet, "/rooms/"+roomResp.Room.ID.String()+"/slots/list?date="+targetDate.Format("2006-01-02"), nil, userToken)
	if listSlots.Code != http.StatusOK {
		t.Fatalf("list slots expected 200, got %d: %s", listSlots.Code, listSlots.Body.String())
	}

	var slotsResp slotsResponse
	_ = json.Unmarshal(listSlots.Body.Bytes(), &slotsResp)
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected available slots")
	}

	createBooking := performRequest(handler, http.MethodPost, "/bookings/create", map[string]any{"slotId": slotsResp.Slots[0].ID}, userToken)
	if createBooking.Code != http.StatusCreated {
		t.Fatalf("create booking expected 201, got %d: %s", createBooking.Code, createBooking.Body.String())
	}
}

func TestBookingCancelE2E(t *testing.T) {
	app := newTestApp(t)
	handler := app.server.Handler()

	adminToken, _, _ := auth.CreateDummyToken(auth.RoleAdmin)
	userToken, _, _ := auth.CreateDummyToken(auth.RoleUser)

	createRoom := performRequest(handler, http.MethodPost, "/rooms/create", map[string]any{"name": "Room 2"}, adminToken)
	var roomResp roomResponse
	_ = json.Unmarshal(createRoom.Body.Bytes(), &roomResp)

	targetDate := time.Now().UTC().Add(24 * time.Hour)
	apiWeekday := int(targetDate.Weekday())
	if apiWeekday == 0 {
		apiWeekday = 7
	}

	createSchedule := performRequest(handler, http.MethodPost, "/rooms/"+roomResp.Room.ID.String()+"/schedule/create", map[string]any{
		"roomId":     roomResp.Room.ID,
		"daysOfWeek": []int{apiWeekday},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, adminToken)
	if createSchedule.Code != http.StatusCreated {
		t.Fatalf("create schedule expected 201, got %d: %s", createSchedule.Code, createSchedule.Body.String())
	}

	listSlots := performRequest(handler, http.MethodGet, "/rooms/"+roomResp.Room.ID.String()+"/slots/list?date="+targetDate.Format("2006-01-02"), nil, userToken)
	if listSlots.Code != http.StatusOK {
		t.Fatalf("list slots expected 200, got %d: %s", listSlots.Code, listSlots.Body.String())
	}
	var slotsResp slotsResponse
	_ = json.Unmarshal(listSlots.Body.Bytes(), &slotsResp)
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected available slots")
	}

	createBooking := performRequest(handler, http.MethodPost, "/bookings/create", map[string]any{"slotId": slotsResp.Slots[0].ID}, userToken)
	if createBooking.Code != http.StatusCreated {
		t.Fatalf("create booking expected 201, got %d: %s", createBooking.Code, createBooking.Body.String())
	}
	var bookingResp bookingResponse
	_ = json.Unmarshal(createBooking.Body.Bytes(), &bookingResp)

	cancelBooking := performRequest(handler, http.MethodPost, "/bookings/"+bookingResp.Booking.ID.String()+"/cancel", nil, userToken)
	if cancelBooking.Code != http.StatusOK {
		t.Fatalf("cancel booking expected 200, got %d: %s", cancelBooking.Code, cancelBooking.Body.String())
	}

	var cancelled bookingResponse
	_ = json.Unmarshal(cancelBooking.Body.Bytes(), &cancelled)
	if cancelled.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status, got %s", cancelled.Booking.Status)
	}

	cancelAgain := performRequest(handler, http.MethodPost, "/bookings/"+bookingResp.Booking.ID.String()+"/cancel", nil, userToken)
	if cancelAgain.Code != http.StatusOK {
		t.Fatalf("second cancel expected 200, got %d", cancelAgain.Code)
	}
}
