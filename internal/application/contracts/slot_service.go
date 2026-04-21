package contracts

import (
	"time"

	"negotiation_room_service/internal/application/mappers"

	"github.com/google/uuid"
)

type SlotService interface {
	ListAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]mappers.SlotDTO, error)
}
