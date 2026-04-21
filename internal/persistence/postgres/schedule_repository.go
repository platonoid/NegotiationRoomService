package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"negotiation_room_service/internal/domain/schedule"
)

type ScheduleRepository interface {
	Create(entity *schedule.Schedule) error
	GetByID(id uuid.UUID) (*schedule.Schedule, error)
	GetByRoomID(roomID uuid.UUID) (*schedule.Schedule, error)
	Update(entity *schedule.Schedule) error
	Delete(id uuid.UUID) error
	List() ([]schedule.Schedule, error)
}

type PGXScheduleRepository struct {
	db dbtx
}

func NewScheduleRepository(db *pgxpool.Pool) *PGXScheduleRepository {
	return &PGXScheduleRepository{db: db}
}

func (r *PGXScheduleRepository) Create(entity *schedule.Schedule) error {
	_, err := r.db.Exec(
		context.Background(),
		`insert into schedules (id, room_id, days_of_week, start_time, end_time) values ($1, $2, $3, $4, $5)`,
		entity.ID,
		entity.RoomID,
		weekdaysToAPIDays(entity.Weekdays),
		formatTimeOfDay(entity.StartTime),
		formatTimeOfDay(entity.EndTime),
	)

	return err
}

func (r *PGXScheduleRepository) GetByID(id uuid.UUID) (*schedule.Schedule, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, days_of_week, start_time, end_time from schedules where id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[scheduleRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain()
}

func (r *PGXScheduleRepository) GetByRoomID(roomID uuid.UUID) (*schedule.Schedule, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, days_of_week, start_time, end_time from schedules where room_id = $1`,
		roomID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[scheduleRow])
	if err != nil {
		return nil, notFound(err)
	}

	return item.toDomain()
}

func (r *PGXScheduleRepository) Update(entity *schedule.Schedule) error {
	tag, err := r.db.Exec(
		context.Background(),
		`update schedules set room_id = $2, days_of_week = $3, start_time = $4, end_time = $5 where id = $1`,
		entity.ID,
		entity.RoomID,
		weekdaysToAPIDays(entity.Weekdays),
		formatTimeOfDay(entity.StartTime),
		formatTimeOfDay(entity.EndTime),
	)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXScheduleRepository) Delete(id uuid.UUID) error {
	tag, err := r.db.Exec(context.Background(), `delete from schedules where id = $1`, id)
	if err != nil {
		return err
	}

	return deleteResult(tag)
}

func (r *PGXScheduleRepository) List() ([]schedule.Schedule, error) {
	rows, err := r.db.Query(
		context.Background(),
		`select id, room_id, days_of_week, start_time, end_time from schedules order by room_id asc`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[scheduleRow])
	if err != nil {
		return nil, err
	}

	schedules := make([]schedule.Schedule, len(items))
	for i, item := range items {
		entity, err := item.toDomain()
		if err != nil {
			return nil, err
		}
		schedules[i] = *entity
	}

	return schedules, nil
}

type scheduleRow struct {
	ID         uuid.UUID `db:"id"`
	RoomID     uuid.UUID `db:"room_id"`
	DaysOfWeek []int32   `db:"days_of_week"`
	StartTime  string    `db:"start_time"`
	EndTime    string    `db:"end_time"`
}

func (r scheduleRow) toDomain() (*schedule.Schedule, error) {
	weekdays, err := apiDaysToWeekdays(r.DaysOfWeek)
	if err != nil {
		return nil, err
	}

	startTime, err := parseTimeOfDay(r.StartTime)
	if err != nil {
		return nil, err
	}

	endTime, err := parseTimeOfDay(r.EndTime)
	if err != nil {
		return nil, err
	}

	return &schedule.Schedule{
		ID:        r.ID,
		RoomID:    r.RoomID,
		Weekdays:  weekdays,
		StartTime: startTime,
		EndTime:   endTime,
	}, nil
}
