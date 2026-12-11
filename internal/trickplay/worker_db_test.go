package trickplay_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/derived"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/trickplay"
)

// sheet is a JPEG of 10 by 10 frames, each 32 by 18 pixels.
func sheet(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for x := 0; x < 320; x++ {
		img.Set(x, 5, color.White)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type engine struct {
	t     *testing.T
	err   error // answer this once
	calls int
}

func (e *engine) Ready(context.Context) bool { return true }

func (e *engine) Analyse(_ context.Context, req markers.Request) (markers.Reply, error) {
	if e.err != nil {
		err := e.err
		e.err = nil
		return markers.Reply{}, err
	}
	e.calls++
	if req.Op != markers.Trickplay {
		e.t.Fatalf("op %q", req.Op)
	}
	if req.Started != nil {
		req.Started("gar-01")
	}
	return markers.Reply{Node: "gar-01", Sheets: [][]byte{sheet(e.t), sheet(e.t)}}, nil
}

func seed(t *testing.T) (*pgxpool.Pool, uuid.UUID) {
	t.Helper()
	pool := dbtest.Fresh(t, 4)
	lib, id := uuid.New(), uuid.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Films', 'movies', ARRAY['/x'])`, []any{lib}},
		{`INSERT INTO items (id, library_id, kind, key, path, name, sort_name, size_bytes, duration_ms)
		  VALUES ($1, $2, 'movie', 'm', '/films/m.mkv', 'M', 'm', 1000, 1500000)`, []any{id, lib}},
	} {
		if _, err := pool.Exec(context.Background(), q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	return pool, id
}

func setup(t *testing.T) (*trickplay.Service, *trickplay.Worker, *engine, uuid.UUID, *pgxpool.Pool) {
	pool, id := seed(t)
	eng := &engine{t: t}
	svc := trickplay.New(pool, derived.New(t.TempDir()), eng)
	if _, err := svc.Queue(context.Background()); err != nil {
		t.Fatal(err)
	}
	return svc, trickplay.NewWorker(svc), eng, id, pool
}

func TestSheetsAreStoredAndDescribed(t *testing.T) {
	ctx := context.Background()
	svc, w, _, id, _ := setup(t)
	if !w.Next(ctx) {
		t.Fatal("the job did not run")
	}
	info, ok, err := svc.ForItem(ctx, id)
	if err != nil || !ok {
		t.Fatalf("no sheets: %v %v", ok, err)
	}
	if info.Sheets != 2 || info.Width != 32 || info.Height != 18 || info.Frames != 151 || info.Columns != 10 {
		t.Fatalf("layout %+v", info)
	}
	p, err := svc.SheetPath(id, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SheetPath(id, 2); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("sheet 2: %v", err)
	}
}

func TestMovedTitleWaitsAndIsNotFailed(t *testing.T) {
	ctx := context.Background()
	svc, w, eng, id, _ := setup(t)
	eng.err = markers.ErrMoved
	if w.Next(ctx) {
		t.Fatal("a moved job counts as run")
	}
	sum, _ := svc.Summary(ctx)
	if sum.Queued != 1 || sum.Failed != 0 {
		t.Fatalf("summary %+v", sum)
	}
	if !w.Next(ctx) {
		t.Fatal("the title did not run on its next turn")
	}
	if _, ok, _ := svc.ForItem(ctx, id); !ok {
		t.Fatal("no sheets")
	}
}

func TestFailureKeepsItsReason(t *testing.T) {
	ctx := context.Background()
	svc, w, eng, _, pool := setup(t)
	eng.err = errors.New("the file has no video frames")
	w.Next(ctx)
	sum, _ := svc.Summary(ctx)
	if sum.Failed != 1 {
		t.Fatalf("summary %+v", sum)
	}
	var msg string
	if err := pool.QueryRow(ctx, `SELECT error FROM trickplay_jobs`).Scan(&msg); err != nil || msg != "the file has no video frames" {
		t.Fatalf("reason %q %v", msg, err)
	}
}

func TestReplacedFileIsCutAgain(t *testing.T) {
	ctx := context.Background()
	_, w, eng, id, pool := setup(t)
	w.Next(ctx)
	if w.Next(ctx) {
		t.Fatal("an unchanged file was cut again")
	}
	if _, err := pool.Exec(ctx, `UPDATE items SET size_bytes = 2000 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if !w.Next(ctx) || eng.calls != 2 {
		t.Fatalf("replaced file: calls %d", eng.calls)
	}
}

func TestMissingSheetsAreQueuedAgain(t *testing.T) {
	ctx := context.Background()
	svc, w, eng, id, pool := setup(t)
	w.Next(ctx)
	if n, err := svc.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("sheets present: queued %d, %v", n, err)
	}
	// A restore brings the rows back but the derived disk is empty.
	empty := trickplay.New(pool, derived.New(t.TempDir()), eng)
	if n, err := empty.Reconcile(ctx); err != nil || n != 1 {
		t.Fatalf("sheets gone: queued %d, %v", n, err)
	}
	if _, ok, _ := empty.ForItem(ctx, id); ok {
		t.Fatal("the title still claims sheets")
	}
	if !trickplay.NewWorker(empty).Next(ctx) || eng.calls != 2 {
		t.Fatalf("not cut again: calls %d", eng.calls)
	}
}
