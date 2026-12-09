package langjobs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// MaxDelay is the most a subtitle delay may move the cues, either way.
const MaxDelay = time.Minute

// ErrBadDelay means a delay is out of range.
var ErrBadDelay = errors.New("the subtitle delay is more than 60 seconds")

// Delay is how much later than their file times the subtitles of item show.
// A nil Service has none.
func (s *Service) Delay(ctx context.Context, item uuid.UUID) (time.Duration, error) {
	if s == nil {
		return 0, nil
	}
	n, err := s.q.GetSubtitleDelay(ctx, item)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return time.Duration(n) * time.Millisecond, err
}

// SetDelay stores the delay of item; zero removes it.
func (s *Service) SetDelay(ctx context.Context, item uuid.UUID, d time.Duration) error {
	if d > MaxDelay || d < -MaxDelay {
		return ErrBadDelay
	}
	if d == 0 {
		return s.q.ClearSubtitleDelay(ctx, item)
	}
	return s.q.SetSubtitleDelay(ctx, dbq.SetSubtitleDelayParams{ItemID: item, DelayMs: int32(d.Milliseconds())})
}
