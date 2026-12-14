package markerjobs_test

import (
	"context"
	"encoding/binary"
	"errors"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/markers"
)

// stand-in engine: each episode path hears the same tune at its own offset.
type engine struct {
	mu     sync.Mutex
	calls  map[markers.Op]int
	moved  bool // answer ErrMoved once
	tuneAt map[string]int
}

func (e *engine) Ready(context.Context) bool { return true }

func (e *engine) Analyse(_ context.Context, req markers.Request) (markers.Reply, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.moved {
		e.moved = false
		return markers.Reply{}, markers.ErrMoved
	}
	e.calls[req.Op]++
	if req.Started != nil {
		req.Started("gar-01")
	}
	if req.Op == markers.Credits {
		at := req.DurationMs - 120_000
		return markers.Reply{Node: "gar-01", CreditsAtMs: &at}, nil
	}
	return markers.Reply{Node: "gar-01", Fingerprint: fingerprint(e.tuneAt[req.Path], req.Path)}, nil
}

// fingerprint is noise with a 40 second tune at item tuneAt, as LE bytes.
func fingerprint(tuneAt int, path string) []byte {
	var h int64
	for _, c := range path {
		h = h*31 + int64(c)
	}
	noise := rand.New(rand.NewSource(h))
	tune := rand.New(rand.NewSource(99))
	items := make([]uint32, 2000)
	for i := range items {
		items[i] = noise.Uint32()
	}
	for i := 0; i < 320; i++ {
		items[tuneAt+i] = tune.Uint32()
	}
	out := make([]byte, 4*len(items))
	for i, v := range items {
		binary.LittleEndian.PutUint32(out[i*4:], v)
	}
	return out
}

