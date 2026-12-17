package convertjobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convertjobs"
)

// order lists the waiting jobs in the order workers take them.
func order(t *testing.T, f fixture) []uuid.UUID {
	t.Helper()
	rows, err := f.pool.Query(context.Background(), `SELECT id FROM convert_jobs WHERE state = 'queued' ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

func TestTopMovesAGroupAndAJob(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	before := order(t, f)
	if len(before) != 3 {
		t.Fatalf("three waiting jobs: %v", before)
	}
	n, err := f.svc.TopMany(ctx, "movies")
	if err != nil || n != 1 {
		t.Fatalf("move movies: %d %v", n, err)
	}
	p, _ := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Limit: 50})
	if len(p.Groups) != 2 || p.Groups[0].Key != "movies" {
		t.Fatalf("movies lead the Waiting view: %+v", p.Groups)
	}
	show, _ := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Group: f.series.String(), Limit: 50})
	mov, _ := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Group: "movies", Limit: 50})
	if len(show.Jobs) != 2 || len(mov.Jobs) != 1 {
		t.Fatalf("two episodes and a movie: %+v %+v", show, mov)
	}
	eps := []uuid.UUID{show.Jobs[0].ID, show.Jobs[1].ID}
	if n, err := f.svc.TopMany(ctx, f.series.String()); err != nil || n != 2 {
		t.Fatalf("move the show: %d %v", n, err)
	}
	if got := order(t, f); got[0] != eps[0] || got[1] != eps[1] {
		t.Fatalf("a moved show keeps its episode order: %v, want %v first", got, eps)
	}
	movie := mov.Jobs[0].ID
	if err := f.svc.Top(ctx, movie); err != nil {
		t.Fatal(err)
	}
	if got := order(t, f); got[0] != movie {
		t.Fatalf("a moved job is taken next: %v", got)
	}
	if _, err := f.svc.TopMany(ctx, ""); err == nil {
		t.Fatal("moving the whole view is refused")
	}
}

func TestTopRefusesAJobThatIsNotWaiting(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	id := order(t, f)[0]
	failAll(t, f)
	if err := f.svc.Top(ctx, id); !errors.Is(err, convertjobs.ErrBusy) {
		t.Fatalf("a failed job does not move: %v", err)
	}
	if err := f.svc.Top(ctx, uuid.New()); !errors.Is(err, convertjobs.ErrNotFound) {
		t.Fatalf("a missing job is not found: %v", err)
	}
}
