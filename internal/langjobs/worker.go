package langjobs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

const (
	idle = 15 * time.Second
	beat = 10 * time.Second
)

// Worker analyses queued titles, one at a time.
type Worker struct {
	s      *Service
	ffmpeg string // reads subtitles; the engine hears the audio
}

// NewWorker returns a Worker that reads subtitles with ffmpeg and hears audio
// with the service's engine.
func NewWorker(s *Service, ffmpeg string) *Worker {
	return &Worker{s: s, ffmpeg: ffmpeg}
}

// Run claims jobs until ctx ends. It waits while the queue is paused or no
// engine answers, and when an engine goes away mid-title, so no job fails for that.
func (w *Worker) Run(ctx context.Context) {
	go w.watch(ctx)
	for ctx.Err() == nil {
		if w.next(ctx) {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(idle):
		}
	}
}

func (w *Worker) next(ctx context.Context) bool {
	set, err := w.s.Settings(ctx)
	if err != nil || set.Paused || !w.s.SpeechReady(ctx) {
		return false
	}
	job, err := w.s.q.ClaimLanguageJob(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("language: claim failed", "err", err)
		}
		return false
	}
	return !w.run(ctx, job) // an engine that went away gets a pause before the next claim
}

type result struct {
	state string
	size  int64
	heard []langfilter.Heard
	lines []langfilter.Line
}

// run hears one title. It returns true when the engine went away and the
// title went back to the queue.
func (w *Worker) run(ctx context.Context, job dbq.ClaimLanguageJobRow) bool {
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	var progress atomic.Int32
	go w.heartbeat(work, cancel, job, &progress)

	res, err := w.analyse(work, job, &progress)
	if work.Err() != nil {
		return false // removed, restarted, or shutting down; a stale beat reclaims it
	}
	if errors.Is(err, hear.ErrMoved) {
		w.release(ctx, job, res)
		return true
	}
	msg := ""
	if err != nil {
		res.state, msg = "failed", err.Error()
		slog.Error("language: analysis failed", "item", job.ItemID, "err", err)
	}
	heard, herr := json.Marshal(append([]langfilter.Heard{}, res.heard...))
	lines, lerr := json.Marshal(append([]langfilter.Line{}, res.lines...))
	if err := errors.Join(herr, lerr); err != nil {
		slog.Error("language: encode", "item", job.ItemID, "err", err)
		return false
	}
	if err := w.s.q.FinishLanguageJob(ctx, dbq.FinishLanguageJobParams{
		ItemID: job.ItemID, Attempt: job.Attempt, State: res.state, Error: msg,
		SourceSize: res.size, Heard: heard, Lines: lines,
	}); err != nil {
		slog.Warn("language: finish failed", "item", job.ItemID, "err", err)
	}
	return false
}

// release puts a title back in the queue with the words heard so far.
func (w *Worker) release(ctx context.Context, job dbq.ClaimLanguageJobRow, res result) {
	heard, err := json.Marshal(append([]langfilter.Heard{}, res.heard...))
	if err == nil {
		err = w.s.q.ReleaseLanguageJob(ctx, dbq.ReleaseLanguageJobParams{
			ItemID: job.ItemID, Attempt: job.Attempt, Heard: heard, SourceSize: res.size,
		})
	}
	if err != nil && ctx.Err() == nil {
		slog.Warn("language: could not return the title to the queue", "item", job.ItemID, "err", err)
		return
	}
	slog.Info("language: the engine went away; the title waits", "item", job.ItemID, "words", len(res.heard))
}

// heartbeat shows the job is alive and stops it when an admin removes it.
func (w *Worker) heartbeat(ctx context.Context, cancel context.CancelFunc, job dbq.ClaimLanguageJobRow, progress *atomic.Int32) {
	tick := time.NewTicker(beat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			n, err := w.s.q.BeatLanguageJob(ctx, dbq.BeatLanguageJobParams{ItemID: job.ItemID, Attempt: job.Attempt, Progress: progress.Load()})
			if err == nil && n == 0 {
				cancel()
			}
		}
	}
}

func (w *Worker) analyse(ctx context.Context, job dbq.ClaimLanguageJobRow, progress *atomic.Int32) (result, error) {
	item, err := w.s.q.GetItem(ctx, job.ItemID)
	if err != nil || item.Path == nil {
		return result{}, errors.Join(errors.New("the title has no file"), err)
	}
	res := result{state: "done"}
	if item.SizeBytes != nil {
		res.size = *item.SizeBytes
	}
	// Without subtitles the audio is still heard.
	if res.lines, err = subtitleLines(ctx, w.ffmpeg, *item.Path, item.Streams); err != nil {
		slog.Warn("language: analysing without subtitles", "item", job.ItemID, "err", err)
	}
	req, err := request(*item.Path, item.Streams)
	if err != nil {
		return res, err
	}
	var total int64
	if item.DurationMs != nil {
		total = *item.DurationMs
	}
	res.heard, err = w.transcribe(ctx, job, req, res.size, total, progress)
	return res, err
}
