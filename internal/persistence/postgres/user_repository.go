package postgres

import (
	"context"
	"time"

	"negotiation_room_service/internal/domain/user"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(entity *user.User) error
	GetByID(id uuid.UUID) (*user.User, error)
	Update(entity *user.User) error
	Delete(id uuid.UUID) error
	List() ([]user.User, error)
}

type PGXUserRepository struct {
	db dbtx
}

func NewUserRepository(db *pgxpool.Pool) *PGXUserRepository {
	return &PGXUserRepository{db: db}
}

func (r *PGXUserRepository) Create(entity *user.User) error {
	_, err := r.db.Exec(
		context.Background(),
		`insert into users (id, email, password_hash, role, registered_at) values ($1, $2, $3, $4, $5)`,
		entity.ID,
		entity.Email,
		entity.PasswordHash,
		entity.Role,
		entity.RegisteredAt,
	)

	return err
}

func (r *PGXUserRepository) GetByID(id uuid.UUID) (*user.User, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, email, password_hash, role, registered_at from users where id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[userRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain(), nil
}

func (r *PGXUserRepository) Update(entity *user.User) error {
	tag, err := r.db.Exec(
		context.Background(),
		`update users set email = $2, password_hash = $3, role = $4, registered_at = $5 where id = $1`,
		entity.ID,
		entity.Email,
		entity.PasswordHash,
		entity.Role,
		entity.RegisteredAt,
	)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXUserRepository) Delete(id uuid.UUID) error {
	tag, err := r.db.Exec(context.Background(), `delete from users where id = $1`, id)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXUserRepository) List() ([]user.User, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, email, password_hash, role, registered_at from users order by registered_at desc nulls last, id asc`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[userRow])
	if err != nil {
		return nil, err
	}

	users := make([]user.User, len(items))
	for i, item := range items {
		users[i] = *item.toDomain()
	}

	return users, nil
}

type userRow struct {
	ID           uuid.UUID  `db:"id"`
	Email        string     `db:"email"`
	PasswordHash string     `db:"password_hash"`
	Role         user.Role  `db:"role"`
	RegisteredAt *time.Time `db:"registered_at"`
}

func (r userRow) toDomain() *user.User {
	entity := &user.User{
		ID:           r.ID,
		Email:        r.Email,
		PasswordHash: r.PasswordHash,
		Role:         r.Role,
	}

	if r.RegisteredAt != nil {
		value := r.RegisteredAt.UTC()
		entity.RegisteredAt = &value
	}

	return entity
}
