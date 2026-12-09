// Package history is an account's watch history as an admin sees it. It reads
// as the owning role, so callers must check for admin first (ADR 0031).
package history

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Group is one filter of the history.
type Group string

// The groups.
const (
	Movies     Group = "movies" // movies and TV
	Videos     Group = "videos" // videos libraries
	Music      Group = "music"
	Audiobooks Group = "audiobooks"
)

var kinds = map[Group][]string{
	Movies:     {string(media.Movie), string(media.Episode)},
	Videos:     {string(media.Movie)}, // stored as movies
	Music:      {string(media.Track)},
	Audiobooks: {string(media.Part)},
}

const pageSize = 50

// Entry is one play.
type Entry struct {
	Item            uuid.UUID
	Art             *uuid.UUID
	Title, Subtitle string
	At              time.Time
	Finished        bool
	PositionMs      int64 // where it stopped, when not finished
	DurationMs      int64
}

// Page is entries newest first. Next is the offset of the following page, or 0.
type Page struct {
	Entries []Entry
	Next    int
}

// Store reads watch history.
type Store struct{ q *dbq.Queries }

// New returns a store over the owning role's pool.
func New(pool *pgxpool.Pool) *Store { return &Store{q: dbq.New(pool)} }

// List is one page of a user's history, starting at offset.
func (s *Store) List(ctx context.Context, user uuid.UUID, group Group, offset int) (Page, error) {
	rows, err := s.q.ListWatchHistory(ctx, dbq.ListWatchHistoryParams{
		UserID: user, Kinds: kinds[group], FromVideos: group == Videos, PageSize: pageSize + 1, Skip: int32(max(offset, 0)),
	})
	if err != nil {
		return Page{}, err
	}
	page := Page{Entries: []Entry{}}
	if len(rows) > pageSize {
		rows, page.Next = rows[:pageSize], max(offset, 0)+pageSize
	}
	for _, r := range rows {
		e := Entry{Item: r.ItemID, At: r.At, Finished: r.Finished, PositionMs: r.PositionMs}
		if r.DurationMs != nil {
			e.DurationMs = *r.DurationMs
		}
		e.Title, e.Subtitle, e.Art = media.Describe(media.Facts{
			Kind: r.Kind, ID: r.ItemID, Name: r.Name,
			Year: r.Year, Index: r.IndexNumber, ParentIndex: r.ParentIndexNumber,
			SeriesID: r.SeriesID, ParentID: r.ParentID,
			SeriesName: text(r.SeriesName), ParentName: text(r.ParentName), GrandName: text(r.GrandName),
		})
		// A book is many parts. Show one line per sitting, with no part's progress.
		if r.Kind == media.Part {
			e.Finished, e.PositionMs, e.DurationMs = false, 0, 0
			if n := len(page.Entries); n > 0 && sameSitting(page.Entries[n-1], e) {
				continue
			}
		}
		page.Entries = append(page.Entries, e)
	}
	return page, nil
}

func sameSitting(newer, older Entry) bool {
	return newer.Art != nil && older.Art != nil && *newer.Art == *older.Art && newer.At.Sub(older.At) < 12*time.Hour
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