type fixture struct {
	pool     *pgxpool.Pool
	episodes []uuid.UUID
	movie    uuid.UUID
	paths    map[string]int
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
	f := fixture{pool: pool, paths: map[string]int{}}
	for i, at := range []int{100, 500, 900} {
		id, path := uuid.New(), "/shows/e"+string(rune('1'+i))+".mkv"
		run(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, index_number, size_bytes, duration_ms)
		     VALUES ($1, $2, $3, $4, 'episode', $5, $5, 'E', 'e', $6, 1000, 2400000)`, id, lib, season, series, path, i+1)
		f.episodes, f.paths[path] = append(f.episodes, id), at
	}
	f.movie = uuid.New()
	run(`INSERT INTO items (id, library_id, kind, key, path, name, sort_name, size_bytes, duration_ms) VALUES ($1, $2, 'movie', '/m.mkv', '/m.mkv', 'M', 'm', 1000, 7200000)`, f.movie, lib)
	return f
}

func drain(t *testing.T, w *markerjobs.Worker) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for w.Next(ctx) {
	}
}

func TestFindsIntroAndCredits(t *testing.T) {
	f := seed(t)
	eng := &engine{calls: map[markers.Op]int{}, tuneAt: f.paths}
	svc := markerjobs.New(f.pool, eng)
	if n, err := svc.Queue(context.Background()); err != nil || n != 4 {
		t.Fatalf("queued %d: %v", n, err)
	}
	drain(t, markerjobs.NewWorker(svc))
	if eng.calls[markers.Fingerprint] != 3 || eng.calls[markers.Credits] != 4 {
		t.Fatalf("calls %v: a movie takes no fingerprint", eng.calls)
	}
	ctx := context.Background()
	for i, id := range f.episodes {
		var start, end, credits *int64
		var state string
		err := f.pool.QueryRow(ctx, `SELECT state, intro_start_ms, intro_end_ms, credits_start_ms FROM marker_jobs WHERE item_id = $1`, id).Scan(&state, &start, &end, &credits)
		if err != nil || state != "done" || start == nil || end == nil || credits == nil || *credits != 2_280_000 {
			t.Fatalf("episode %d: %s %v %v %v %v", i+1, state, start, end, credits, err)
		}
		want := int64(float64([]int{100, 500, 900}[i]) * 123.8)
		if d := *start - want; d < -2000 || d > 2000 || *end-*start < 30_000 {
			t.Fatalf("episode %d intro %d to %d, want start near %d", i+1, *start, *end, want)
		}
	}
	found, err := svc.ForItem(ctx, f.episodes[0], 2_400_000)
	if err != nil || found.Intro == nil || found.Credits == nil || found.Credits.StartMs != 2_280_000 || found.Credits.EndMs != 2_400_000 {
		t.Fatalf("episode markers %+v %v", found, err)
	}
	if sum, err := svc.Summary(ctx); err != nil || sum.Done != 4 || len(sum.Jobs) != 0 {
		t.Fatalf("summary %+v %v", sum, err)
	}
	if found, err = svc.ForItem(ctx, uuid.New(), 1000); err != nil || found.Intro != nil || found.Credits != nil {
		t.Fatalf("unknown title %+v %v", found, err)
	}
	var intro *int64
	if err := f.pool.QueryRow(ctx, `SELECT intro_start_ms FROM marker_jobs WHERE item_id = $1`, f.movie).Scan(&intro); err != nil || intro != nil {
		t.Fatalf("movie intro %v %v", intro, err)
	}
}

func TestBusyMachinesLeaveTheTitleQueued(t *testing.T) {
	f := seed(t)
	eng := &engine{calls: map[markers.Op]int{}, tuneAt: f.paths, moved: true}
	svc := markerjobs.New(f.pool, eng)
	if _, err := svc.Queue(context.Background()); err != nil {
		t.Fatal(err)
	}
	w := markerjobs.NewWorker(svc)
	if w.Next(context.Background()) {
		t.Fatal("a title with no machine counted as done")
	}
	var queued int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM marker_jobs WHERE state = 'queued' AND attempt = 1`).Scan(&queued); err != nil || queued != 1 {
		t.Fatalf("queued after one attempt: %d %v", queued, err)
	}
	drain(t, w)
	var done int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM marker_jobs WHERE state = 'done'`).Scan(&done); err != nil || done != 4 {
		t.Fatalf("done %d %v", done, err)
	}
}

func TestReplacedFileIsAnalysedAgain(t *testing.T) {
	f := seed(t)
	eng := &engine{calls: map[markers.Op]int{}, tuneAt: f.paths}
	svc := markerjobs.New(f.pool, eng)
	if _, err := svc.Queue(context.Background()); err != nil {
		t.Fatal(err)
	}
	w := markerjobs.NewWorker(svc)
	drain(t, w)
	if _, err := f.pool.Exec(context.Background(), `UPDATE items SET size_bytes = 2000 WHERE id = $1`, f.movie); err != nil {
		t.Fatal(err)
	}
	drain(t, w)
	if eng.calls[markers.Credits] != 5 || eng.calls[markers.Fingerprint] != 3 {
		t.Fatalf("calls %v: only the replaced file is read again", eng.calls)
	}
}

func TestFailureKeepsTheReason(t *testing.T) {
	f := seed(t)
	svc := markerjobs.New(f.pool, failing{})
	if _, err := svc.Queue(context.Background()); err != nil {
		t.Fatal(err)
	}
	drain(t, markerjobs.NewWorker(svc))
	var msg string
	if err := f.pool.QueryRow(context.Background(), `SELECT error FROM marker_jobs WHERE state = 'failed' LIMIT 1`).Scan(&msg); err != nil || msg == "" {
		t.Fatalf("error %q %v", msg, err)
	}
}

type failing struct{}

func (failing) Ready(context.Context) bool { return true }
func (failing) Analyse(context.Context, markers.Request) (markers.Reply, error) {
	return markers.Reply{}, errors.New("this FFmpeg has no Chromaprint")
}

// A file version of the same cut takes the lead's marks; a different cut is
// analysed on its own (ADR 0080).
func TestVersionTakesLeadMarks(t *testing.T) {
	f := seed(t)
	eng := &engine{calls: map[markers.Op]int{}, tuneAt: f.paths}
	svc := markerjobs.New(f.pool, eng)
	ctx := context.Background()
	if _, err := svc.Queue(ctx); err != nil {
		t.Fatal(err)
	}
	drain(t, markerjobs.NewWorker(svc))
	same, other := uuid.New(), uuid.New()
	add := func(id, lead uuid.UUID, path string, durationMs int64) {
		t.Helper()
		_, err := f.pool.Exec(ctx, `INSERT INTO items (id, library_id, parent_id, series_id, version_of, kind, key, path, name, sort_name, index_number, size_bytes, duration_ms)
			SELECT $1, library_id, parent_id, series_id, id, 'episode', $3, $3, 'E', 'e', index_number, 500, $4 FROM items WHERE id = $2`, id, lead, path, durationMs)
		if err != nil {
			t.Fatal(err)
		}
	}
	add(same, f.episodes[0], "/shows/e1.hevc.mkv", 2_400_600)
	add(other, f.episodes[1], "/shows/e2.cut.mkv", 2_000_000)
	if _, err := svc.Queue(ctx); err != nil {
		t.Fatal(err)
	}
	var state string
	var credits *int64
	if err := f.pool.QueryRow(ctx, `SELECT state, credits_start_ms FROM marker_jobs WHERE item_id = $1`, same).Scan(&state, &credits); err != nil || state != "done" || credits == nil || *credits != 2_280_000 {
		t.Fatalf("same cut: %s %v %v", state, credits, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT state FROM marker_jobs WHERE item_id = $1`, other).Scan(&state); err != nil || state != "queued" {
		t.Fatalf("other cut: %s %v", state, err)
	}
}
