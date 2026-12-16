package convertjobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convertjobs"
)

// failAll marks every queued job failed with a message that names the file.
func failAll(t *testing.T, f fixture) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`UPDATE convert_jobs SET state = 'failed', finished_at = now(), error = 'no setting reaches VMAF 94: the best is ' || (80 + position % 7) || '.1'`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestViewGroupsAndPages(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	p, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Limit: 50})
	if err != nil || len(p.Groups) != 2 || p.Total != 2 || len(p.Jobs) != 0 {
		t.Fatalf("waiting groups: %+v %v", p, err)
	}
	counts := map[string]int{}
	for _, g := range p.Groups {
		counts[g.Key] = g.Count
	}
	if counts[f.series.String()] != 2 || counts["movies"] != 1 {
		t.Fatalf("a show is one group and movies share one: %v", counts)
	}
	one, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Group: f.series.String(), Limit: 1})
	if err != nil || len(one.Jobs) != 1 || one.Total != 2 {
		t.Fatalf("an open group pages its jobs: %+v %v", one, err)
	}
	if _, err := f.svc.View(ctx, convertjobs.Filter{View: "nope"}); err == nil {
		t.Fatal("an unknown view is refused")
	}
}

// A decoder message names the worker, a memory address and a stream number.
// None of them make a different cause.
func TestFailedGroupIgnoresWorkerAddressAndNumber(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	_, err := f.pool.Exec(ctx, `UPDATE convert_jobs SET state = 'failed', finished_at = now(),
		error = 'worker wkr0' || (position % 2) || ': FFmpeg failed: [h264 @ 0xaaaa' || (1000 + position) || 'c30] non-existing PPS ' || position || ' referenced'`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Failed, Limit: 50})
	if err != nil || len(p.Groups) != 1 || p.Groups[0].Count != 3 {
		t.Fatalf("one decoder cause is one group: %+v %v", p, err)
	}
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Error: p.Groups[0].Key}); err != nil || n != 3 {
		t.Fatalf("remove the group: %d %v", n, err)
	}
}

func TestFailedGroupsByCauseAndBulk(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	failAll(t, f)
	p, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Failed, Limit: 50})
	if err != nil || len(p.Groups) != 1 || p.Groups[0].Count != 3 {
		t.Fatalf("one cause for every failure, whatever the score: %+v %v", p, err)
	}
	cause := p.Groups[0].Key
	if n, err := f.svc.RetryMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Error: cause}); err != nil || n != 3 {
		t.Fatalf("retry the group: %d %v", n, err)
	}
	w, _ := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Limit: 50})
	if w.Total != 2 {
		t.Fatalf("retried jobs wait again: %+v", w)
	}
	failAll(t, f)
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Group: "movies"}); err != nil || n != 1 {
		t.Fatalf("remove the movies group: %d %v", n, err)
	}
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed}); err != nil || n != 2 {
		t.Fatalf("remove the rest: %d %v", n, err)
	}
}
