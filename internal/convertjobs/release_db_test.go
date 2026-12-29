package convertjobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

func TestAReturnedFileKeepsItsPlaceUnlessAMachineTookIt(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil {
		t.Fatal(err)
	}
	q, first := dbq.New(f.pool), order(t, f)[0]
	giveBack := func(node string) {
		t.Helper()
		job, err := q.ClaimConvertJob(ctx, []uuid.UUID{pid})
		if err != nil || job.ID != first {
			t.Fatalf("claimed %v, want %v: %v", job.ID, first, err)
		}
		if node != "" {
			if err := q.SetConvertNode(ctx, dbq.SetConvertNodeParams{ID: job.ID, Attempt: job.Attempt, Node: node}); err != nil {
				t.Fatal(err)
			}
		}
		if err := q.ReleaseConvertJob(ctx, dbq.ReleaseConvertJobParams{ID: job.ID, Attempt: job.Attempt}); err != nil {
			t.Fatal(err)
		}
	}
	giveBack("")
	if got := order(t, f); got[0] != first {
		t.Fatalf("a file no machine took lost its place: %v", got)
	}
	giveBack("wkr01")
	if got := order(t, f); got[len(got)-1] != first {
		t.Fatalf("a file a machine gave up is not last: %v", got)
	}
}
