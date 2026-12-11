package cluster

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestStoreRemembersTheKeyAndLosesItOnRevoke checks a worker row names the key
// it connected with, and that revoking the key clears the link but keeps the row.
func TestStoreRemembersTheKeyAndLosesItOnRevoke(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.Fresh(t, 2)
	q := dbq.New(pool)
	var owner uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO users (id, name, password_hash, is_admin) VALUES (gen_random_uuid(), 'admin', 'x', true) RETURNING id`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	key, err := q.CreateAPIKey(ctx, dbq.CreateAPIKeyParams{ID: uuid.New(), UserID: owner, Name: "pis", Scope: "worker", KeyHash: []byte("h")})
	if err != nil {
		t.Fatal(err)
	}

	s := NewStore(pool)
	if err := s.Touch(ctx, "w1", "pi-1", key.ID); err != nil {
		t.Fatal(err)
	}
	rows, err := s.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].KeyID != key.ID {
		t.Fatalf("after connect: %+v %v", rows, err)
	}
	if _, err := q.DeleteAPIKey(ctx, key.ID); err != nil {
		t.Fatal(err)
	}
	rows, err = s.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].KeyID != uuid.Nil {
		t.Fatalf("after revoke: %+v %v", rows, err)
	}
}
