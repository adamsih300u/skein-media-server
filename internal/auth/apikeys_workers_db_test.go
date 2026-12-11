package auth

import (
	"context"
	"testing"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestKeyListCountsItsWorkers checks each key row says how many workers last
// connected with it.
func TestKeyListCountsItsWorkers(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewService(pool, t.TempDir())
	var admin Principal
	if err := pool.QueryRow(ctx, `INSERT INTO users (id, name, password_hash, is_admin) VALUES (gen_random_uuid(), 'admin', 'x', true) RETURNING id`).Scan(&admin.UserID); err != nil {
		t.Fatal(err)
	}
	admin.IsAdmin = true
	_, pis, err := s.CreateKey(ctx, admin, "pis", WorkerKey)
	if err != nil {
		t.Fatal(err)
	}
	_, spare, err := s.CreateKey(ctx, admin, "spare", WorkerKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"w1", "w2"} {
		if _, err := pool.Exec(ctx, `INSERT INTO worker_settings (worker_id, name, key_id) VALUES ($1, $1, $2)`, id, pis.ID); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := s.Keys(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int32{}
	for _, r := range rows {
		got[r.Name] = r.Workers
	}
	if got["pis"] != 2 || got["spare"] != 0 || spare.ID == pis.ID {
		t.Fatalf("workers per key: %v", got)
	}
}
