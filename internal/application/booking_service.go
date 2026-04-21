package application

import (
	"time"

	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/domain/booking"
	"negotiation_room_service/internal/persistence/page"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/google/uuid"
)

type BookingService struct {
	bookings postgres.BookingRepository
	slots    postgres.SlotRepository
}

func NewBookingService(bookings postgres.BookingRepository, slots postgres.SlotRepository) *BookingService {
	return &BookingService{
		bookings: bookings,
		slots:    slots,
	}
}

func (s *BookingService) Create(userID, slotID uuid.UUID) (*mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "user id is required")
	}

	if slotID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "slot id is required")
	}

	slotEntity, err := s.slots.GetByID(slotID)
	if err != nil {
		return nil, newAppError(CodeSlotNotFound, "slot not found")
	}

	now := time.Now().UTC()
	if !slotEntity.StartsAt.After(now) {
		return nil, newAppError(CodeInvalidRequest, "cannot book a slot in the past")
	}

	hasActiveBooking, err := s.bookings.HasActiveBySlotID(slotID)
	if err != nil {
		return nil, err
	}
	if hasActiveBooking {
		return nil, ErrSlotAlreadyBooked
	}

	entity := &booking.Booking{
		ID:        uuid.New(),
		UserID:    userID,
		SlotID:    slotID,
		Status:    booking.StatusActive,
		CreatedAt: &now,
	}

	if err := s.bookings.Create(entity); err != nil {
		return nil, err
	}

	return mappers.ToBookingDTO(entity), nil
}

func (s *BookingService) Cancel(userID, bookingID uuid.UUID) (*mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "user id is required")
	}

	if bookingID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "booking id is required")
	}

	entity, err := s.bookings.GetByID(bookingID)
	if err != nil {
		return nil, newAppError(CodeBookingNotFound, "booking not found")
	}

	if entity.UserID != userID {
		return nil, newAppError(CodeForbidden, "cannot cancel another user's booking")
	}

	if entity.Status != booking.StatusCancelled {
		entity.Status = booking.StatusCancelled
	}

	if err := s.bookings.Update(entity); err != nil {
		return nil, err
	}

	return mappers.ToBookingDTO(entity), nil
}

func (s *BookingService) ListMy(userID uuid.UUID) ([]mappers.BookingDTO, error) {
	if userID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "user id is required")
	}

	entities, err := s.bookings.ListByUserAndDate(userID, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	return mappers.ToBookingDTOs(entities), nil
}

func (s *BookingService) ListAll(currentPage page.Page) (*contracts.BookingListResult, error) {
	if currentPage.Offset < 0 || currentPage.Limit < 0 {
		return nil, newAppError(CodeInvalidRequest, "bad page parameters")
	}

	total, err := s.bookings.CountAll()
	if err != nil {
		return nil, err
	}

	entities, err := s.bookings.ListAll(currentPage)
	if err != nil {
		return nil, err
	}

	return &contracts.BookingListResult{
		Bookings: mappers.ToBookingDTOs(entities),
		Total:    total,
	}, nil
}
