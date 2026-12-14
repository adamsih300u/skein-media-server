package convertjobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

type fixture struct {
	pool   *pgxpool.Pool
	svc    *convertjobs.Service
	series uuid.UUID
	movie  uuid.UUID
}

func seed(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	lib, series, season := uuid.New(), uuid.New(), uuid.New()
	run := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	run(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Shows', 'shows', ARRAY['/x'])`, lib)
	run(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', 's', 'Show', 'show')`, series, lib)
	run(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name, index_number) VALUES ($1, $2, $3, $3, 'season', 'se', 'S1', 's1', 1)`, season, lib, series)
	for i := 1; i <= 2; i++ {
		run(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, index_number, size_bytes)
		     VALUES ($1, $2, $3, $4, 'episode', $5, $5, 'E', 'e', $6, 1000)`, uuid.New(), lib, season, series, "/e"+string(rune('0'+i))+".mkv", i)
	}
	movie := uuid.New()
	run(`INSERT INTO items (id, library_id, kind, key, path, name, sort_name, size_bytes) VALUES ($1, $2, 'movie', '/m.mkv', '/m.mkv', 'M', 'm', 1000)`, movie, lib)
	return fixture{pool: pool, svc: convertjobs.New(pool), series: series, movie: movie}
}

func profile(t *testing.T, s *convertjobs.Service) convert.Profile {
	t.Helper()
	p, err := s.Create(context.Background(), convert.Profile{Name: "HEVC", Mode: convert.CRF, Codec: convert.H265, CRF: 23, Output: convert.KeepBoth})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProfileRules(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	p := profile(t, f.svc)
	var bad convertjobs.Invalid
	if _, err := f.svc.Create(ctx, convert.Profile{Name: " ", Mode: convert.Copy, Output: convert.Replace}); !errors.As(err, &bad) {
		t.Fatalf("a blank name is invalid, got %v", err)
	}
	if _, err := f.svc.Create(ctx, convert.Profile{Name: "HEVC", Mode: convert.Copy, Output: convert.Replace}); !errors.Is(err, convertjobs.ErrDuplicate) {
		t.Fatalf("a repeated name is a duplicate, got %v", err)
	}
	id := uuid.MustParse(p.ID)
	p.Languages = []string{"eng"}
	if got, err := f.svc.Update(ctx, id, p); err != nil || len(got.Languages) != 1 {
		t.Fatalf("update: %v %v", got, err)
	}
	if _, err := f.svc.Update(ctx, uuid.New(), p); !errors.Is(err, convertjobs.ErrNotFound) {
		t.Fatalf("missing profile: %v", err)
	}
}

func TestQueueShowOnceAndRetry(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if n, _, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil || n != 3 {
		t.Fatalf("a show and a movie queue 3 files, got %d: %v", n, err)
	}
	if n, _, _ := f.svc.Queue(ctx, pid, []uuid.UUID{f.series}); n != 0 {
		t.Fatalf("a title with an open job queues no second job, got %d", n)
	}
	if _, _, err := f.svc.Queue(ctx, uuid.New(), []uuid.UUID{f.movie}); !errors.Is(err, convertjobs.ErrNotFound) {
		t.Fatalf("missing profile: %v", err)
	}
	jobs, err := f.svc.Jobs(ctx)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("jobs: %d %v", len(jobs), err)
	}
	id := jobs[0].ID
	if _, err := f.pool.Exec(ctx, `UPDATE convert_jobs SET state = 'running', attempt = 1 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Remove(ctx, id); !errors.Is(err, convertjobs.ErrBusy) {
		t.Fatalf("a running job stays: %v", err)
	}
	if err := f.svc.Retry(ctx, id); !errors.Is(err, convertjobs.ErrBusy) {
		t.Fatalf("only a failed job retries: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE convert_jobs SET state = 'failed', error = 'x' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Retry(ctx, id); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := f.svc.Remove(ctx, id); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := f.svc.Remove(ctx, id); !errors.Is(err, convertjobs.ErrNotFound) {
		t.Fatalf("a removed job is gone: %v", err)
	}
	counts, _, err := f.svc.Counts(ctx)
	if err != nil || counts["queued"] != 2 {
		t.Fatalf("counts %v: %v", counts, err)
	}
}

func TestAutoQueue(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	pid := uuid.MustParse(profile(t, f.svc).ID)
	if _, err := f.svc.Auto(ctx, f.series); !errors.Is(err, convertjobs.ErrNotFound) {
		t.Fatalf("auto starts off: %v", err)
	}
	if err := f.svc.SetAuto(ctx, f.series, pid); err != nil {
		t.Fatal(err)
	}
	if got, err := f.svc.Auto(ctx, f.series); err != nil || got != pid {
		t.Fatalf("auto: %v %v", got, err)
	}
	// Episodes that were there before the switch stay out.
	if n, err := f.svc.QueueAuto(ctx); err != nil || n != 0 {
		t.Fatalf("back catalog queued: %d %v", n, err)
	}
	// A new episode queues once, even after its job ends.
	var season uuid.UUID
	if err := f.pool.QueryRow(ctx, `SELECT parent_id FROM items WHERE series_id = $1 AND kind = 'episode' LIMIT 1`, f.series).Scan(&season); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, index_number, size_bytes, date_added)
	     SELECT $1, library_id, $2, $3, 'episode', '/e3.mkv', '/e3.mkv', 'E', 'e', 3, 1000, now() + interval '1 minute' FROM items WHERE id = $3`, uuid.New(), season, f.series); err != nil {
		t.Fatal(err)
	}
	if n, err := f.svc.QueueAuto(ctx); err != nil || n != 1 {
		t.Fatalf("new episode: %d %v", n, err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE convert_jobs SET state = 'done'`); err != nil {
		t.Fatal(err)
	}
	if n, err := f.svc.QueueAuto(ctx); err != nil || n != 0 {
		t.Fatalf("queued again: %d %v", n, err)
	}
	if err := f.svc.ClearAuto(ctx, f.series); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Delete(ctx, pid); err != nil {
		t.Fatal(err)
	}
}
