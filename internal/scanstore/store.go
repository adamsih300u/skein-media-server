// Package scanstore is the scanner's only path to the catalog (ADR 0056).
// Local runs in a process that has the database. Remote works through the API,
// so a scanner on another machine needs no database access.
package scanstore

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
)

// MaxBatchItems is the most items one batch holds.
const MaxBatchItems = 1000

// Store reads what a scan compares against and saves what it finds. Every
// call names its library, and the server checks it.
type Store interface {
	Queue
	Reader
	Writer
}

// Queue hands out scans.
type Queue interface {
	// Claim returns the next queued scan, or nil when there is none.
	Claim(ctx context.Context) (*apitypes.ScannerClaim, error)
	Heartbeat(ctx context.Context, job int64, p apitypes.ScannerProgress) error
	Finish(ctx context.Context, job int64, f apitypes.ScannerFinish) error
}

// Reader answers what the catalog holds now.
type Reader interface {
	Library(ctx context.Context, id uuid.UUID) (apitypes.ScannerLibrary, error)
	Items(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerItemState, error)
	Extras(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerExtraState, error)
	Owners(ctx context.Context, lib uuid.UUID, kind media.ItemKind) ([]apitypes.ScannerOwner, error)
	NfoStates(ctx context.Context, lib uuid.UUID, keys []string) ([]apitypes.ScannerNfoState, error)
	VideoNames(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerVideoName, error)
	WithoutPoster(ctx context.Context, lib uuid.UUID) ([]apitypes.ScannerPosterCandidate, error)
	WithoutCover(ctx context.Context, lib uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error)
	TrackGroups(ctx context.Context, lib uuid.UUID, tracks []uuid.UUID) ([]uuid.UUID, error)
}

// Writer saves what a scan found.
type Writer interface {
	// WriteBatch saves a batch in one transaction and returns each folder's ID by key.
	WriteBatch(ctx context.Context, lib uuid.UUID, b apitypes.ScannerBatch) (map[string]uuid.UUID, error)
	WriteExtras(ctx context.Context, lib uuid.UUID, w apitypes.ScannerExtraWrite) error
	// Remove deletes items, then folders of the given kinds that are empty. It returns the item count.
	Remove(ctx context.Context, lib uuid.UUID, r apitypes.ScannerRemove) (int64, error)
	Move(ctx context.Context, lib uuid.UUID, moves []apitypes.ScannerMove) error
	WriteImages(ctx context.Context, lib uuid.UUID, in apitypes.ScannerImages) error
	WriteNfo(ctx context.Context, lib uuid.UUID, docs []apitypes.ScannerNfoDocument) error
	SetNames(ctx context.Context, lib uuid.UUID, names []apitypes.ScannerName) error
	Refresh(ctx context.Context, lib uuid.UUID, r apitypes.ScannerRefresh) error
	// PutCover stores an image the scanner took from a file. ext is jpg or png.
	PutCover(ctx context.Context, item uuid.UUID, ext string, image io.Reader) error
}

// Steps of a refresh, in the order a scan runs them.
const (
	StepTags            apitypes.ScannerRefreshStep = "tags"
	StepBookDurations   apitypes.ScannerRefreshStep = "bookDurations"
	StepEmptyBookSeries apitypes.ScannerRefreshStep = "emptyBookSeries"
	StepGroupGenres     apitypes.ScannerRefreshStep = "groupGenres"
	StepQueueArt        apitypes.ScannerRefreshStep = "queueArt"
	StepGroupVersions   apitypes.ScannerRefreshStep = "groupVersions"
)
