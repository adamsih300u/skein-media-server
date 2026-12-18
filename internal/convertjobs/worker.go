package convertjobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/joblane"
)

const beat = 10 * time.Second

// Worker takes queued titles and sends them to machines to convert.
type Worker struct {
	s      *Service
	Engine convert.Engine // nil until the api role has a worker pool
}

// NewWorker returns a Worker for the service.
func NewWorker(s *Service, e convert.Engine) *Worker { return &Worker{s: s, Engine: e} }

// Run claims jobs until ctx ends, in as many loops as there are machines that
// may work at once.
func (w *Worker) Run(ctx context.Context, loops int) {
	joblane.Lane{Fill: func(context.Context) {}, Next: w.next}.Run(ctx, loops)
}

// next runs one job. It returns false when there was nothing to do, or no
// machine took the file.
func (w *Worker) next(ctx context.Context) bool {
	if w.Engine == nil || !w.Engine.Ready(ctx) {
		return false
	}
	open, err := w.s.OpenProfiles(ctx, time.Now())
	if err != nil {
		slog.Warn("convert: read the schedules failed", "err", err)
		return false
	}
	job, err := w.s.q.ClaimConvertJob(ctx, open)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("convert: claim failed", "err", err)
		}
		return false
	}
	w.log(ctx, job, fmt.Sprintf("Attempt %d claimed.", job.Attempt))
	return w.run(ctx, job)
}

// run converts one title. It returns true when the job ended, and false when
// no machine took it and it went back to the queue.
func (w *Worker) run(parent context.Context, job dbq.ClaimConvertJobRow) bool {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	progress := newProgress()
	go w.heartbeat(ctx, cancel, job, progress)

	rep, err := w.convert(ctx, job, progress)
	if ctx.Err() != nil {
		return false // removed, taken by another worker or shutting down; a stale beat reclaims it
	}
	switch {
	case errors.Is(err, convert.ErrMoved):
		w.log(parent, job, "No machine took the file: "+err.Error()+" It returns to the queue.")
		w.release(parent, job)
		return false
	case err != nil:
		slog.Error("convert: failed", "item", job.ItemID, "err", err)
		w.log(parent, job, "Failed: "+err.Error())
		w.finish(parent, job, "failed", err.Error(), rep)
	case rep.Matched && rep.Skipped != "":
		w.log(parent, job, "Done: "+rep.Skipped+". Nothing was written.")
		w.finish(parent, job, "matched", "", rep)
	case rep.Matched:
		w.log(parent, job, "Done: the file already matches the profile.")
		w.finish(parent, job, "matched", "", rep)
	default:
		if err := w.apply(parent, job, rep); err != nil {
			w.finish(parent, job, "failed", "the file converted but the library did not update: "+err.Error(), rep)
			return true
		}
		w.log(parent, job, fmt.Sprintf("Done: %d bytes became %d bytes.", rep.SourceSize, rep.ResultSize))
		w.finish(parent, job, "done", "", rep)
	}
	return true
}

func (w *Worker) convert(ctx context.Context, job dbq.ClaimConvertJobRow, p *progress) (convert.Reply, error) {
	src, err := w.s.q.GetMarkerSource(ctx, job.ItemID)
	if err != nil || src.Path == nil {
		return convert.Reply{}, errors.Join(errors.New("the title has no file"), err)
	}
	prof, err := w.s.Profile(ctx, job.ProfileID)
	if err != nil {
		return convert.Reply{}, err
	}
	return w.Engine.Convert(ctx, convert.Request{
		Path: *src.Path, Profile: prof,
		Started: func(node string) {
			err := w.s.q.SetConvertNode(ctx, dbq.SetConvertNodeParams{ID: job.ID, Attempt: job.Attempt, Node: node})
			if err != nil && ctx.Err() == nil {
				slog.Warn("convert: could not record the node", "item", job.ItemID, "err", err)
			}
			w.log(ctx, job, "Machine "+node+" took the file.")
		},
		Progress: p.set,
		Status:   func(st convert.Status) { w.status(ctx, job, st) },
	})
}

// scanDelay lets a run of finished files become one scan of their library.
const scanDelay = 30 * time.Second

// apply points a replaced title at its new file. Keep both leaves the title
// alone and asks for a scan of its library, which finds the new file (ADR 0082).
func (w *Worker) apply(ctx context.Context, job dbq.ClaimConvertJobRow, rep convert.Reply) error {
	prof, err := w.s.Profile(ctx, job.ProfileID)
	if err != nil {
		return err
	}
	if prof.Output != convert.Replace {
		return w.s.RequestScan(ctx, job.ItemID)
	}
	return w.s.q.ApplyConvertedItem(ctx, dbq.ApplyConvertedItemParams{
		ID: job.ItemID, Path: rep.Path, SizeBytes: &rep.ResultSize, DurationMs: &rep.DurationMs, Streams: rep.Streams,
	})
}

// release puts a title back in the queue.
func (w *Worker) release(ctx context.Context, job dbq.ClaimConvertJobRow) {
	err := w.s.q.ReleaseConvertJob(ctx, dbq.ReleaseConvertJobParams{ID: job.ID, Attempt: job.Attempt})
	if err != nil && ctx.Err() == nil {
		slog.Warn("convert: could not return the title to the queue", "item", job.ItemID, "err", err)
	}
}

func (w *Worker) finish(ctx context.Context, job dbq.ClaimConvertJobRow, state, msg string, rep convert.Reply) {
	err := w.s.q.FinishConvertJob(ctx, dbq.FinishConvertJobParams{
		ID: job.ID, Attempt: job.Attempt, State: state, Error: msg,
		SourceSize: rep.SourceSize, ResultSize: rep.ResultSize, ResultPath: rep.Path,
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("convert: finish failed", "item", job.ItemID, "err", err)
	}
}

// heartbeat shows the job is alive and stops it when it was removed or taken.
func (w *Worker) heartbeat(ctx context.Context, cancel context.CancelFunc, job dbq.ClaimConvertJobRow, p *progress) {
	tick := time.NewTicker(beat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			n, err := w.s.q.BeatConvertJob(ctx, dbq.BeatConvertJobParams{ID: job.ID, Attempt: job.Attempt, Progress: p.get()})
			if err == nil && n == 0 {
				cancel()
			}
		}
	}
}
