package langjobs

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

const (
	// saveEvery is the most work a restart can lose.
	saveEvery = time.Minute
	// overlapMs is heard again, so no word is cut where the audio resumes.
	overlapMs = 5000
)

// transcribe hears the audio of a job, carrying on from the words an earlier
// run saved for the same file. It saves as it goes, and returns what it has
// even when it fails, so a retry carries on too.
func (w *Worker) transcribe(ctx context.Context, job dbq.ClaimLanguageJobRow, req hear.Request, size, total int64, progress *atomic.Int32) ([]langfilter.Heard, error) {
	words := []langfilter.Heard{}
	if job.SourceSize == size {
		if err := json.Unmarshal(job.Heard, &words); err != nil {
			slog.Warn("language: starting over, saved words are unreadable", "item", job.ItemID, "err", err)
			words = []langfilter.Heard{}
		}
	}
	at := func(ms int64) {
		if total > 0 {
			progress.Store(int32(min(99, ms*100/total)))
		}
	}
	var cut, from int64
	if len(words) > 0 {
		cut = words[len(words)-1].EndMs
		from = max(0, cut-overlapMs)
		at(cut)
	}
	var saved time.Time
	req.FromMs = from
	err := w.s.Engine.Hear(ctx, req, hear.Sink{
		Start: func(node string) {
			err := w.s.q.SetLanguageNode(ctx, dbq.SetLanguageNodeParams{ItemID: job.ItemID, Attempt: job.Attempt, Node: node})
			if err != nil && ctx.Err() == nil {
				slog.Warn("language: could not record the node", "item", job.ItemID, "err", err)
			}
		},
		Word: func(h langfilter.Heard) {
			if (h.StartMs+h.EndMs)/2 <= cut {
				return // already have it
			}
			words = append(words, h)
			at(h.EndMs)
			if time.Since(saved) >= saveEvery {
				saved = time.Now()
				w.save(ctx, job, size, words)
			}
		},
	})
	return words, err
}

func (w *Worker) save(ctx context.Context, job dbq.ClaimLanguageJobRow, size int64, words []langfilter.Heard) {
	heard, err := json.Marshal(words)
	if err == nil {
		err = w.s.q.SaveLanguageHeard(ctx, dbq.SaveLanguageHeardParams{
			ItemID: job.ItemID, Attempt: job.Attempt, Heard: heard, SourceSize: size,
		})
	}
	if err != nil && ctx.Err() == nil {
		slog.Warn("language: could not save progress", "item", job.ItemID, "err", err)
	}
}
