package contracts

import (
	"negotiation_room_service/internal/application/mappers"
	"negotiation_room_service/internal/persistence/page"

	"github.com/google/uuid"
)

type BookingListResult struct {
	Bookings []mappers.BookingDTO
	Total    int
}

type BookingService interface {
	Create(userID, slotID uuid.UUID) (*mappers.BookingDTO, error)
	Cancel(userID, bookingID uuid.UUID) (*mappers.BookingDTO, error)
	ListMy(userID uuid.UUID) ([]mappers.BookingDTO, error)
	ListAll(page page.Page) (*BookingListResult, error)
}
