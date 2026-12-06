package catalog

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// maxABSEntries bounds each list of an import.
const maxABSEntries = 100_000

// ABSProgress is one Audiobookshelf listening record.
type ABSProgress struct {
	ItemID      string // Audiobookshelf's id for the book
	CurrentSec  float64
	Finished    bool
	LastUpdated time.Time // zero when unknown
}

// ABSBookmark is one Audiobookshelf bookmark.
type ABSBookmark struct {
	ItemID  string
	TimeSec float64
	Title   string
}

// ABSImport is what an Audiobookshelf export holds: its books' ids with their
// folders inside the library, the user's progress and their bookmarks.
type ABSImport struct {
	Paths     map[string]string // Audiobookshelf item id -> path relative to its library folder
	Progress  []ABSProgress
	Bookmarks []ABSBookmark
}

// ABSResult says what an import did.
type ABSResult struct {
	Matched   int // distinct books found here
	Unmatched int // Audiobookshelf books not found in a library the caller can see
	Positions int // resume points and finished books added
	Kept      int // books already started here, left as they are
	Bookmarks int
}

// ImportAudiobookshelf adds the caller's Audiobookshelf progress and bookmarks
// to the books here. Books are matched by their folder under the library, so
// it works when Skein reads the same folders. Nothing already started here is
// overwritten, and a repeat import adds nothing.
func (s *Store) ImportAudiobookshelf(ctx context.Context, in ABSImport) (ABSResult, error) {
	if len(in.Paths) > maxABSEntries || len(in.Progress) > maxABSEntries || len(in.Bookmarks) > maxABSEntries {
		return ABSResult{}, fmt.Errorf("%w: at most %d entries per list", ErrInvalid, maxABSEntries)
	}
	var res ABSResult
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		books, err := absBooks(ctx, q, in.Paths)
		if err != nil {
			return err
		}
		matched := map[uuid.UUID]bool{}
		for _, id := range books {
			matched[id] = true
		}
		res.Matched, res.Unmatched = len(matched), len(in.Paths)-len(books)
		for _, p := range in.Progress {
			if book, ok := books[p.ItemID]; ok {
				if err := importProgress(ctx, q, book, p, &res); err != nil {
					return err
				}
			}
		}
		for _, b := range in.Bookmarks {
			book, ok := books[b.ItemID]
			if !ok || b.TimeSec < 0 {
				continue
			}
			title := strings.TrimSpace(b.Title)
			if len(title) > maxBookmarkTitle {
				title = title[:maxBookmarkTitle]
			}
			n, err := q.ImportBookmark(ctx, dbq.ImportBookmarkParams{BookID: book, PositionMs: int64(b.TimeSec * 1000), Title: title})
			if err != nil {
				return err
			}
			res.Bookmarks += int(n)
		}
		return nil
	})
	return res, err
}

// absBooks maps Audiobookshelf item ids to the books here whose folder (or,
// for a single file, whose file) sits at that path under an audiobook library.
func absBooks(ctx context.Context, q *dbq.Queries, rel map[string]string) (map[string]uuid.UUID, error) {
	libs, err := q.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	var roots []string
	for _, l := range libs {
		if l.Kind == media.Audiobooks {
			roots = append(roots, l.Paths...)
		}
	}
	var candidates []string
	for _, r := range rel {
		for _, root := range roots {
			candidates = append(candidates, filepath.Join(root, filepath.FromSlash(r)))
		}
	}
	rows, err := q.BooksForPaths(ctx, candidates)
	if err != nil {
		return nil, err
	}
	byPath := make(map[string]uuid.UUID, len(rows))
	for _, r := range rows {
		byPath[r.Path] = r.ID
	}
	out := make(map[string]uuid.UUID, len(rel))
	for id, r := range rel {
		for _, root := range roots {
			if book, ok := byPath[filepath.Join(root, filepath.FromSlash(r))]; ok {
				out[id] = book
				break
			}
		}
	}
	return out, nil
}

// importProgress stores one record under the shared watched rule: a finished
// book is played with no resume point, and a stop too near the start doesn't count.
func importProgress(ctx context.Context, q *dbq.Queries, book uuid.UUID, p ABSProgress, res *ABSResult) error {
	it, err := q.GetItem(ctx, book)
	if err != nil {
		return err
	}
	resume, watched := media.Settle(int64(p.CurrentSec*1000), deref(it.DurationMs))
	if p.Finished {
		resume, watched = 0, true
	}
	if resume == 0 && !watched {
		return nil
	}
	at := p.LastUpdated
	if at.IsZero() {
		at = time.Now()
	}
	n, err := q.ImportBookProgress(ctx, dbq.ImportBookProgressParams{ItemID: book, PositionMs: resume, LastPlayedAt: at, Played: watched})
	if err != nil {
		return err
	}
	if n == 0 {
		res.Kept++
	} else {
		res.Positions++
	}
	return nil
}
