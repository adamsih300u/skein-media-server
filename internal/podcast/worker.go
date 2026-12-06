package podcast

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Worker pacing and batch sizes.
const (
	pollEvery      = time.Minute
	feedBatch      = 5
	downloadBatch  = 3
	expireEvery    = time.Hour
	expireBatch    = 200
	minutesPerHour = 60
)

// Run keeps feeds fresh until ctx ends: it refreshes feeds that are due,
// downloads the episodes users want kept and removes the ones nobody does.
// Any number of processes can run it; claims go through the database.
func (s *Service) Run(ctx context.Context) {
	slog.Info("podcast worker started")
	var lastExpire time.Time
	for {
		busy := s.refreshDue(ctx) + s.downloadWanted(ctx)
		if time.Since(lastExpire) >= expireEvery {
			s.expire(ctx)
			lastExpire = time.Now()
		}
		if busy > 0 && ctx.Err() == nil {
			continue // more may be waiting
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pollEvery):
		}
	}
}

// refreshDue refreshes a batch of due feeds and returns how many it took.
func (s *Service) refreshDue(ctx context.Context) int {
	feeds, err := s.q.ClaimDueFeeds(ctx, feedBatch)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("podcasts: claim feeds failed", "err", err)
		}
		return 0
	}
	for _, f := range feeds {
		if err := s.Refresh(ctx, f); err != nil && ctx.Err() == nil {
			slog.Info("podcasts: refresh failed", "feed", f.Url, "err", err)
		}
	}
	return len(feeds)
}

// downloadWanted fetches a few wanted episodes and returns how many it tried.
func (s *Service) downloadWanted(ctx context.Context) int {
	rows, err := s.q.EpisodesToDownload(ctx, downloadBatch)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("podcasts: list downloads failed", "err", err)
		}
		return 0
	}
	for _, r := range rows {
		s.download(ctx, download{ID: r.ID, FeedID: r.FeedID, URL: r.EnclosureUrl, Mime: r.Mime})
	}
	return len(rows)
}

// download fetches one episode and records the file, or why it failed so it
// is not tried again until the feed changes the link.
func (s *Service) download(ctx context.Context, d download) {
	rel, err := s.fetchFile(ctx, d)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		slog.Info("podcasts: download failed", "episode", d.ID, "err", err)
		_ = s.q.SetEpisodeDownloadError(ctx, dbq.SetEpisodeDownloadErrorParams{ID: d.ID, Error: err.Error()})
		return
	}
	if err := s.q.SetEpisodeFile(ctx, dbq.SetEpisodeFileParams{ID: d.ID, FilePath: rel}); err != nil {
		slog.Warn("podcasts: record download failed", "episode", d.ID, "err", err)
	}
}

// expire removes downloaded files no follower still wants.
func (s *Service) expire(ctx context.Context) {
	rows, err := s.q.EpisodesToExpire(ctx, expireBatch)
	if err != nil {
		slog.Warn("podcasts: list expired failed", "err", err)
		return
	}
	for _, r := range rows {
		if p := s.safePath(r.FilePath); p != "" {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				slog.Warn("podcasts: remove failed", "episode", r.ID, "err", err)
				continue
			}
		}
		_ = s.q.SetEpisodeFile(ctx, dbq.SetEpisodeFileParams{ID: r.ID, FilePath: ""})
	}
}
