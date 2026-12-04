package scanner

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	pollInterval      = 2 * time.Second
	heartbeatInterval = 15 * time.Second
)

// Run claims queued scan jobs until ctx ends. Any number of scanner
// processes can run this against the same database.
func (s *Scanner) Run(ctx context.Context) {
	slog.Info("scanner started", "workers", s.opts.Workers)
	for {
		job, err := s.q.ClaimScan(ctx)
		switch {
		case err == nil:
			s.runJob(ctx, job)
			continue // look for more work right away
		case errors.Is(err, pgx.ErrNoRows):
		case ctx.Err() != nil:
			return
		default:
			slog.Warn("scanner: claim failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pollInterval):
		}
	}
}

func (s *Scanner) runJob(ctx context.Context, job dbq.ScanJob) {
	lib, err := s.q.GetLibrary(ctx, job.LibraryID)
	if err != nil {
		s.finish(ctx, job, &Progress{}, err)
		return
	}
	prog := &Progress{}
	hbCtx, stopHB := context.WithCancel(ctx)
	go s.heartbeat(hbCtx, job.ID, prog)
	err = s.Scan(ctx, lib, prog)
	stopHB()
	if ctx.Err() != nil {
		return // shutting down; another scanner reclaims the job after heartbeats stop
	}
	s.finish(ctx, job, prog, err)
}

func (s *Scanner) heartbeat(ctx context.Context, id int64, prog *Progress) {
	t := time.NewTicker(heartbeatInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = s.q.HeartbeatScan(ctx, dbq.HeartbeatScanParams{
				ID: id, FilesSeen: int32(prog.Seen.Load()), FilesProbed: int32(prog.Probed.Load()),
			})
		}
	}
}

func (s *Scanner) finish(ctx context.Context, job dbq.ScanJob, prog *Progress, scanErr error) {
	state, msg := "done", ""
	if scanErr != nil {
		state, msg = "failed", scanErr.Error()
		slog.Error("scan failed", "library", job.LibraryID, "err", scanErr)
	}
	if err := s.q.FinishScan(ctx, dbq.FinishScanParams{
		ID: job.ID, State: state, Error: msg,
		FilesSeen: int32(prog.Seen.Load()), FilesProbed: int32(prog.Probed.Load()), ItemsRemoved: int32(prog.Removed),
	}); err != nil {
		slog.Warn("scanner: finish failed", "job", job.ID, "err", err)
	}
}
