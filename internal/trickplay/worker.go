package trickplay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // the sheets are JPEG
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/joblane"
	"github.com/adamsih300u/skein/internal/markers"
)

const beat = 10 * time.Second

// Worker takes queued titles and cuts their sheets.
type Worker struct{ s *Service }

// NewWorker returns a Worker for the service.
func NewWorker(s *Service) *Worker { return &Worker{s: s} }

// Run claims jobs until ctx ends, in as many loops as there are machines that
// may work at once.
func (w *Worker) Run(ctx context.Context, loops int) {
	joblane.Lane{Fill: w.fill, Next: w.next}.Run(ctx, loops)
}

func (w *Worker) fill(ctx context.Context) {
	if n, err := w.s.Queue(ctx); err != nil && ctx.Err() == nil {
		slog.Warn("trickplay: queueing failed", "err", err)
	} else if n > 0 {
		slog.Info("trickplay: titles queued", "count", n)
	}
}

func (w *Worker) next(ctx context.Context) bool {
	if w.s.Engine == nil || !w.s.Engine.Ready(ctx) {
		return false
	}
	if !w.s.store.Roomy() { // Summary tells the admin
		return false
	}
	job, err := w.s.q.ClaimTrickplayJob(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("trickplay: claim failed", "err", err)
		}
		return false
	}
	return w.run(ctx, job)
}

// run cuts one title. It returns false when no machine took it.
func (w *Worker) run(parent context.Context, job dbq.ClaimTrickplayJobRow) bool {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	go w.heartbeat(ctx, cancel, job)

	res, moved, err := w.cut(ctx, job)
	if ctx.Err() != nil {
		return false // taken by another worker, or shutting down; a stale beat reclaims it
	}
	switch {
	case moved:
		w.release(parent, job)
		return false
	case err != nil:
		slog.Error("trickplay: cutting failed", "item", job.ItemID, "err", err)
		w.finish(parent, job, "failed", err.Error(), result{})
	default:
		w.finish(parent, job, "done", "", res)
	}
	return true
}

// result is what a finished title records.
type result struct {
	size, stored   int64 // the source file's size; bytes of sheets stored
	sheets, frames int
	width, height  int
}

func (w *Worker) cut(ctx context.Context, job dbq.ClaimTrickplayJobRow) (result, bool, error) {
	src, err := w.s.q.GetMarkerSource(ctx, job.ItemID)
	if err != nil || src.Path == nil {
		return result{}, false, errors.Join(errors.New("the title has no file"), err)
	}
	var dur int64
	if src.DurationMs != nil {
		dur = *src.DurationMs
	}
	req := markers.Request{Op: markers.Trickplay, Path: *src.Path, DurationMs: dur, SizeBytes: src.SizeBytes}
	req.Started = func(node string) {
		err := w.s.q.SetTrickplayNode(ctx, dbq.SetTrickplayNodeParams{ItemID: job.ItemID, Attempt: job.Attempt, Node: node})
		if err != nil && ctx.Err() == nil {
			slog.Warn("trickplay: could not record the node", "item", job.ItemID, "err", err)
		}
	}
	rep, err := w.s.Engine.Analyse(ctx, req)
	if errors.Is(err, markers.ErrMoved) {
		return result{}, true, nil
	}
	if err != nil {
		return result{}, false, err
	}
	return w.save(job, src.SizeBytes, dur, rep.Sheets)
}

// save stores the sheets and works out the frame size from the first one.
func (w *Worker) save(job dbq.ClaimTrickplayJobRow, size, dur int64, sheets [][]byte) (result, bool, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(sheets[0]))
	if err != nil {
		return result{}, false, fmt.Errorf("the first sheet is not a picture: %w", err)
	}
	files := make(map[string][]byte, len(sheets))
	total := 0
	for i, b := range sheets {
		files[markers.SheetName(i)] = b
		total += len(b)
	}
	if err := w.s.store.Replace(Kind, job.ItemID, files); err != nil {
		return result{}, false, err
	}
	frames := min(markers.TrickplayFrames(dur), len(sheets)*markers.TrickplayGrid*markers.TrickplayGrid)
	return result{
		size: size, sheets: len(sheets), frames: frames,
		width: cfg.Width / markers.TrickplayGrid, height: cfg.Height / markers.TrickplayGrid, stored: int64(total),
	}, false, nil
}

func (w *Worker) heartbeat(ctx context.Context, cancel context.CancelFunc, job dbq.ClaimTrickplayJobRow) {
	tick := time.NewTicker(beat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			n, err := w.s.q.BeatTrickplayJob(ctx, dbq.BeatTrickplayJobParams{ItemID: job.ItemID, Attempt: job.Attempt})
			if err == nil && n == 0 {
				cancel()
			}
		}
	}
}

func (w *Worker) release(ctx context.Context, job dbq.ClaimTrickplayJobRow) {
	err := w.s.q.ReleaseTrickplayJob(ctx, dbq.ReleaseTrickplayJobParams{ItemID: job.ItemID, Attempt: job.Attempt})
	if err != nil && ctx.Err() == nil {
		slog.Warn("trickplay: could not return the title to the queue", "item", job.ItemID, "err", err)
	}
}

func (w *Worker) finish(ctx context.Context, job dbq.ClaimTrickplayJobRow, state, msg string, r result) {
	err := w.s.q.FinishTrickplayJob(ctx, dbq.FinishTrickplayJobParams{
		ItemID: job.ItemID, Attempt: job.Attempt, State: state, Error: msg, SourceSize: r.size,
		Sheets: int32(r.sheets), Frames: int32(r.frames), ThumbWidth: int32(r.width), ThumbHeight: int32(r.height), Bytes: r.stored,
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("trickplay: finish failed", "item", job.ItemID, "err", err)
	}
}
