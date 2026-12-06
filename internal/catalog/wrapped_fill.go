package catalog

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const wrappedTop = 5

// entryRow is the shape every ranked Wrapped query returns.
type entryRow interface {
	~struct {
		ID     uuid.UUID
		Name   string
		ArtID  uuid.UUID
		Detail string
		Plays  int64
	}
}

// entries turns one query's rows into WrappedEntry, passing its error on.
func entries[R entryRow](rows []R, err error) ([]WrappedEntry, error) {
	out := make([]WrappedEntry, len(rows))
	for i, r := range rows {
		out[i] = WrappedEntry(r)
	}
	return out, err
}

// fillWrapped adds the rankings and day statistics to w. The days query
// carries the period and zone; the rankings share its period.
func fillWrapped(ctx context.Context, q *dbq.Queries, w *Wrapped, days dbq.WrappedDaysParams) error {
	top := dbq.WrappedTopTracksParams{Since: days.Since, Until: days.Until, MaxRows: wrappedTop}
	var err error
	if w.Tracks, err = entries(q.WrappedTopTracks(ctx, top)); err != nil {
		return err
	}
	if w.Albums, err = entries(q.WrappedTopAlbums(ctx, dbq.WrappedTopAlbumsParams(top))); err != nil {
		return err
	}
	if w.Artists, err = entries(q.WrappedTopArtists(ctx, dbq.WrappedTopArtistsParams(top))); err != nil {
		return err
	}
	if w.Screen, err = entries(q.WrappedTopScreen(ctx, dbq.WrappedTopScreenParams(top))); err != nil {
		return err
	}
	// Books are a list, not a podium: every one finished, up to a page.
	books := dbq.WrappedBooksParams{Since: days.Since, Until: days.Until, MaxRows: 50}
	if w.Books, err = entries(q.WrappedBooks(ctx, books)); err != nil {
		return err
	}
	if w.Genres, err = q.WrappedTopGenres(ctx, dbq.WrappedTopGenresParams(top)); err != nil {
		return err
	}
	rows, err := q.WrappedDays(ctx, days)
	if err != nil {
		return err
	}
	list := make([]DayPlays, len(rows))
	for i, r := range rows {
		list[i] = DayPlays{Day: time.Date(r.Day.Time.Year(), r.Day.Time.Month(), r.Day.Time.Day(), 0, 0, 0, 0, time.UTC), Plays: r.Plays}
	}
	w.ActiveDays = len(list)
	w.LongestStreak, w.Busiest = dayStats(list)
	return nil
}
