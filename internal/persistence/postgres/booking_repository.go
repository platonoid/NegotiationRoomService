package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"negotiation_room_service/internal/domain/booking"
	"negotiation_room_service/internal/persistence/page"
)

type BookingRepository interface {
	Create(entity *booking.Booking) error
	GetByID(id uuid.UUID) (*booking.Booking, error)
	Update(entity *booking.Booking) error
	Delete(id uuid.UUID) error
	List() ([]booking.Booking, error)
	CountAll() (int, error)
	HasActiveBySlotID(slotID uuid.UUID) (bool, error)
	ListBySlotIDs(slotIDs []uuid.UUID) ([]booking.Booking, error)
	ListByUserAndDate(userID uuid.UUID, now time.Time) ([]booking.Booking, error)
	ListAll(currentPage page.Page) ([]booking.Booking, error)
}

type PGXBookingRepository struct {
	db dbtx
}

func NewBookingRepository(db *pgxpool.Pool) *PGXBookingRepository {
	return &PGXBookingRepository{db: db}
}

func (r *PGXBookingRepository) Create(entity *booking.Booking) error {
	_, err := r.db.Exec(
		context.Background(),
		`insert into bookings (id, user_id, slot_id, status, created_at) values ($1, $2, $3, $4, $5)`,
		entity.ID,
		entity.UserID,
		entity.SlotID,
		entity.Status,
		entity.CreatedAt,
	)

	return err
}

func (r *PGXBookingRepository) GetByID(id uuid.UUID) (*booking.Booking, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, user_id, slot_id, status, created_at from bookings where id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[bookingRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain(), nil
}

func (r *PGXBookingRepository) Update(entity *booking.Booking) error {
	tag, err := r.db.Exec(
		context.Background(),
		`update bookings set user_id = $2, slot_id = $3, status = $4, created_at = $5 where id = $1`,
		entity.ID,
		entity.UserID,
		entity.SlotID,
		entity.Status,
		entity.CreatedAt,
	)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXBookingRepository) Delete(id uuid.UUID) error {
	tag, err := r.db.Exec(context.Background(), `delete from bookings where id = $1`, id)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXBookingRepository) List() ([]booking.Booking, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, user_id, slot_id, status, created_at from bookings order by created_at desc nulls last, id asc`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectBookings(rows)
}

func (r *PGXBookingRepository) CountAll() (int, error) {
	var total int
	if err := r.db.QueryRow(
		context.Background(),
		`select count(*) from bookings`,
	).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (r *PGXBookingRepository) HasActiveBySlotID(slotID uuid.UUID) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(
		context.Background(),
		`select exists(select 1 from bookings where slot_id = $1 and status = $2)`,
		slotID,
		booking.StatusActive,
	).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PGXBookingRepository) ListBySlotIDs(slotIDs []uuid.UUID) ([]booking.Booking, error) {
	if len(slotIDs) == 0 {
		return []booking.Booking{}, nil
	}

	placeholders := make([]string, 0, len(slotIDs))
	args := make([]any, 0, len(slotIDs))
	for i, value := range slotIDs {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		args = append(args, value)
	}

	rows, err := r.db.Query(
		context.Background(),
		fmt.Sprintf(
			`select id, user_id, slot_id, status, created_at from bookings where slot_id in (%s) order by created_at desc nulls last, id asc`,
			strings.Join(placeholders, ", "),
		),
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectBookings(rows)
}

func (r *PGXBookingRepository) ListByUserAndDate(userID uuid.UUID, now time.Time) ([]booking.Booking, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select b.id, b.user_id, b.slot_id, b.status, b.created_at
		from bookings b
		join slots s on s.id = b.slot_id
		where b.user_id = $1 and s.starts_at >= $2
		order by s.starts_at asc, b.id asc`,
		userID,
		now.UTC(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectBookings(rows)
}

func (r *PGXBookingRepository) ListAll(currentPage page.Page) ([]booking.Booking, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, user_id, slot_id, status, created_at from bookings order by created_at desc nulls last, id asc limit $1 offset $2`,
		currentPage.Limit,
		currentPage.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectBookings(rows)
}

func collectBookings(rows pgx.Rows) ([]booking.Booking, error) {
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[bookingRow])
	if err != nil {
		return nil, err
	}

	bookings := make([]booking.Booking, len(items))
	for i, item := range items {
		bookings[i] = *item.toDomain()
	}

	return bookings, nil
}

type bookingRow struct {
	ID        uuid.UUID      `db:"id"`
	UserID    uuid.UUID      `db:"user_id"`
	SlotID    uuid.UUID      `db:"slot_id"`
	Status    booking.Status `db:"status"`
	CreatedAt *time.Time     `db:"created_at"`
}

func (r bookingRow) toDomain() *booking.Booking {
	entity := &booking.Booking{
		ID:     r.ID,
		UserID: r.UserID,
		SlotID: r.SlotID,
		Status: r.Status,
	}

	if r.CreatedAt != nil {
		value := r.CreatedAt.UTC()
		entity.CreatedAt = &value
	}

	return entity
}
