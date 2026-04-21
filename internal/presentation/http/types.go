package http

import (
	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/application/mappers"

	"github.com/google/uuid"
)

type dummyLoginRequest struct {
	Role string `json:"role"`
}

type createRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type createScheduleRequest struct {
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

type createBookingRequest struct {
	SlotID uuid.UUID `json:"slotId"`
}

type tokenResponse struct {
	Token string `json:"token"`
}

type roomsResponse struct {
	Rooms []mappers.RoomDTO `json:"rooms"`
}

type roomResponse struct {
	Room *mappers.RoomDTO `json:"room"`
}

type scheduleResponse struct {
	Schedule *mappers.ScheduleDTO `json:"schedule"`
}

type slotsResponse struct {
	Slots []mappers.SlotDTO `json:"slots"`
}

type bookingResponse struct {
	Booking *mappers.BookingDTO `json:"booking"`
}

type bookingsResponse struct {
	Bookings   []mappers.BookingDTO `json:"bookings"`
	Pagination *paginationResponse  `json:"pagination,omitempty"`
}

type paginationResponse struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type errorResponse struct {
	Error struct {
		Code    application.ErrorCode `json:"code"`
		Message string                `json:"message"`
	} `json:"error"`
}

type authContext struct {
	UserID uuid.UUID
	Role   string
}
