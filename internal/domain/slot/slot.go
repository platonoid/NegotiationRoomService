package slot

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	ScheduleID uuid.UUID
	StartsAt   time.Time
	EndsAt     time.Time
}
