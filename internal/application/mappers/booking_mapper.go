package mappers

import "negotiation_room_service/internal/domain/booking"

func ToBookingDTO(entity *booking.Booking) *BookingDTO {
	if entity == nil {
		return nil
	}

	return &BookingDTO{
		ID:        entity.ID,
		UserID:    entity.UserID,
		SlotID:    entity.SlotID,
		Status:    entity.Status,
		CreatedAt: entity.CreatedAt,
	}
}

func ToBookingDTOs(entities []booking.Booking) []BookingDTO {
	result := make([]BookingDTO, 0, len(entities))
	for _, entity := range entities {
		dto := ToBookingDTO(&entity)
		if dto != nil {
			result = append(result, *dto)
		}
	}

	return result
}
