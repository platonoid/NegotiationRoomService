package contracts

import (
	"time"

	"negotiation_room_service/internal/application/mappers"

	"github.com/google/uuid"
)

type CreateScheduleRequest struct {
	RoomID      uuid.UUID
	Weekdays    []time.Weekday
	StartHour   int
	StartMinute int
	EndHour     int
	EndMinute   int
}

type ScheduleService interface {
	Create(request CreateScheduleRequest) (*mappers.ScheduleDTO, error)
	EnsureSlots(roomID uuid.UUID, date time.Time) error
}
