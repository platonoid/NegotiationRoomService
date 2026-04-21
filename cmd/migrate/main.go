package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationPath = "internal/persistence/postgres/migrations/001_init_schema.sql"

func main() {
	databaseURL := os.Getenv("DATABASE_URL")

	pool := mustOpenReachablePool(databaseURL)
	defer pool.Close()

	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		log.Fatal(err)
	}

	if _, err := pool.Exec(context.Background(), string(migration)); err != nil {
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
