package contracts

import (
	"time"

	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/persistence/page"

	"github.com/google/uuid"
)

type UserService interface {
	CreateRoom(userID uuid.UUID, request CreateRoomRequest) (*mappers.RoomDTO, error)
	CreateSchedule(userID uuid.UUID, request CreateScheduleRequest) (*mappers.ScheduleDTO, error)
	ListAllBookings(userID uuid.UUID, page page.Page) (*BookingListResult, error)
	ListRooms(userID uuid.UUID) ([]mappers.RoomDTO, error)
	ListAvailableSlots(userID, roomID uuid.UUID, date time.Time) ([]mappers.SlotDTO, error)
	CreateBooking(userID, slotID uuid.UUID) (*mappers.BookingDTO, error)
	CancelBooking(userID, bookingID uuid.UUID) (*mappers.BookingDTO, error)
	ListMyBookings(userID uuid.UUID) ([]mappers.BookingDTO, error)
}
