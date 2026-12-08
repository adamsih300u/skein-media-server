package artwork

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

const (
	pollInterval = 3 * time.Second
	heartbeat    = 15 * time.Second
	recheckAfter = 30 * 24 * time.Hour // how long an item's art check stays fresh
	pageSize     = 200
	parallel     = 4 // items in flight; providers rate-limit themselves
)

// kindOrder processes series before their seasons and episodes, so those
// can use the series' freshly resolved ids.
var kindOrder = []media.ItemKind{media.Series, media.Movie, media.Season, media.Episode}

// Worker claims art jobs from the queue. Any number of catalog processes
// can run one against the same database.
type Worker struct {
	q *dbq.Queries
	r *Refresher
}

// NewWorker returns a Worker that refreshes with r.
func NewWorker(pool *pgxpool.Pool, r *Refresher) *Worker {
	return &Worker{q: dbq.New(pool), r: r}
}

// Run claims jobs until ctx ends.
func (w *Worker) Run(ctx context.Context) {
	slog.Info("art worker started", "providers", w.r.Providers.Names())
	for {
		job, err := w.q.ClaimArt(ctx)
		switch {
		case err == nil:
			w.runJob(ctx, job)
			continue
		case errors.Is(err, pgx.ErrNoRows):
		case ctx.Err() != nil:
			return
		default:
			slog.Warn("art worker: claim failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pollInterval):
		}
	}
}

// jobState is one job's progress and shared lookups.
type jobState struct {
	lib    dbq.Library
	force  bool
	cutoff time.Time // items checked before this are due again
	items  atomic.Int32
	saved  atomic.Int32
	mu     sync.Mutex
	series map[uuid.UUID]seriesInfo
}

type seriesInfo struct {
	ids  media.ProviderIDs
	path string
}

func (w *Worker) runJob(ctx context.Context, job dbq.ArtJob) {
	lib, err := w.q.GetLibrary(ctx, job.LibraryID)
	if err != nil {
		w.finish(ctx, job, &jobState{}, err)
		return
	}
	st := &jobState{lib: lib, force: job.Force, series: map[uuid.UUID]seriesInfo{}}
	hbCtx, stopHB := context.WithCancel(ctx)
	go w.beat(hbCtx, job.ID, st)
	start := time.Now()
	// Videos are never looked up online: their names would match strangers.
	if lib.Kind != media.Videos && (lib.Options.FetchMissingArt || st.fetchMeta()) && w.r.Providers.Enabled() {
		err = w.process(ctx, st)
	}
	stopHB()
	if ctx.Err() != nil {
		return // shutting down; another worker reclaims the job
	}
	slog.Info("art job finished", "library", lib.Name, "items", st.items.Load(), "saved", st.saved.Load(),
		"took", time.Since(start).Round(time.Second))
	w.finish(ctx, job, st, err)
}

// process walks every due item, page by page, a few at a time.
func (w *Worker) process(ctx context.Context, st *jobState) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	st.cutoff = time.Now().Add(-recheckAfter)
	for _, kind := range kindOrder {
		after := uuid.Nil
		for {
			rows, err := w.q.ArtCandidates(ctx, dbq.ArtCandidatesParams{
				LibraryID: st.lib.ID, Kind: kind, After: after, Force: st.force, Meta: st.fetchMeta(), CheckedBefore: &st.cutoff, PageSize: pageSize,
			})
			if err != nil {
				return errors.Join(err, context.Cause(ctx))
			}
			if len(rows) == 0 {
				break
			}
			var wg sync.WaitGroup
			sem := make(chan struct{}, parallel)
			for _, row := range rows {
				sem <- struct{}{}
				wg.Go(func() {
					defer func() { <-sem }()
					if err := w.item(ctx, st, row); err != nil {
						cancel(err) // a bad key or a dead database stops the job
					}
				})
			}
			wg.Wait()
			if err := context.Cause(ctx); err != nil {
				return err
			}
			after = rows[len(rows)-1].ID
		}
	}
	return nil
}

func (w *Worker) beat(ctx context.Context, id int64, st *jobState) {
	t := time.NewTicker(heartbeat)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = w.q.HeartbeatArt(ctx, dbq.HeartbeatArtParams{ID: id, ItemsDone: st.items.Load(), ImagesSaved: st.saved.Load()})
		}
	}
}

func (w *Worker) finish(ctx context.Context, job dbq.ArtJob, st *jobState, jobErr error) {
	state, msg := "done", ""
	if jobErr != nil {
		state, msg = "failed", w.r.HTTP.Redact(jobErr.Error())
		slog.Error("art job failed", "library", job.LibraryID, "err", msg)
	}
	if err := w.q.FinishArt(ctx, dbq.FinishArtParams{
		ID: job.ID, State: state, Error: msg, ItemsDone: st.items.Load(), ImagesSaved: st.saved.Load(),
	}); err != nil {
		slog.Warn("art worker: finish failed", "job", job.ID, "err", err)
	}
}
