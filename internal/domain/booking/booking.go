package booking

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	SlotID    uuid.UUID  `json:"slot_id"`
	Status    Status     `json:"status"`
	CreatedAt *time.Time `json:"created_at"`
}
