package catalog

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// File is what a player needs from a playable item or extra: where it is,
// what is in it, and where the caller left off.
type File struct {
	Kind       media.ItemKind // empty for an extra
	ID         uuid.UUID
	Path       string
	Container  string
	Streams    media.Streams
	DurationMs int64
	SizeBytes  int64
	ResumeMs   int64
	Extra      bool // a trailer or other bonus video; it has no watch state
}

// File finds the playable file behind id, which is a movie, an episode or
// an extra. Series, seasons and anything in a hidden library are
// ErrNotFound.
func (s *Store) File(ctx context.Context, id uuid.UUID) (File, error) {
	var f File
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		var err error
		f, err = file(ctx, q, id)
		return err
	})
	return f, err
}

func file(ctx context.Context, q *dbq.Queries, id uuid.UUID) (File, error) {
	it, err := q.GetItem(ctx, id)
	if err == nil {
		if !it.Kind.Playable() || it.Path == nil {
			return File{}, ErrNotFound
		}
		f := File{Kind: it.Kind, ID: it.ID, Path: *it.Path, Container: deref(it.Container), Streams: it.Streams, DurationMs: deref(it.DurationMs), SizeBytes: deref(it.SizeBytes)}
		rows, err := q.UserDataForItems(ctx, []uuid.UUID{id})
		if err == nil && len(rows) > 0 {
			f.ResumeMs = rows[0].PositionMs
		}
		return f, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return File{}, err
	}
	x, err := q.GetExtra(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return File{}, ErrNotFound
	}
	return File{ID: x.ID, Path: x.Path, Container: deref(x.Container), Streams: x.Streams, DurationMs: deref(x.DurationMs), SizeBytes: deref(x.SizeBytes), Extra: true}, err
}

// ReportProgress records where the caller is in a movie or episode. Past
// media.WatchedFraction the title becomes watched and its resume point
// clears; stops before media.MinResume don't count as progress. Extras have
// no watch state, so only their viewing time is kept, for the budget.
func (s *Store) ReportProgress(ctx context.Context, id uuid.UUID, positionMs int64) (UserData, error) {
	var out UserData
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		lead, err := leadOf(ctx, q, id) // a version reports as its title (ADR 0080)
		if err != nil {
			return err
		}
		id = lead
		if book, err := q.GetItem(ctx, id); err == nil && book.Kind == media.Book {
			out, err = saveSettled(ctx, q, book, positionMs) // a book is one title across its files
			return err
		}
		f, err := file(ctx, q, id)
		if err != nil {
			return err
		}
		if f.Kind.IsAudio() { // a track has no resume point; a part's is its book's
			it, err := q.GetItem(ctx, id)
			if err != nil {
				return err
			}
			if f.Kind == media.Part {
				out, err = reportPart(ctx, q, it, positionMs)
				return err
			}
			m, err := userData(ctx, q, []Item{it})
			out = m[id]
			return err
		}
		if err := recordWatch(ctx, q, id, positionMs); err != nil || f.Extra {
			return err
		}
		it, err := q.GetItem(ctx, id)
		if err != nil {
			return err
		}
		out, err = saveSettled(ctx, q, it, positionMs)
		return err
	})
	return out, err
}

// saveSettled stores a position under the shared watched rule and returns the
// caller's resulting data for the item.
func saveSettled(ctx context.Context, q *dbq.Queries, it Item, positionMs int64) (UserData, error) {
	resume, watched := media.Settle(positionMs, deref(it.DurationMs))
	if err := q.SaveProgress(ctx, dbq.SaveProgressParams{ItemID: it.ID, PositionMs: resume, Watched: watched}); err != nil {
		return UserData{}, err
	}
	m, err := userData(ctx, q, []Item{it})
	return m[it.ID], err
}

// Resume lists the caller's unfinished movies and episodes, most recently
// watched first.
func (s *Store) Resume(ctx context.Context, limit int) (Page, error) {
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLatest
	}
	var page Page
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if page.Items, err = q.ResumeItems(ctx, int32(limit)); err != nil {
			return err
		}
		page.Total = len(page.Items)
		page.UserData, err = userData(ctx, q, page.Items)
		return err
	})
	return page, err
}

// NextUp lists, for each series the caller has watched, the next episode to
// watch, most recently watched series first. A non-nil series limits it to
// that one show.
func (s *Store) NextUp(ctx context.Context, series *uuid.UUID, limit int) (Page, error) {
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLatest
	}
	var page Page
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if page.Items, err = q.NextUpItems(ctx, dbq.NextUpItemsParams{MaxRows: int32(limit), SeriesID: series}); err != nil {
			return err
		}
		page.Total = len(page.Items)
		page.UserData, err = userData(ctx, q, page.Items)
		return err
	})
	return page, err
}

// Following holds the episode after this one, if there is one. ErrNotFound
// means the caller can't see the item.
func (s *Store) Following(ctx context.Context, id uuid.UUID) (Page, error) {
	if _, err := s.Item(ctx, id); err != nil {
		return Page{}, err
	}
	var page Page
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if page.Items, err = q.FollowingEpisode(ctx, id); err != nil {
			return err
		}
		page.Total = len(page.Items)
		page.UserData, err = userData(ctx, q, page.Items)
		return err
	})
	return page, err
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
