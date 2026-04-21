package mappers

import (
	"time"

	"negotiation_room_service/internal/domain/booking"

	"github.com/google/uuid"
)

type RoomDTO struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Capacity    *int       `json:"capacity,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

type ScheduleDTO struct {
	ID         uuid.UUID `json:"id"`
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

type SlotDTO struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type BookingDTO struct {
	ID        uuid.UUID      `json:"id"`
	SlotID    uuid.UUID      `json:"slotId"`
	UserID    uuid.UUID      `json:"userId"`
	Status    booking.Status `json:"status"`
	CreatedAt *time.Time     `json:"createdAt,omitempty"`
}
