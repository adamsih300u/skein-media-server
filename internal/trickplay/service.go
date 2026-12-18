// Package trickplay queues titles for scrub-bar preview sheets, saves what a
// worker cuts and serves it (ADR 0059). The server owns the queue, Postgres and
// the derived store. Workers only read files.
package trickplay

import (
	"context"
	"errors"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/derived"
	"github.com/adamsih300u/skein/internal/markers"
)

// Kind names the trickplay files in the derived store.
const Kind = "trickplay"

// Service reads and changes the trickplay queue.
type Service struct {
	q     *dbq.Queries
	store *derived.Store
	// Engine cuts the sheets; nil when there is none. Set it before the
	// worker starts.
	Engine markers.Engine
	// CacheDir holds the BIF files the server redraws on demand (ADR 0064);
	// empty means build one per request.
	CacheDir string
}

// New returns a Service. The engine may be nil.
func New(pool *pgxpool.Pool, store *derived.Store, engine markers.Engine) *Service {
	return &Service{q: dbq.New(pool), store: store, Engine: engine}
}

// Queue drops waiting jobs in libraries with trickplay off, then adds a job
// for every movie and episode that has none in libraries with it on.
func (s *Service) Queue(ctx context.Context) (int64, error) {
	if _, err := s.q.DropTrickplayJobsOff(ctx); err != nil {
		return 0, err
	}
	return s.q.QueueTrickplayJobs(ctx)
}

// Info is the layout of a title's sheets.
type Info struct {
	IntervalMs    int
	Width, Height int // one frame
	Columns, Rows int // frames in a sheet
	Frames        int
	Sheets        int
}

// ForItem returns the layout, or false when the title has no sheets yet.
func (s *Service) ForItem(ctx context.Context, id uuid.UUID) (Info, bool, error) {
	r, err := s.q.GetTrickplay(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Info{}, false, nil
	}
	if err != nil {
		return Info{}, false, err
	}
	return Info{
		IntervalMs: markers.TrickplayIntervalMs, Width: int(r.ThumbWidth), Height: int(r.ThumbHeight),
		Columns: markers.TrickplayGrid, Rows: markers.TrickplayGrid, Frames: int(r.Frames), Sheets: int(r.Sheets),
	}, true, nil
}

// SheetPath is where sheet n is, or os.ErrNotExist.
func (s *Service) SheetPath(id uuid.UUID, n int) (string, error) {
	if n < 0 {
		return "", os.ErrNotExist
	}
	return s.store.Path(Kind, id, markers.SheetName(n))
}

// Reconcile queues again every title marked done whose first sheet is gone
// from the derived store, as after a restore or a remount (ADR 0060). It
// returns how many it queued.
func (s *Service) Reconcile(ctx context.Context) (int64, error) {
	done, err := s.q.ListTrickplayDone(ctx)
	if err != nil {
		return 0, err
	}
	var gone []uuid.UUID
	for _, id := range done {
		if _, err := s.SheetPath(id, 0); err != nil {
			gone = append(gone, id)
		}
	}
	if len(gone) == 0 {
		return 0, nil
	}
	return s.q.RequeueTrickplayJobs(ctx, gone)
}
