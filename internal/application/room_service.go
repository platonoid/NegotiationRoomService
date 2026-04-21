package application

import (
	"time"

	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/domain/room"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/google/uuid"
)

type RoomService struct {
	rooms postgres.RoomRepository
}

func NewRoomService(rooms postgres.RoomRepository) *RoomService {
	return &RoomService{rooms: rooms}
}

func (s *RoomService) Create(request contracts.CreateRoomRequest) (*mappers.RoomDTO, error) {
	if request.Name == "" {
		return nil, newAppError(CodeInvalidRequest, "room name is required")
	}

	if request.Capacity != nil && *request.Capacity <= 0 {
		return nil, newAppError(CodeInvalidRequest, "room capacity must be positive")
	}

	now := time.Now().UTC()
	entity := &room.Room{
		ID:          uuid.New(),
		Name:        request.Name,
		Description: request.Description,
		Capacity:    request.Capacity,
		CreatedAt:   &now,
	}

	if err := s.rooms.Create(entity); err != nil {
		return nil, err
	}

	return mappers.ToRoomDTO(entity), nil
}

func (s *RoomService) List() ([]mappers.RoomDTO, error) {
	entities, err := s.rooms.List()
	if err != nil {
		return nil, err
	}

	return mappers.ToRoomDTOs(entities), nil
}
