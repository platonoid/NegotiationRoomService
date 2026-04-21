package main

import (
	"context"
	"log"
	"os"
	"time"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/persistence/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")

	pool := mustOpenReachablePool(databaseURL)
	defer pool.Close()

	roomRepository := postgres.NewRoomRepository(pool)
	scheduleRepository := postgres.NewScheduleRepository(pool)
	slotRepository := postgres.NewSlotRepository(pool)
	scheduleService := application.NewScheduleService(roomRepository, scheduleRepository, slotRepository)

	if err := scheduleService.EnsureUpcomingSlotsWindow(time.Now().UTC()); err != nil {
		log.Fatal(err)
	}
}

func mustOpenReachablePool(databaseURL string) *pgxpool.Pool {
	var lastErr error
	for range 30 {
		pool, err := pgxpool.New(context.Background(), databaseURL)
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = pool.Ping(ctx)
		cancel()
		if err == nil {
			return pool
		}

		lastErr = err
		pool.Close()
		time.Sleep(2 * time.Second)
	}

	log.Fatal(lastErr)
	return nil
}
