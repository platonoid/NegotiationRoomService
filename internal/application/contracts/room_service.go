package contracts

import (
	"negotiation_room_service/internal/application/mappers"
)

type CreateRoomRequest struct {
	Name        string
	Description *string
	Capacity    *int
}

type RoomService interface {
	Create(request CreateRoomRequest) (*mappers.RoomDTO, error)
	List() ([]mappers.RoomDTO, error)
}
