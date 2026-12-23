package convertjobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/adamsih300u/skein/internal/db/dbq"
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
func TestCauseIgnoresWorkerAddressAndNumber(t *testing.T) {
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
	const cause = "FFmpeg failed: [h264 @ #] non-existing PPS # referenced"
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Error: cause}); err != nil || n != 3 {
		t.Fatalf("one decoder cause covers every job: %d %v", n, err)
	}
}

func TestFailedGroupsByShowAndBulk(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	failAll(t, f)
	show := f.series.String()
	p, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Failed, Limit: 50})
	if err != nil || len(p.Groups) != 2 || p.Total != 2 {
		t.Fatalf("a show is one group and movies share one: %+v %v", p, err)
	}
	one, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Failed, Group: show, Limit: 50})
	if err != nil || len(one.Jobs) != 2 {
		t.Fatalf("an open group lists its failed jobs: %+v %v", one, err)
	}
	if n, err := f.svc.RetryMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Group: show}); err != nil || n != 2 {
		t.Fatalf("retry the show: %d %v", n, err)
	}
	w, err := f.svc.View(ctx, convertjobs.Filter{View: convertjobs.Waiting, Limit: 50})
	if err != nil || len(w.Groups) != 1 || w.Groups[0].Key != show {
		t.Fatalf("only the retried show waits again: %+v %v", w, err)
	}
	failAll(t, f)
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed, Group: "movies"}); err != nil || n != 1 {
		t.Fatalf("remove the movies group: %d %v", n, err)
	}
	if n, err := f.svc.RemoveMany(ctx, convertjobs.Filter{View: convertjobs.Failed}); err != nil || n != 2 {
		t.Fatalf("remove the rest: %d %v", n, err)
	}
}

func TestFailedJobKeepsItsWorkerUntilRetry(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	q := dbq.New(f.pool)
	if _, _, err := f.svc.Queue(ctx, uuid.MustParse(profile(t, f.svc).ID), []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	job, err := claim(ctx, f, q)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.SetConvertNode(ctx, dbq.SetConvertNodeParams{ID: job.ID, Attempt: job.Attempt, Node: "wkr02"}); err != nil {
		t.Fatal(err)
	}
	if err := q.FinishConvertJob(ctx, dbq.FinishConvertJobParams{ID: job.ID, Attempt: job.Attempt, State: "failed", Error: "broken"}); err != nil {
		t.Fatal(err)
	}
	node := func() string {
		t.Helper()
		jobs, err := f.svc.Jobs(ctx)
		if err != nil || len(jobs) != 1 {
			t.Fatalf("jobs: %v %v", jobs, err)
		}
		return jobs[0].Node
	}
	if got := node(); got != "wkr02" {
		t.Fatalf("a failed job keeps its worker, got %q", got)
	}
	if err := f.svc.Retry(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if got := node(); got != "" {
		t.Fatalf("a retried job has no worker yet, got %q", got)
	}
}
