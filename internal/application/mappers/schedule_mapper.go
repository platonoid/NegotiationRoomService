package mappers

import (
	"time"

	"negotiation_room_service/internal/domain/schedule"
)

func ToScheduleDTO(entity *schedule.Schedule) *ScheduleDTO {
	if entity == nil {
		return nil
	}

	daysOfWeek := make([]int, 0, len(entity.Weekdays))
	for _, weekday := range entity.Weekdays {
		daysOfWeek = append(daysOfWeek, weekdayToAPIDay(weekday))
	}

	return &ScheduleDTO{
		ID:         entity.ID,
		RoomID:     entity.RoomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  formatTimeOfDay(entity.StartTime),
		EndTime:    formatTimeOfDay(entity.EndTime),
	}
}

func weekdayToAPIDay(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}

	return int(weekday)
}

func formatTimeOfDay(value schedule.TimeOfDay) string {
	return time.Date(0, 1, 1, value.Hour, value.Minute, 0, 0, time.UTC).Format("15:04")
}
