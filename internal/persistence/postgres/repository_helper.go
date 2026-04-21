package postgres

import (
	"context"
	"errors"
	"fmt"

	"time"

	"negotiation_room_service/internal/domain/schedule"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type dbtx interface {
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
}

var ErrNotFound = errors.New("not found")

func notFound(err error) error {
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}

	return err
}

func deleteResult(tag pgconn.CommandTag) error {
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func weekdaysToAPIDays(weekdays []time.Weekday) []int32 {
	days := make([]int32, 0, len(weekdays))
	for _, weekday := range weekdays {
		if weekday == time.Sunday {
			days = append(days, 7)
			continue
		}

		days = append(days, int32(weekday))
	}

	return days
}

func apiDaysToWeekdays(days []int32) ([]time.Weekday, error) {
	weekdays := make([]time.Weekday, 0, len(days))
	for _, day := range days {
		switch day {
		case 1, 2, 3, 4, 5, 6:
			weekdays = append(weekdays, time.Weekday(day))
		case 7:
			weekdays = append(weekdays, time.Sunday)
		default:
			return nil, fmt.Errorf("weekday %d is out of range", day)
		}
	}

	return weekdays, nil
}

func formatTimeOfDay(value schedule.TimeOfDay) string {
	return time.Date(0, 1, 1, value.Hour, value.Minute, 0, 0, time.UTC).Format("15:04")
}

func parseTimeOfDay(value string) (schedule.TimeOfDay, error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return schedule.TimeOfDay{}, fmt.Errorf("parse time of day %q: %w", value, err)
	}

	return schedule.TimeOfDay{
		Hour:   parsed.Hour(),
		Minute: parsed.Minute(),
	}, nil
}
