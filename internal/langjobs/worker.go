package langjobs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/langfilter"
)

const (
	idle = 15 * time.Second
	beat = 10 * time.Second
)

// Worker analyses queued titles, one at a time.
type Worker struct {
	s       *Service
	ffmpeg  string
	scratch string
}

// NewWorker keeps the extracted audio under dataDir while it works.
func NewWorker(s *Service, ffmpeg, dataDir string) *Worker {
	return &Worker{s: s, ffmpeg: ffmpeg, scratch: filepath.Join(dataDir, "language")}
}

// Run claims jobs until ctx ends. It waits while the queue is paused or the
// speech service does not answer, so jobs are not failed for that.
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
	if err != nil || set.Paused || !w.s.Speech.Ready(ctx) {
		return false
	}
	job, err := w.s.q.ClaimLanguageJob(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("language: claim failed", "err", err)
		}
		return false
	}
	w.run(ctx, job)
	return true
}

type result struct {
	state string
	size  int64
	heard []langfilter.Heard
	lines []langfilter.Line
}

func (w *Worker) run(ctx context.Context, job dbq.ClaimLanguageJobRow) {
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	var progress atomic.Int32
	go w.heartbeat(work, cancel, job, &progress)

	res, err := w.analyse(work, job, &progress)
	if work.Err() != nil {
		return // removed, restarted, or shutting down; a stale beat reclaims it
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
		return
	}
	if err := w.s.q.FinishLanguageJob(ctx, dbq.FinishLanguageJobParams{
		ItemID: job.ItemID, Attempt: job.Attempt, State: res.state, Error: msg,
		SourceSize: res.size, Heard: heard, Lines: lines,
	}); err != nil {
		slog.Warn("language: finish failed", "item", job.ItemID, "err", err)
	}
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
	if err := os.MkdirAll(w.scratch, 0o700); err != nil {
		return res, err
	}
	pcm := filepath.Join(w.scratch, job.ItemID.String()+".pcm")
	defer os.Remove(pcm)
	if err := extract(ctx, w.ffmpeg, *item.Path, pcm, item.Streams); err != nil {
		return res, err
	}
	var total int64
	if item.DurationMs != nil {
		total = *item.DurationMs
	}
	res.heard, err = w.s.Speech.Transcribe(ctx, pcm, func(at int64) {
		if total > 0 {
			progress.Store(int32(min(99, at*100/total)))
		}
	})
	return res, err
}
