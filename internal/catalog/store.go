// Package catalog is the one read/write layer over libraries and items.
// The native API and every compat adapter go through it, so filtering,
// sorting and paging behave the same for every client.
package catalog

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// ErrNotFound is returned when an item or library does not exist.
var ErrNotFound = errors.New("not found")

// Item is a catalog item as stored.
type Item = dbq.Item

// Store reads and writes the catalog.
type Store struct {
	pool *pgxpool.Pool
	q    *dbq.Queries
}

// NewStore returns a Store backed by pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: dbq.New(pool)}
}

// Item returns one item by id.
// An item in a library the caller can't see is ErrNotFound, so ids don't leak.
func (s *Store) Item(ctx context.Context, id uuid.UUID) (Item, error) {
	var it Item
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		it, err = q.GetItem(ctx, id)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	return it, err
}

// CreateLibrary validates and stores a library, then queues its first scan.
func (s *Store) CreateLibrary(ctx context.Context, name string, kind media.LibraryKind, paths []string) (Library, error) {
	name = strings.TrimSpace(name)
	if name == "" || !kind.Valid() || len(paths) == 0 {
		return Library{}, fmt.Errorf("%w: name, kind (movies|shows) and at least one path are required", ErrInvalid)
	}
	clean := make([]string, 0, len(paths))
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			return Library{}, fmt.Errorf("%w: path %q must be absolute", ErrInvalid, p)
		}
		clean = append(clean, filepath.Clean(p))
	}
	row, err := s.q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: uuid.New(), Name: name, Kind: kind, Paths: clean})
	if err != nil {
		return Library{}, err
	}
	if err := s.RequestScan(ctx, row.ID, 0); err != nil {
		return Library{}, err
	}
	return Library{ID: row.ID, Name: row.Name, Kind: row.Kind, Paths: row.Paths, Scan: &ScanStatus{State: ScanQueued}}, nil
}

// RequestScan queues a scan to start after delay; it coalesces with one
// already queued.
func (s *Store) RequestScan(ctx context.Context, libraryID uuid.UUID, delay time.Duration) error {
	if _, err := s.q.GetLibrary(ctx, libraryID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return s.q.EnqueueScan(ctx, dbq.EnqueueScanParams{LibraryID: libraryID, DelaySeconds: int32(delay.Seconds())})
}

// ErrInvalid marks a request the caller must fix.
var ErrInvalid = errors.New("invalid request")
