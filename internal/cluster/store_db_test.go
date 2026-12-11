package cluster

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func TestStoreKeepsOverridesAcrossReconnects(t *testing.T) {
	ctx := context.Background()
	s := NewStore(dbtest.Fresh(t, 1))

	if got, err := s.Get(ctx, "w1"); err != nil || got != (Override{}) {
		t.Fatalf("unknown worker: %+v %v", got, err)
	}
	if err := s.Save(ctx, "w1", Override{}); !errors.Is(err, ErrUnknownWorker) {
		t.Fatalf("save before the worker connects: %v", err)
	}
	if err := s.Touch(ctx, "w1", "pi-1", uuid.Nil); err != nil {
		t.Fatal(err)
	}
	want := Override{Encoder: "h264_rkmpp", AheadSeconds: 120, MaxSessions: 2, Disabled: true}
	if err := s.Save(ctx, "w1", want); err != nil {
		t.Fatal(err)
	}
	if err := s.Touch(ctx, "w1", "pi-1-renamed", uuid.Nil); err != nil { // a reconnect keeps the override
		t.Fatal(err)
	}
	rows, err := s.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].Override != want || rows[0].Name != "pi-1-renamed" {
		t.Fatalf("list: %+v %v", rows, err)
	}
	if err := s.Delete(ctx, "w1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "w1"); !errors.Is(err, ErrUnknownWorker) {
		t.Fatalf("second delete: %v", err)
	}
}
