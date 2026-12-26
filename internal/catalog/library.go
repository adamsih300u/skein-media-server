package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// ScanState is the lifecycle of a scan job. Values match scan_jobs.state.
type ScanState string

const (
	ScanQueued  ScanState = "queued"
	ScanRunning ScanState = "running"
	ScanDone    ScanState = "done"
	ScanFailed  ScanState = "failed"
)

// ScanStatus is the latest scan of a library.
type ScanStatus struct {
	State       ScanState
	Error       string
	FilesSeen   int
	FilesProbed int
	FinishedAt  *time.Time
}

// ArtStatus is the latest art job of a library.
type ArtStatus struct {
	State       ScanState
	Error       string
	ItemsDone   int
	ImagesSaved int
	FinishedAt  *time.Time
}

// Library is a library with its top-level item count and latest jobs.
type Library struct {
	ID        uuid.UUID
	Name      string
	Kind      media.LibraryKind
	Paths     []string
	Options   media.LibraryOptions
	ItemCount int64
	Scan      *ScanStatus
	Art       *ArtStatus
	// PosterTags is set on the Collections library only: its tile shows
	// titles with these tags.
	PosterTags []string
}

// Libraries lists the libraries the caller can see.
func (s *Store) Libraries(ctx context.Context) ([]Library, error) {
	var out []Library
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		out, err = libraries(ctx, q)
		return err
	})
	return out, err
}

func libraries(ctx context.Context, q *dbq.Queries) ([]Library, error) {
	rows, err := q.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	scans, err := q.LatestScans(ctx)
	if err != nil {
		return nil, err
	}
	byLib := make(map[uuid.UUID]*ScanStatus, len(scans))
	for _, j := range scans {
		byLib[j.LibraryID] = &ScanStatus{
			State: ScanState(j.State), Error: j.Error, FilesSeen: int(j.FilesSeen),
			FilesProbed: int(j.FilesProbed), FinishedAt: j.FinishedAt,
		}
	}
	arts, err := q.LatestArtJobs(ctx)
	if err != nil {
		return nil, err
	}
	artBy := make(map[uuid.UUID]*ArtStatus, len(arts))
	for _, j := range arts {
		artBy[j.LibraryID] = &ArtStatus{
			State: ScanState(j.State), Error: j.Error, ItemsDone: int(j.ItemsDone),
			ImagesSaved: int(j.ImagesSaved), FinishedAt: j.FinishedAt,
		}
	}
	out := make([]Library, len(rows))
	for i, r := range rows {
		out[i] = Library{ID: r.ID, Name: r.Name, Kind: r.Kind, Paths: r.Paths, Options: r.Options,
			ItemCount: r.ItemCount, Scan: byLib[r.ID], Art: artBy[r.ID]}
	}
	return out, nil
}

// Library returns one library the caller can see.
func (s *Store) Library(ctx context.Context, id uuid.UUID) (Library, error) {
	var r dbq.Library
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		r, err = q.GetLibrary(ctx, id)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Library{}, ErrNotFound
	}
	if err != nil {
		return Library{}, err
	}
	return Library{ID: r.ID, Name: r.Name, Kind: r.Kind, Paths: r.Paths, Options: r.Options}, nil
}
