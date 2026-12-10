package markerjobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/media"
)

// run analyses one title. It returns true when the title was finished, and
// false when no machine took it and it went back to the queue.
func (w *Worker) run(parent context.Context, job dbq.ClaimMarkerJobRow) bool {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	go w.heartbeat(ctx, cancel, job)

	credits, moved, err := w.analyse(ctx, job)
	if ctx.Err() != nil {
		return false // taken by another worker, or shutting down; a stale beat reclaims it
	}
	switch {
	case moved:
		w.release(parent, job)
		return false
	case err != nil:
		slog.Error("markers: analysis failed", "item", job.ItemID, "err", err)
		w.finish(parent, job, "failed", err.Error(), false, nil)
	default:
		w.finish(parent, job, "done", "", true, credits)
	}
	return true
}

// analyse does the steps a title still needs. credits is where they start, or
// nil when none were found. moved is true when no machine took a step.
func (w *Worker) analyse(ctx context.Context, job dbq.ClaimMarkerJobRow) (credits *int64, moved bool, err error) {
	src, err := w.s.q.GetMarkerSource(ctx, job.ItemID)
	if err != nil || src.Path == nil {
		return nil, false, errors.Join(errors.New("the title has no file"), err)
	}
	has, doneCredits := job.HasFingerprint, job.CreditsDone
	if job.SourceSize != src.SizeBytes {
		err = w.s.q.StartMarkerFile(ctx, dbq.StartMarkerFileParams{ItemID: job.ItemID, Attempt: job.Attempt, SourceSize: src.SizeBytes})
		if err != nil {
			return nil, false, err
		}
		has, doneCredits = false, false
	}
	var dur int64
	if src.DurationMs != nil {
		dur = *src.DurationMs
	}
	if src.Kind == media.Episode && src.ParentID != nil && !has {
		rep, moved, err := w.step(ctx, job, markers.Request{Op: markers.Fingerprint, Path: *src.Path, DurationMs: dur})
		if moved || err != nil {
			return nil, moved, err
		}
		if err := w.saveFingerprint(ctx, job, src, rep.Fingerprint); err != nil {
			return nil, false, err
		}
	}
	if !doneCredits {
		rep, moved, err := w.step(ctx, job, markers.Request{Op: markers.Credits, Path: *src.Path, DurationMs: dur})
		if moved || err != nil {
			return nil, moved, err
		}
		return rep.CreditsAtMs, false, nil
	}
	return w.savedCredits(ctx, job), false, nil
}

// step sends one request to a machine and records the step and the node.
func (w *Worker) step(ctx context.Context, job dbq.ClaimMarkerJobRow, req markers.Request) (markers.Reply, bool, error) {
	req.Started = func(node string) {
		err := w.s.q.SetMarkerStep(ctx, dbq.SetMarkerStepParams{ItemID: job.ItemID, Attempt: job.Attempt, Step: string(req.Op), Node: node})
		if err != nil && ctx.Err() == nil {
			slog.Warn("markers: could not record the node", "item", job.ItemID, "err", err)
		}
	}
	rep, err := w.s.Engine.Analyse(ctx, req)
	if errors.Is(err, markers.ErrMoved) {
		return rep, true, nil
	}
	if err != nil {
		return rep, false, fmt.Errorf("%s: %w", req.Op, err)
	}
	return rep, false, nil
}

// savedCredits returns the credits an earlier turn found.
func (w *Worker) savedCredits(ctx context.Context, job dbq.ClaimMarkerJobRow) *int64 {
	m, err := w.s.q.GetItemMarkers(ctx, job.ItemID)
	if err != nil {
		return nil
	}
	return m.CreditsStartMs
}

// release puts a title back in the queue; what it found stays.
func (w *Worker) release(ctx context.Context, job dbq.ClaimMarkerJobRow) {
	err := w.s.q.ReleaseMarkerJob(ctx, dbq.ReleaseMarkerJobParams{ItemID: job.ItemID, Attempt: job.Attempt})
	if err != nil && ctx.Err() == nil {
		slog.Warn("markers: could not return the title to the queue", "item", job.ItemID, "err", err)
	}
}

func (w *Worker) finish(ctx context.Context, job dbq.ClaimMarkerJobRow, state, msg string, credits bool, at *int64) {
	err := w.s.q.FinishMarkerJob(ctx, dbq.FinishMarkerJobParams{
		ItemID: job.ItemID, Attempt: job.Attempt, State: state, Error: msg, CreditsDone: credits, CreditsStartMs: at,
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("markers: finish failed", "item", job.ItemID, "err", err)
	}
}
