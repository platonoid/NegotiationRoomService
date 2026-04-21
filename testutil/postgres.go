package testutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OpenTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool := mustOpenReachablePool(t)
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(context.Background(), `drop table if exists bookings, slots, schedules, rooms, users cascade`); err != nil {
		t.Fatalf("drop tables: %v", err)
	}

	migration, err := os.ReadFile(postgresMigrationPath())
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}

	if _, err := pool.Exec(context.Background(), string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	return pool
}

func postgresMigrationPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "persistence", "postgres", "migrations", "001_init_schema.sql")
}

func mustOpenReachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	var lastErr error
	for _, databaseURL := range testDatabaseURLs() {
		pool, err := pgxpool.New(context.Background(), databaseURL)
		if err != nil {
			lastErr = err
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
	}

	t.Fatalf("ping postgres: %v", lastErr)
	return nil
}

func testDatabaseURLs() []string {
	urls := make([]string, 0, 5)
	if value := os.Getenv("TEST_DATABASE_URL"); value != "" {
		urls = append(urls, value)
	}
	if value := os.Getenv("DATABASE_URL"); value != "" {
		urls = append(urls, value)
	}

	currentUser := os.Getenv("USER")
	if currentUser == "" {
		currentUser = "postgres"
	}

	urls = append(urls,
		fmt.Sprintf("postgres://%s@localhost:5432/pdb_test?sslmode=disable", currentUser),
		fmt.Sprintf("postgres://%s@localhost:5432/postgres?sslmode=disable", currentUser),
		fmt.Sprintf("postgres://%s@localhost:5432/%s?sslmode=disable", currentUser, currentUser),
	)

	return urls
}
