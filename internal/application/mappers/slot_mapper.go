package mappers

import "negotiation_room_service/internal/domain/slot"

func ToSlotDTO(entity slot.Slot) SlotDTO {
	return SlotDTO{
		ID:     entity.ID,
		RoomID: entity.RoomID,
		Start:  entity.StartsAt,
		End:    entity.EndsAt,
	}
}

func ToSlotDTOs(entities []slot.Slot) []SlotDTO {
	result := make([]SlotDTO, 0, len(entities))
	for _, entity := range entities {
		result = append(result, ToSlotDTO(entity))
	}

	return result
}
