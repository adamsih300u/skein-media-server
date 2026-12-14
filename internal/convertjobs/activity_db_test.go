package convertjobs_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

func TestStatusKeepsWhatIsNotSent(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	q := dbq.New(f.pool)
	if _, _, err := f.svc.Queue(ctx, uuid.MustParse(profile(t, f.svc).ID), []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	job, err := q.ClaimConvertJob(ctx)
	if err != nil {
		t.Fatal(err)
	}
	set := func(p dbq.SetConvertStatusParams) {
		t.Helper()
		p.ID, p.Attempt = job.ID, job.Attempt
		if err := q.SetConvertStatus(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	set(dbq.SetConvertStatusParams{Stage: "encoding", Encoder: "hevc_rkmpp", Hardware: true, Quality: 28})
	set(dbq.SetConvertStatusParams{Speed: 1.8}) // a speed line carries nothing else

	jobs, err := f.svc.Jobs(ctx)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("jobs: %v %v", jobs, err)
	}
	j := jobs[0]
	if j.Stage != "encoding" || j.Encoder != "hevc_rkmpp" || !j.Hardware || j.Quality != 28 || j.Speed != 1.8 {
		t.Fatalf("a status with empty fields changed what was set: %+v", j)
	}
	if j.HeardAt == nil || j.StartedAt == nil {
		t.Fatalf("a status stamps when the machine last reported: %+v", j)
	}
}

func TestLogKeepsTheLast200Lines(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	q := dbq.New(f.pool)
	if _, _, err := f.svc.Queue(ctx, uuid.MustParse(profile(t, f.svc).ID), []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	job, err := q.ClaimConvertJob(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 230; i++ {
		err := q.AddConvertEvent(ctx, dbq.AddConvertEventParams{JobID: job.ID, Attempt: job.Attempt, Text: fmt.Sprint("line ", i)})
		if err != nil {
			t.Fatal(err)
		}
	}
	events, err := f.svc.Events(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 200 || events[0].Text != "line 31" || events[199].Text != "line 230" {
		t.Fatalf("want lines 31 to 230 in order, got %d from %q to %q", len(events), events[0].Text, events[len(events)-1].Text)
	}
}
