package scanner

import (
	"context"
	"log/slog"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
)

const (
	pollInterval      = 2 * time.Second
	heartbeatInterval = 15 * time.Second
)

// Run claims queued scans until ctx ends. Any number of scanner processes
// can run this against one server.
func (s *Scanner) Run(ctx context.Context) {
	slog.Info("scanner started", "workers", s.opts.Workers)
	for {
		claim, err := s.st.Claim(ctx)
		switch {
		case err == nil && claim != nil:
			s.runJob(ctx, claim)
			continue // look for more work right away
		case err == nil:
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

func (s *Scanner) runJob(ctx context.Context, c *apitypes.ScannerClaim) {
	prog := &Progress{}
	hbCtx, stopHB := context.WithCancel(ctx)
	go s.heartbeat(hbCtx, c.JobId, prog)
	err := s.Scan(ctx, c.Library, prog)
	stopHB()
	if ctx.Err() != nil {
		return // shutting down; another scanner reclaims the job after heartbeats stop
	}
	s.finish(ctx, c, prog, err)
}

func (s *Scanner) heartbeat(ctx context.Context, id int64, prog *Progress) {
	t := time.NewTicker(heartbeatInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = s.st.Heartbeat(ctx, id, apitypes.ScannerProgress{
				FilesSeen: int32(prog.Seen.Load()), FilesProbed: int32(prog.Probed.Load()),
			})
		}
	}
}

func (s *Scanner) finish(ctx context.Context, c *apitypes.ScannerClaim, prog *Progress, scanErr error) {
	state, msg := "done", ""
	if scanErr != nil {
		state, msg = "failed", scanErr.Error()
		slog.Error("scan failed", "library", c.Library.Name, "err", scanErr)
	}
	err := s.st.Finish(ctx, c.JobId, apitypes.ScannerFinish{
		State: apitypes.ScannerFinishState(state), Error: msg,
		FilesSeen: int32(prog.Seen.Load()), FilesProbed: int32(prog.Probed.Load()), ItemsRemoved: int32(prog.Removed),
	})
	if err != nil {
		slog.Warn("scanner: finish failed", "job", c.JobId, "err", err)
	}
}
