// Package dbtest gives tests a freshly migrated Postgres. It needs
// SKEIN_TEST_DATABASE_URL (`make test-db` sets it) and skips otherwise.
package dbtest

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db"
)

// Fresh drops and recreates the public schema, migrates it and returns a
// pool of conns connections. Tests using it must not run in parallel.
func Fresh(t *testing.T, conns int32) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("SKEIN_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("SKEIN_TEST_DATABASE_URL not set; run make test-db")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, conns)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}
