package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// ContinueChoice is one look-back the caller can pick for Continue watching.
type ContinueChoice struct {
	Days int // 0 is any time
	Name string
}

// DefaultContinueDays is the look-back a new account starts with (ADR 0048).
const DefaultContinueDays = 90

var continueChoices = []ContinueChoice{
	{14, "2 weeks"}, {30, "1 month"}, {90, "3 months"}, {180, "6 months"}, {365, "1 year"}, {0, "Any time"},
}

// ContinueChoices lists the look-backs in the order to show them.
func ContinueChoices() []ContinueChoice { return continueChoices }

// ValidContinueDays reports whether days is one of the choices.
func ValidContinueDays(days int) bool {
	for _, c := range continueChoices {
		if c.Days == days {
			return true
		}
	}
	return false
}

// Continue lists what the caller can keep watching: unfinished titles and the
// next episode of each followed show, most recent first. days limits how far
// back it looks; 0 is no limit.
func (s *Store) Continue(ctx context.Context, days, limit int) (Page, error) {
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLatest
	}
	var page Page
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if page.Items, err = q.ContinueItems(ctx, dbq.ContinueItemsParams{Days: int32(days), MaxRows: int32(limit)}); err != nil {
			return err
		}
		page.Total = len(page.Items)
		page.UserData, err = userData(ctx, q, page.Items)
		return err
	})
	return page, err
}

// DismissContinue sets a movie, or the show an episode belongs to, aside until
// the caller watches it again. Anything else, or anything hidden, is ErrNotFound.
func (s *Store) DismissContinue(ctx context.Context, id uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		n, err := q.DismissContinue(ctx, id)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}
