package application

import (
	"time"

	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/domain/user"
	"negotiation_room_service/internal/persistence/page"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/google/uuid"
)

type UserService struct {
	users     postgres.UserRepository
	rooms     RoomService
	schedules ScheduleService
	slots     SlotService
	bookings  BookingService
}

func NewUserService(
	users postgres.UserRepository,
	rooms RoomService,
	schedules ScheduleService,
	slots SlotService,
	bookings BookingService,
) *UserService {
	return &UserService{
		users:     users,
		rooms:     rooms,
		schedules: schedules,
		slots:     slots,
		bookings:  bookings,
	}
}

func (s *UserService) CreateRoom(userID uuid.UUID, request contracts.CreateRoomRequest) (*mappers.RoomDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleAdmin {
		return nil, ErrForbidden
	}

	return s.rooms.Create(request)
}

func (s *UserService) CreateSchedule(userID uuid.UUID, request contracts.CreateScheduleRequest) (*mappers.ScheduleDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleAdmin {
		return nil, ErrForbidden
	}

	return s.schedules.Create(request)
}

func (s *UserService) ListAllBookings(userID uuid.UUID, currentPage page.Page) (*contracts.BookingListResult, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleAdmin {
		return nil, ErrForbidden
	}

	return s.bookings.ListAll(currentPage)
}

func (s *UserService) ListRooms(userID uuid.UUID) ([]mappers.RoomDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleAdmin && actor.Role != user.RoleUser {
		return nil, ErrForbidden
	}

	return s.rooms.List()
}

func (s *UserService) ListAvailableSlots(userID, roomID uuid.UUID, date time.Time) ([]mappers.SlotDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleAdmin && actor.Role != user.RoleUser {
		return nil, ErrForbidden
	}

	return s.slots.ListAvailableByRoomAndDate(roomID, date)
}

func (s *UserService) CreateBooking(userID, slotID uuid.UUID) (*mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleUser {
		return nil, ErrForbidden
	}

	return s.bookings.Create(userID, slotID)
}

func (s *UserService) CancelBooking(userID, bookingID uuid.UUID) (*mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleUser {
		return nil, ErrForbidden
	}

	return s.bookings.Cancel(userID, bookingID)
}

func (s *UserService) ListMyBookings(userID uuid.UUID) ([]mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	actor, err := s.users.GetByID(userID)
	if err != nil {
		return nil, newAppError(CodeUnauthorized, "unauthorized")
	}
	if actor.Role != user.RoleUser {
		return nil, ErrForbidden
	}

	return s.bookings.ListMy(userID)
}
