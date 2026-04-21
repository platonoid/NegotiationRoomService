package application

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/domain/schedule"
	"negotiation_room_service/internal/domain/slot"
	"negotiation_room_service/internal/persistence/postgres"
)

type ScheduleService struct {
	rooms     postgres.RoomRepository
	schedules postgres.ScheduleRepository
	slots     postgres.SlotRepository
}

func NewScheduleService(
	rooms postgres.RoomRepository,
	schedules postgres.ScheduleRepository,
	slots postgres.SlotRepository,
) *ScheduleService {
	return &ScheduleService{
		rooms:     rooms,
		schedules: schedules,
		slots:     slots,
	}
}

func (s *ScheduleService) Create(request contracts.CreateScheduleRequest) (*mappers.ScheduleDTO, error) {
	if request.RoomID == uuid.Nil {
		return nil, newAppError(CodeInvalidRequest, "room id is required")
	}

	if _, err := s.rooms.GetByID(request.RoomID); err != nil {
		return nil, newAppError(CodeRoomNotFound, "room not found")
	}

	existing, err := s.schedules.GetByRoomID(request.RoomID)
	if err != nil && !errors.Is(err, postgres.ErrNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, ErrScheduleExists
	}

	if len(request.Weekdays) == 0 {
		return nil, newAppError(CodeInvalidRequest, "at least one weekday is required")
	}

	seen := make(map[time.Weekday]struct{}, len(request.Weekdays))
	for _, weekday := range request.Weekdays {
		if weekday < time.Sunday || weekday > time.Saturday {
			return nil, newAppError(CodeInvalidRequest, "weekday is out of range")
		}
		if _, ok := seen[weekday]; ok {
			return nil, newAppError(CodeInvalidRequest, "weekdays must be unique")
		}
		seen[weekday] = struct{}{}
	}

	if err := validateTimeOfDay(request.StartHour, request.StartMinute); err != nil {
		return nil, newAppError(CodeInvalidRequest, err.Error())
	}
	if err := validateTimeOfDay(request.EndHour, request.EndMinute); err != nil {
		return nil, newAppError(CodeInvalidRequest, err.Error())
	}

	startMinutes := request.StartHour*60 + request.StartMinute
	endMinutes := request.EndHour*60 + request.EndMinute
	if endMinutes <= startMinutes {
		return nil, newAppError(CodeInvalidRequest, "schedule end time must be after start time")
	}
	if request.StartMinute%30 != 0 || request.EndMinute%30 != 0 {
		return nil, newAppError(CodeInvalidRequest, "schedule time bounds must align with 30-minute slots")
	}
	if (endMinutes-startMinutes)%30 != 0 {
		return nil, newAppError(CodeInvalidRequest, "schedule range must contain whole 30-minute slots")
	}

	entity := &schedule.Schedule{
		ID:        uuid.New(),
		RoomID:    request.RoomID,
		Weekdays:  slices.Clone(request.Weekdays),
		StartTime: schedule.TimeOfDay{Hour: request.StartHour, Minute: request.StartMinute},
		EndTime:   schedule.TimeOfDay{Hour: request.EndHour, Minute: request.EndMinute},
	}

	if err := s.schedules.Create(entity); err != nil {
		return nil, err
	}

	now := truncateToDayUTC(time.Now().UTC())
	generated, err := generateSlots(*entity, now, now.AddDate(0, 0, 7))
	if err != nil {
		return nil, err
	}

	for i := range generated {
		current := generated[i]
		if err := s.slots.Create(&current); err != nil {
			return nil, err
		}
	}

	return mappers.ToScheduleDTO(entity), nil
}

func (s *ScheduleService) EnsureSlots(roomID uuid.UUID, date time.Time) error {
	scheduleEntity, err := s.schedules.GetByRoomID(roomID)
	if err != nil {
		return err
	}

	dayStart := truncateToDayUTC(date.UTC())
	return s.ensureSlotsForSchedule(*scheduleEntity, dayStart, dayStart.Add(24*time.Hour))
}

func (s *ScheduleService) EnsureUpcomingSlotsWindow(now time.Time) error {
	schedules, err := s.schedules.List()
	if err != nil {
		return err
	}

	windowStart := truncateToDayUTC(now.UTC())
	windowEnd := windowStart.AddDate(0, 0, 7)
	for i := range schedules {
		if err := s.ensureSlotsForSchedule(schedules[i], windowStart, windowEnd); err != nil {
			return err
		}
	}

	return nil
}

func (s *ScheduleService) ensureSlotsForSchedule(entity schedule.Schedule, from, to time.Time) error {
	existing, err := s.slots.ListByScheduleAndRange(entity.ID, from, to)
	if err != nil {
		return err
	}

	generated, err := generateSlots(entity, from, to)
	if err != nil {
		return err
	}

	existingStarts := make(map[time.Time]struct{}, len(existing))
	for _, current := range existing {
		existingStarts[current.StartsAt] = struct{}{}
	}

	for i := range generated {
		if _, ok := existingStarts[generated[i].StartsAt]; ok {
			continue
		}

		current := generated[i]
		if err := s.slots.Create(&current); err != nil {
			return err
		}
	}

	return nil
}

func generateSlots(entity schedule.Schedule, from, to time.Time) ([]slot.Slot, error) {
	from = truncateToDayUTC(from)
	to = truncateToDayUTC(to)
	if !to.After(from) {
		return nil, nil
	}

	if entity.RoomID == uuid.Nil {
		return nil, errors.New("room id is required")
	}

	if entity.ID == uuid.Nil {
		return nil, errors.New("schedule id is required")
	}

	allowedWeekdays := make(map[time.Weekday]struct{}, len(entity.Weekdays))
	for _, weekday := range entity.Weekdays {
		allowedWeekdays[weekday] = struct{}{}
	}

	var generated []slot.Slot
	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		if _, ok := allowedWeekdays[day.Weekday()]; !ok {
			continue
		}

		dayScheduleStart := timeOfDayOnDate(entity.StartTime, day)
		dayScheduleEnd := timeOfDayOnDate(entity.EndTime, day)
		for start := dayScheduleStart; start.Before(dayScheduleEnd); start = start.Add(30 * time.Minute) {
			end := start.Add(30 * time.Minute)
			if end.After(dayScheduleEnd) {
				break
			}

			generated = append(generated, slot.Slot{
				ID:         uuid.New(),
				RoomID:     entity.RoomID,
				ScheduleID: entity.ID,
				StartsAt:   start,
				EndsAt:     end,
			})
		}
	}

	return generated, nil
}

func truncateToDayUTC(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func validateTimeOfDay(hour, minute int) error {
	if hour < 0 || hour > 23 {
		return errors.New("hour must be between 0 and 23")
	}
	if minute < 0 || minute > 59 {
		return errors.New("minute must be between 0 and 59")
	}
	return nil
}

func timeOfDayOnDate(value schedule.TimeOfDay, date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), value.Hour, value.Minute, 0, 0, time.UTC)
}
