package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/insights"
)

// Wrapped is the caller's year of plays. It is built only from the caller's
// own play history and only from items they can still see.
type Wrapped struct {
	Year          int
	Years         []int // years with any plays, newest first
	Kinds         []dbq.WrappedTotalsRow
	Plays         int64
	Minutes       int64 // by item length, so a skipped half-play counts whole
	ActiveDays    int
	LongestStreak int
	Busiest       DayPlays
	Tracks        []WrappedEntry
	Albums        []WrappedEntry
	Artists       []WrappedEntry
	Genres        []dbq.WrappedTopGenresRow
	Screen        []WrappedEntry
	Books         []WrappedEntry
	Insights      []insights.Insight // strongest first
}

// WrappedEntry is one ranked item. ArtID is the item whose picture to show.
type WrappedEntry = dbq.WrappedTopTracksRow

// Wrapped sums up a calendar year in the caller's time zone.
func (s *Store) Wrapped(ctx context.Context, year int, tz string) (Wrapped, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil || year < 2000 || year > 3000 {
		return Wrapped{}, fmt.Errorf("%w: a year and a time zone name such as America/New_York", ErrInvalid)
	}
	since := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
	until := since.AddDate(1, 0, 0)
	w := Wrapped{Year: year}
	err = s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		var err error
		if w.Years, err = wrappedYears(ctx, q, tz); err != nil {
			return err
		}
		if w.Kinds, err = q.WrappedTotals(ctx, dbq.WrappedTotalsParams{Since: since, Until: until}); err != nil {
			return err
		}
		for _, k := range w.Kinds {
			w.Plays += k.Plays
			w.Minutes += k.TotalMs / 60000
		}
		if w.Plays == 0 {
			return nil
		}
		if err := fillWrapped(ctx, q, &w, dbq.WrappedDaysParams{Tz: tz, Since: since, Until: until}); err != nil {
			return err
		}
		w.Insights, err = wrappedInsights(ctx, q, year, loc, since, until)
		return err
	})
	return w, err
}

func wrappedYears(ctx context.Context, q *dbq.Queries, tz string) ([]int, error) {
	rows, err := q.WrappedYears(ctx, tz)
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = int(r)
	}
	return out, err
}
