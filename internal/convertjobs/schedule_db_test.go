package convertjobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// claim claims a job the way the worker does: only from profiles that are open now.
func claim(ctx context.Context, f fixture, q *dbq.Queries) (dbq.ClaimConvertJobRow, error) {
	open, err := f.svc.OpenProfiles(ctx, time.Now())
	if err != nil {
		return dbq.ClaimConvertJobRow{}, err
	}
	return q.ClaimConvertJob(ctx, open)
}

func TestAClosedScheduleHoldsItsJobs(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	q := dbq.New(f.pool)
	later := time.Now().In(time.Local).Add(2 * time.Hour)
	closed := convert.Window{Days: []int{0, 1, 2, 3, 4, 5, 6}, Start: later.Format("15:04"), End: later.Add(time.Hour).Format("15:04")}
	p, err := f.svc.Create(ctx, convert.Profile{Name: "Night", Mode: convert.CRF, Codec: convert.H265, CRF: 23,
		Output: convert.KeepBoth, Schedule: []convert.Window{closed}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Schedule) != 1 {
		t.Fatalf("the schedule did not round-trip: %+v", p.Schedule)
	}
	if _, _, err := f.svc.Queue(ctx, uuid.MustParse(p.ID), []uuid.UUID{f.movie}); err != nil {
		t.Fatal(err)
	}
	if _, err := claim(ctx, f, q); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a job outside its window was handed out: %v", err)
	}
	p.Schedule = nil
	if _, err := f.svc.Update(ctx, uuid.MustParse(p.ID), p); err != nil {
		t.Fatal(err)
	}
	if _, err := claim(ctx, f, q); err != nil {
		t.Fatalf("a profile with no schedule holds its job: %v", err)
	}
}
