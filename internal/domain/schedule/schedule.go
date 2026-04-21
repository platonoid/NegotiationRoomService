package schedule

import (
	"time"

	"github.com/google/uuid"
)

type TimeOfDay struct {
	Hour   int
	Minute int
}

type Schedule struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	Weekdays  []time.Weekday
	StartTime TimeOfDay
	EndTime   TimeOfDay
}
