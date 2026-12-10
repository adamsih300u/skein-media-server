package scanstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Local is a Store on this process's database.
type Local struct {
	pool    *pgxpool.Pool
	q       *dbq.Queries
	dataDir string
}

var _ Store = (*Local)(nil)

// NewLocal returns a Store on pool. Covers go under dataDir.
func NewLocal(pool *pgxpool.Pool, dataDir string) *Local {
	return &Local{pool: pool, q: dbq.New(pool), dataDir: dataDir}
}

// LibraryOf is the part of a library a scan needs.
func LibraryOf(l dbq.Library) apitypes.ScannerLibrary {
	return apitypes.ScannerLibrary{
		Id: l.ID, Name: l.Name, Kind: apitypes.LibraryKind(l.Kind), Paths: l.Paths,
		ReadNfo: l.Options.ReadNFO, PreferLocalArt: l.Options.PreferLocalArt,
	}
}

func (s *Local) Claim(ctx context.Context) (*apitypes.ScannerClaim, error) {
	job, err := s.q.ClaimScan(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lib, err := s.q.GetLibrary(ctx, job.LibraryID)
	if err != nil {
		_ = s.q.FinishScan(ctx, dbq.FinishScanParams{ID: job.ID, State: "failed", Error: err.Error()})
		return nil, fmt.Errorf("library of scan %d: %w", job.ID, err)
	}
	return &apitypes.ScannerClaim{JobId: job.ID, Library: LibraryOf(lib)}, nil
}

func (s *Local) Heartbeat(ctx context.Context, job int64, p apitypes.ScannerProgress) error {
	return s.q.HeartbeatScan(ctx, dbq.HeartbeatScanParams{ID: job, FilesSeen: p.FilesSeen, FilesProbed: p.FilesProbed})
}

func (s *Local) Finish(ctx context.Context, job int64, f apitypes.ScannerFinish) error {
	return s.q.FinishScan(ctx, dbq.FinishScanParams{
		ID: job, State: string(f.State), Error: f.Error,
		FilesSeen: f.FilesSeen, FilesProbed: f.FilesProbed, ItemsRemoved: f.ItemsRemoved,
	})
}

func (s *Local) Library(ctx context.Context, id uuid.UUID) (apitypes.ScannerLibrary, error) {
	l, err := s.q.GetLibrary(ctx, id)
	if err != nil {
		return apitypes.ScannerLibrary{}, err
	}
	return LibraryOf(l), nil
}
