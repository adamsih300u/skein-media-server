package convertjobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Event is one line of a job's log.
type Event struct {
	Attempt int
	At      time.Time
	Text    string
}

// Events returns a job's log, oldest first.
func (s *Service) Events(ctx context.Context, id uuid.UUID) ([]Event, error) {
	if _, err := s.q.GetConvertJobState(ctx, id); err != nil {
		return nil, mapErr(err)
	}
	rows, err := s.q.ListConvertEvents(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, r := range rows {
		out[i] = Event{Attempt: int(r.Attempt), At: r.At, Text: r.Text}
	}
	return out, nil
}

// log adds a line to the job's log. A failure is logged and ignored: the log
// never stops a conversion.
func (w *Worker) log(ctx context.Context, job dbq.ClaimConvertJobRow, text string) {
	err := w.s.q.AddConvertEvent(ctx, dbq.AddConvertEventParams{JobID: job.ID, Attempt: job.Attempt, Text: text})
	if err != nil && ctx.Err() == nil {
		slog.Warn("convert: could not save a log line", "job", job.ID, "err", err)
	}
}

// status saves what a machine reports about the job.
func (w *Worker) status(ctx context.Context, job dbq.ClaimConvertJobRow, st convert.Status) {
	err := w.s.q.SetConvertStatus(ctx, dbq.SetConvertStatusParams{
		ID: job.ID, Attempt: job.Attempt, Stage: string(st.Stage), Encoder: st.Encoder, Hardware: st.Hardware,
		Quality: int32(st.Quality), Score: st.Score, Speed: st.Speed,
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("convert: could not save the status", "job", job.ID, "err", err)
	}
	if st.Note != "" {
		w.log(ctx, job, st.Note)
	}
}
