package application

import (
	"errors"
	"time"

	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/domain/booking"
	"negotiation_room_service/internal/domain/slot"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/google/uuid"
)

type SlotService struct {
	rooms           postgres.RoomRepository
	schedules       postgres.ScheduleRepository
	slots           postgres.SlotRepository
	bookings        postgres.BookingRepository
	scheduleService ScheduleService
}

func NewSlotService(
	rooms postgres.RoomRepository,
	schedules postgres.ScheduleRepository,
	slots postgres.SlotRepository,
	bookings postgres.BookingRepository,
	scheduleService ScheduleService,
) *SlotService {
	return &SlotService{
		rooms:           rooms,
		schedules:       schedules,
		slots:           slots,
		bookings:        bookings,
		scheduleService: scheduleService,
	}
}

func (s *SlotService) ListAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]mappers.SlotDTO, error) {
	if roomID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "room id is required")
	}

	if _, err := s.rooms.GetByID(roomID); err != nil {
		return nil, newAppError(CodeRoomNotFound, "room not found")
	}

	if _, err := s.schedules.GetByRoomID(roomID); err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			return []mappers.SlotDTO{}, nil
		}
		return nil, err
	}

	if err := s.scheduleService.EnsureSlots(roomID, date.UTC()); err != nil && !errors.Is(err, postgres.ErrNotFound) {
		return nil, err
	}

	dayStart := truncateToDayUTC(date.UTC())
	slots, err := s.slots.ListByRoomAndRange(roomID, dayStart, dayStart.Add(24*time.Hour))
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	futureSlots := make([]slot.Slot, 0, len(slots))
	slotIDs := make([]uuid.UUID, 0, len(slots))
	for _, current := range slots {
		if !current.StartsAt.After(now) {
			continue
		}

		futureSlots = append(futureSlots, current)
		slotIDs = append(slotIDs, current.ID)
	}

	activeBookings, err := s.bookings.ListBySlotIDs(slotIDs)
	if err != nil {
		return nil, err
	}

	bookedBySlot := make(map[uuid.UUID]struct{}, len(activeBookings))
	for _, current := range activeBookings {
		if current.Status == booking.StatusActive {
			bookedBySlot[current.SlotID] = struct{}{}
		}
	}

	availableSlots := make([]slot.Slot, 0, len(futureSlots))
	for _, current := range futureSlots {
		if _, booked := bookedBySlot[current.ID]; booked {
			continue
		}

		availableSlots = append(availableSlots, current)
	}

	return mappers.ToSlotDTOs(availableSlots), nil
}
