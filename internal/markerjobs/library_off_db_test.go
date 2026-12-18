package markerjobs_test

import (
	"context"
	"testing"

	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/markers"
)

func TestLibraryWithMarkersOffAnalysesNothing(t *testing.T) {
	ctx := context.Background()
	f := seed(t)
	eng := &engine{calls: map[markers.Op]int{}, tuneAt: f.paths}
	svc := markerjobs.New(f.pool, eng)
	if n, err := svc.Queue(ctx); err != nil || n != 4 {
		t.Fatalf("queued %d: %v", n, err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE libraries SET options = '{"markers": false}'`); err != nil {
		t.Fatal(err)
	}
	if markerjobs.NewWorker(svc).Next(ctx) || len(eng.calls) != 0 {
		t.Fatalf("a job ran in a library with detection off: calls %v", eng.calls)
	}
	if n, err := svc.Queue(ctx); err != nil || n != 0 {
		t.Fatalf("off: queued %d, %v", n, err)
	}
	var left int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM marker_jobs`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("waiting jobs kept: %d, %v", left, err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE libraries SET options = '{"markers": true}'`); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.Queue(ctx); err != nil || n != 4 {
		t.Fatalf("on: queued %d, %v", n, err)
	}
}
