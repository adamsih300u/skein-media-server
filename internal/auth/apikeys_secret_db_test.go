package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestKeyCanBeCopiedByItsOwnerOnly checks a key reads back as created, only
// to those who may revoke it, and that its stored copy is not plain text.
func TestKeyCanBeCopiedByItsOwnerOnly(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewService(pool, t.TempDir())
	var owner, other Principal
	for name, p := range map[string]*Principal{"owner": &owner, "other": &other} {
		if err := pool.QueryRow(ctx, `INSERT INTO users (id, name, password_hash) VALUES (gen_random_uuid(), $1, 'x') RETURNING id`, name).Scan(&p.UserID); err != nil {
			t.Fatal(err)
		}
	}
	other.IsAdmin = true // admins don't read other people's app keys
	key, row, err := s.CreateKey(ctx, owner, "tool", AppKey)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.KeySecret(ctx, owner, row.ID); err != nil || got != key {
		t.Fatalf("owner: %v, match %v", err, got == key)
	}
	if _, err := s.KeySecret(ctx, other, row.ID); !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("another user: %v", err)
	}
	var plain bool
	if err := pool.QueryRow(ctx, `SELECT position(convert_to($1, 'UTF8') in key_sealed) > 0 FROM api_keys`, key).Scan(&plain); err != nil || plain {
		t.Errorf("stored in plain text: %v %v", plain, err)
	}
}
