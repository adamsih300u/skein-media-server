package trickplay_test

import (
	"context"
	"testing"

	"github.com/adamsih300u/skein/internal/derived"
	"github.com/adamsih300u/skein/internal/trickplay"
)

func TestLibraryWithTrickplayOffCutsNothing(t *testing.T) {
	ctx := context.Background()
	svc, w, eng, _, pool := setup(t)
	if _, err := pool.Exec(ctx, `UPDATE libraries SET options = '{"trickplay": false}'`); err != nil {
		t.Fatal(err)
	}
	if w.Next(ctx) || eng.calls != 0 {
		t.Fatalf("a job ran in a library with trickplay off: calls %d", eng.calls)
	}
	if _, err := svc.Queue(ctx); err != nil {
		t.Fatal(err)
	}
	sum, _ := svc.Summary(ctx)
	if sum.Queued != 0 {
		t.Fatalf("waiting job kept: %+v", sum)
	}
}

func TestLibraryWithTrickplayOnAgainQueues(t *testing.T) {
	ctx := context.Background()
	pool, _ := seed(t)
	if _, err := pool.Exec(ctx, `UPDATE libraries SET options = '{"trickplay": false}'`); err != nil {
		t.Fatal(err)
	}
	svc := trickplay.New(pool, derived.New(t.TempDir()), &engine{t: t})
	if n, err := svc.Queue(ctx); err != nil || n != 0 {
		t.Fatalf("off: queued %d, %v", n, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE libraries SET options = '{"trickplay": true}'`); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.Queue(ctx); err != nil || n != 1 {
		t.Fatalf("on: queued %d, %v", n, err)
	}
}
