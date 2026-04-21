package mappers

import "negotiation_room_service/internal/domain/room"

func ToRoomDTO(entity *room.Room) *RoomDTO {
	if entity == nil {
		return nil
	}

	return &RoomDTO{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Capacity:    entity.Capacity,
		CreatedAt:   entity.CreatedAt,
	}
}

func ToRoomDTOs(entities []room.Room) []RoomDTO {
	result := make([]RoomDTO, 0, len(entities))
	for _, entity := range entities {
		dto := ToRoomDTO(&entity)
		if dto != nil {
			result = append(result, *dto)
		}
	}

	return result
}
