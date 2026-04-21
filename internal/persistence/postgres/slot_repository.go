package postgres

import (
	"context"
	"time"

	"negotiation_room_service/internal/domain/slot"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotRepository interface {
	Create(entity *slot.Slot) error
	GetByID(id uuid.UUID) (*slot.Slot, error)
	Update(entity *slot.Slot) error
	Delete(id uuid.UUID) error
	List() ([]slot.Slot, error)
	ListByRoomAndRange(roomID uuid.UUID, from, to time.Time) ([]slot.Slot, error)
	ListByScheduleAndRange(scheduleID uuid.UUID, from, to time.Time) ([]slot.Slot, error)
}

type PGXSlotRepository struct {
	db dbtx
}

func NewSlotRepository(db *pgxpool.Pool) *PGXSlotRepository {
	return &PGXSlotRepository{db: db}
}

func (r *PGXSlotRepository) Create(entity *slot.Slot) error {
	_, err := r.db.Exec(
		context.Background(),
		`insert into slots (id, room_id, schedule_id, starts_at, ends_at) values ($1, $2, $3, $4, $5)`,
		entity.ID,
		entity.RoomID,
		entity.ScheduleID,
		entity.StartsAt.UTC(),
		entity.EndsAt.UTC(),
	)

	return err
}

func (r *PGXSlotRepository) GetByID(id uuid.UUID) (*slot.Slot, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, schedule_id, starts_at, ends_at from slots where id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[slotRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain(), nil
}

func (r *PGXSlotRepository) Update(entity *slot.Slot) error {
	tag, err := r.db.Exec(
		context.Background(),
		`update slots set room_id = $2, schedule_id = $3, starts_at = $4, ends_at = $5 where id = $1`,
		entity.ID,
		entity.RoomID,
		entity.ScheduleID,
		entity.StartsAt.UTC(),
		entity.EndsAt.UTC(),
	)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXSlotRepository) Delete(id uuid.UUID) error {
	tag, err := r.db.Exec(context.Background(), `delete from slots where id = $1`, id)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXSlotRepository) List() ([]slot.Slot, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, schedule_id, starts_at, ends_at from slots order by starts_at asc`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectSlots(rows)
}

func (r *PGXSlotRepository) ListByRoomAndRange(roomID uuid.UUID, from, to time.Time) ([]slot.Slot, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, schedule_id, starts_at, ends_at from slots where room_id = $1 and starts_at >= $2 and starts_at < $3 order by starts_at asc`,
		roomID,
		from.UTC(),
		to.UTC(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectSlots(rows)
}

func (r *PGXSlotRepository) ListByScheduleAndRange(scheduleID uuid.UUID, from, to time.Time) ([]slot.Slot, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, schedule_id, starts_at, ends_at from slots where schedule_id = $1 and starts_at >= $2 and starts_at < $3 order by starts_at asc`,
		scheduleID,
		from.UTC(),
		to.UTC(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectSlots(rows)
}

func collectSlots(rows pgx.Rows) ([]slot.Slot, error) {
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[slotRow])
	if err != nil {
		return nil, err
	}

	slots := make([]slot.Slot, len(items))
	for i, item := range items {
		slots[i] = *item.toDomain()
	}

	return slots, nil
}

type slotRow struct {
	ID         uuid.UUID `db:"id"`
	RoomID     uuid.UUID `db:"room_id"`
	ScheduleID uuid.UUID `db:"schedule_id"`
	StartsAt   time.Time `db:"starts_at"`
	EndsAt     time.Time `db:"ends_at"`
}

func (r slotRow) toDomain() *slot.Slot {
	return &slot.Slot{
		ID:         r.ID,
		RoomID:     r.RoomID,
		ScheduleID: r.ScheduleID,
		StartsAt:   r.StartsAt.UTC(),
		EndsAt:     r.EndsAt.UTC(),
	}
}
