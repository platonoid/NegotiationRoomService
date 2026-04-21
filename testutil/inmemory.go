package testutil

import (
	"sort"
	"sync"
	"time"

	"negotiation_room_service/internal/domain/booking"
	"negotiation_room_service/internal/domain/room"
	"negotiation_room_service/internal/domain/schedule"
	"negotiation_room_service/internal/domain/slot"
	"negotiation_room_service/internal/domain/user"
	"negotiation_room_service/internal/persistence/page"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/google/uuid"
)

type InMemoryUserRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]user.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{items: map[uuid.UUID]user.User{}}
}

func (r *InMemoryUserRepository) Create(entity *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryUserRepository) GetByID(id uuid.UUID) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entity, ok := r.items[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	copy := entity
	return &copy, nil
}

func (r *InMemoryUserRepository) Update(entity *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[entity.ID]; !ok {
		return postgres.ErrNotFound
	}
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryUserRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return postgres.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *InMemoryUserRepository) List() ([]user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]user.User, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	return result, nil
}

type InMemoryRoomRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]room.Room
}

func NewInMemoryRoomRepository() *InMemoryRoomRepository {
	return &InMemoryRoomRepository{items: map[uuid.UUID]room.Room{}}
}

func (r *InMemoryRoomRepository) Create(entity *room.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryRoomRepository) GetByID(id uuid.UUID) (*room.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entity, ok := r.items[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	copy := entity
	return &copy, nil
}

func (r *InMemoryRoomRepository) Update(entity *room.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[entity.ID]; !ok {
		return postgres.ErrNotFound
	}
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryRoomRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return postgres.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *InMemoryRoomRepository) List() ([]room.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]room.Room, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	return result, nil
}

type InMemoryScheduleRepository struct {
	mu     sync.RWMutex
	items  map[uuid.UUID]schedule.Schedule
	byRoom map[uuid.UUID]uuid.UUID
}

func NewInMemoryScheduleRepository() *InMemoryScheduleRepository {
	return &InMemoryScheduleRepository{
		items:  map[uuid.UUID]schedule.Schedule{},
		byRoom: map[uuid.UUID]uuid.UUID{},
	}
}

func (r *InMemoryScheduleRepository) Create(entity *schedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[entity.ID] = *entity
	r.byRoom[entity.RoomID] = entity.ID
	return nil
}

func (r *InMemoryScheduleRepository) GetByID(id uuid.UUID) (*schedule.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entity, ok := r.items[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	copy := entity
	return &copy, nil
}

func (r *InMemoryScheduleRepository) GetByRoomID(roomID uuid.UUID) (*schedule.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byRoom[roomID]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	entity := r.items[id]
	copy := entity
	return &copy, nil
}

func (r *InMemoryScheduleRepository) Update(entity *schedule.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[entity.ID]; !ok {
		return postgres.ErrNotFound
	}
	r.items[entity.ID] = *entity
	r.byRoom[entity.RoomID] = entity.ID
	return nil
}

func (r *InMemoryScheduleRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	entity, ok := r.items[id]
	if !ok {
		return postgres.ErrNotFound
	}
	delete(r.items, id)
	delete(r.byRoom, entity.RoomID)
	return nil
}

func (r *InMemoryScheduleRepository) List() ([]schedule.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]schedule.Schedule, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	return result, nil
}

type InMemorySlotRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]slot.Slot
}

func NewInMemorySlotRepository() *InMemorySlotRepository {
	return &InMemorySlotRepository{items: map[uuid.UUID]slot.Slot{}}
}

func (r *InMemorySlotRepository) Create(entity *slot.Slot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemorySlotRepository) GetByID(id uuid.UUID) (*slot.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entity, ok := r.items[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	copy := entity
	return &copy, nil
}

func (r *InMemorySlotRepository) Update(entity *slot.Slot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[entity.ID]; !ok {
		return postgres.ErrNotFound
	}
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemorySlotRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return postgres.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *InMemorySlotRepository) List() ([]slot.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]slot.Slot, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

func (r *InMemorySlotRepository) ListByRoomAndRange(roomID uuid.UUID, from, to time.Time) ([]slot.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []slot.Slot
	for _, entity := range r.items {
		if entity.RoomID == roomID && !entity.StartsAt.Before(from) && entity.StartsAt.Before(to) {
			result = append(result, entity)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

func (r *InMemorySlotRepository) ListByScheduleAndRange(scheduleID uuid.UUID, from, to time.Time) ([]slot.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []slot.Slot
	for _, entity := range r.items {
		if entity.ScheduleID == scheduleID && !entity.StartsAt.Before(from) && entity.StartsAt.Before(to) {
			result = append(result, entity)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

type InMemoryBookingRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]booking.Booking
}

func NewInMemoryBookingRepository() *InMemoryBookingRepository {
	return &InMemoryBookingRepository{items: map[uuid.UUID]booking.Booking{}}
}

func (r *InMemoryBookingRepository) Create(entity *booking.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryBookingRepository) GetByID(id uuid.UUID) (*booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entity, ok := r.items[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	copy := entity
	return &copy, nil
}

func (r *InMemoryBookingRepository) Update(entity *booking.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[entity.ID]; !ok {
		return postgres.ErrNotFound
	}
	r.items[entity.ID] = *entity
	return nil
}

func (r *InMemoryBookingRepository) Delete(id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return postgres.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *InMemoryBookingRepository) List() ([]booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]booking.Booking, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	return result, nil
}

func (r *InMemoryBookingRepository) CountAll() (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items), nil
}

func (r *InMemoryBookingRepository) HasActiveBySlotID(slotID uuid.UUID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, entity := range r.items {
		if entity.SlotID == slotID && entity.Status == booking.StatusActive {
			return true, nil
		}
	}
	return false, nil
}

func (r *InMemoryBookingRepository) ListBySlotIDs(slotIDs []uuid.UUID) ([]booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	set := map[uuid.UUID]struct{}{}
	for _, id := range slotIDs {
		set[id] = struct{}{}
	}
	var result []booking.Booking
	for _, entity := range r.items {
		if _, ok := set[entity.SlotID]; ok {
			result = append(result, entity)
		}
	}
	return result, nil
}

func (r *InMemoryBookingRepository) ListByUserAndDate(userID uuid.UUID, now time.Time) ([]booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []booking.Booking
	for _, entity := range r.items {
		if entity.UserID == userID {
			result = append(result, entity)
		}
	}
	return result, nil
}

func (r *InMemoryBookingRepository) ListAll(currentPage page.Page) ([]booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]booking.Booking, 0, len(r.items))
	for _, entity := range r.items {
		result = append(result, entity)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID.String() < result[j].ID.String() })
	if currentPage.Offset >= len(result) {
		return []booking.Booking{}, nil
	}
	end := currentPage.Offset + currentPage.Limit
	if end > len(result) {
		end = len(result)
	}
	return result[currentPage.Offset:end], nil
}
