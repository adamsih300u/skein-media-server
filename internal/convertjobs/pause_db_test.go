package convertjobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

func TestPauseHoldsClaims(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	q := dbq.New(f.pool)
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetPaused(ctx, true); err != nil {
		t.Fatal(err)
	}
	if on, err := f.svc.Paused(ctx); err != nil || !on {
		t.Fatalf("paused: %v %v", on, err)
	}
	if _, err := q.ClaimConvertJob(ctx); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a paused queue hands out no job, got %v", err)
	}
	if err := f.svc.SetPaused(ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := q.ClaimConvertJob(ctx); err != nil {
		t.Fatalf("a resumed queue hands out its job: %v", err)
	}
}
