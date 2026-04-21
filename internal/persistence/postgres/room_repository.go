package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"negotiation_room_service/internal/domain/room"
)

type RoomRepository interface {
	Create(entity *room.Room) error
	GetByID(id uuid.UUID) (*room.Room, error)
	Update(entity *room.Room) error
	Delete(id uuid.UUID) error
	List() ([]room.Room, error)
}

type PGXRoomRepository struct {
	db dbtx
}

func NewRoomRepository(db *pgxpool.Pool) *PGXRoomRepository {
	return &PGXRoomRepository{db: db}
}

func (r *PGXRoomRepository) Create(entity *room.Room) error {
	_, err := r.db.Exec(
		context.Background(),
		`insert into rooms (id, name, description, capacity, created_at) values ($1, $2, $3, $4, $5)`,
		entity.ID,
		entity.Name,
		entity.Description,
		entity.Capacity,
		entity.CreatedAt,
	)

	return err
}

func (r *PGXRoomRepository) GetByID(id uuid.UUID) (*room.Room, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, name, description, capacity, created_at from rooms where id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[roomRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain(), nil
}

func (r *PGXRoomRepository) Update(entity *room.Room) error {
	tag, err := r.db.Exec(
		context.Background(),
		`update rooms set name = $2, description = $3, capacity = $4, created_at = $5 where id = $1`,
		entity.ID,
		entity.Name,
		entity.Description,
		entity.Capacity,
		entity.CreatedAt,
	)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXRoomRepository) Delete(id uuid.UUID) error {
	tag, err := r.db.Exec(context.Background(), `delete from rooms where id = $1`, id)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXRoomRepository) List() ([]room.Room, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, name, description, capacity, created_at from rooms order by name asc`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[roomRow])
	if err != nil {
		return nil, err
	}

	rooms := make([]room.Room, len(items))
	for i, item := range items {
		rooms[i] = *item.toDomain()
	}

	return rooms, nil
}

type roomRow struct {
	ID          uuid.UUID  `db:"id"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	Capacity    *int       `db:"capacity"`
	CreatedAt   *time.Time `db:"created_at"`
}

func (r roomRow) toDomain() *room.Room {
	entity := &room.Room{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
	}

	if r.CreatedAt != nil {
		value := r.CreatedAt.UTC()
		entity.CreatedAt = &value
	}

	return entity
}
