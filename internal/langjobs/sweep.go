package langjobs

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const sweepEvery = time.Minute

// watch sweeps beside the queue, so a long analysis does not hold it up.
func (w *Worker) watch(ctx context.Context) {
	tick := time.NewTicker(sweepEvery)
	defer tick.Stop()
	for {
		if err := w.Sweep(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("language: subtitle check failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Sweep looks again at every title without subtitle lines. A waiting one is
// flagged for the admin. An analysed one takes the lines of a new subtitle
// file, without hearing the audio again.
func (w *Worker) Sweep(ctx context.Context) error {
	jobs, err := w.s.q.ListLanguageJobsWithoutLines(ctx)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.Path == nil || ctx.Err() != nil {
			continue
		}
		if j.State == "done" {
			w.addLines(ctx, j)
			continue
		}
		_, found := subtitleTrack(*j.Path, j.Streams)
		if found == j.NoSubtitles {
			if err := w.s.q.FlagLanguageSubtitles(ctx, dbq.FlagLanguageSubtitlesParams{ItemID: j.ItemID, NoSubtitles: !found}); err != nil {
				return err
			}
		}
	}
	return nil
}

// addLines reads only files beside the video: a change inside the video
// changes its size, and the title is then analysed again.
func (w *Worker) addLines(ctx context.Context, j dbq.ListLanguageJobsWithoutLinesRow) {
	lines, err := subtitleLines(ctx, w.ffmpeg, *j.Path, nil)
	if err == nil && len(lines) > 0 {
		var raw []byte
		if raw, err = json.Marshal(lines); err == nil {
			err = w.s.q.AddLanguageLines(ctx, dbq.AddLanguageLinesParams{ItemID: j.ItemID, Lines: raw})
		}
	}
	if err != nil {
		slog.Warn("language: new subtitles not read", "item", j.ItemID, "err", err)
	}
}
