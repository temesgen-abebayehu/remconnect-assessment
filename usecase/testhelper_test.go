package usecase_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// getTestPool returns a pgx pool for integration tests.
// Tests are skipped if DATABASE_URL is not set or DB unreachable.
func getTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_ = godotenv.Load("../.env")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set — skipping integration test (run: docker compose up -d db first)")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Skipf("cannot connect to test db: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		t.Skipf("test db not reachable: %v", err)
	}

	t.Cleanup(func() { pool.Close() })
	return pool
}

// truncateTables clears all tables for test isolation.
// Runs immediately AND registers a cleanup to run after the test finishes,
// so test data doesn't pollute the DB for manual testing.
func truncateTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	doTruncate := func() {
		_, err := pool.Exec(context.Background(), `
			TRUNCATE events, certificates, course_completions,
			         enrollments, courses, learning_tracks,
			         assessment_attempts, questions, assessments,
			         candidates
			RESTART IDENTITY CASCADE
		`)
		if err != nil {
			t.Logf("truncate tables: %v", err)
		}
	}
	doTruncate()
	t.Cleanup(doTruncate)
}
