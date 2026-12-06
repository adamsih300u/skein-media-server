package podcast

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/netguard"
)

// Refresh timing, in minutes: how soon a feed is looked at again after a
// good fetch and after a failure.
const (
	refreshEvery = 60
	retryAfter   = 30
	fetchTimeout = 30 * time.Second
)

// Service follows feeds for the server and serves them to users.
type Service struct {
	pool   *pgxpool.Pool
	q      *dbq.Queries
	client *http.Client
	dir    string // downloaded episodes live under dir/podcasts
}

// New returns a Service. allowPrivate says whether a feed may live on the
// home network (the same admin setting as radio stations).
func New(pool *pgxpool.Pool, dataDir string, allowPrivate func() bool) *Service {
	return &Service{pool: pool, q: dbq.New(pool), client: netguard.NewClient(allowPrivate), dir: dataDir}
}

// fetched is the outcome of one conditional fetch.
type fetched struct {
	feed         Feed
	etag, lastMd string
	notModified  bool
}

// fetch downloads and parses a feed, sending the validators of the last
// fetch so an unchanged feed costs almost nothing.
func (s *Service) fetch(ctx context.Context, f dbq.PodcastFeed) (fetched, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.Url, nil)
	if err != nil {
		return fetched{}, err
	}
	req.Header.Set("User-Agent", "Skein")
	req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml;q=0.9, */*;q=0.5")
	if f.Etag != "" {
		req.Header.Set("If-None-Match", f.Etag)
	}
	if f.LastModified != "" {
		req.Header.Set("If-Modified-Since", f.LastModified)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fetched{}, fmt.Errorf("the feed could not be reached: %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotModified:
		return fetched{notModified: true}, nil
	case resp.StatusCode != http.StatusOK:
		return fetched{}, fmt.Errorf("the feed answered %s", resp.Status)
	}
	feed, err := Parse(resp.Body)
	if err != nil {
		return fetched{}, err
	}
	return fetched{feed: feed, etag: resp.Header.Get("ETag"), lastMd: resp.Header.Get("Last-Modified")}, nil
}

// Refresh fetches a feed and stores what it lists. Failures are recorded on
// the feed and retried later; the error is also returned.
func (s *Service) Refresh(ctx context.Context, f dbq.PodcastFeed) error {
	res, err := s.fetch(ctx, f)
	if err != nil {
		_ = s.q.SaveFeedError(ctx, dbq.SaveFeedErrorParams{ID: f.ID, Error: err.Error(), RetryInMinutes: retryAfter})
		return err
	}
	if res.notModified {
		return s.q.SaveFeedNotModified(ctx, dbq.SaveFeedNotModifiedParams{ID: f.ID, NextInMinutes: refreshEvery})
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		now := time.Now().UTC()
		for i, e := range res.feed.Episodes {
			if e.Published.IsZero() { // undated: keep the feed's newest-first order
				e.Published = now.Add(-time.Duration(i) * time.Second)
			}
			if err := q.UpsertPodcastEpisode(ctx, dbq.UpsertPodcastEpisodeParams{
				FeedID: f.ID, Guid: e.GUID, Title: e.Title, Description: e.Description, PublishedAt: e.Published,
				DurationMs: e.DurationMs, EnclosureUrl: e.EnclosureURL, Mime: e.Mime, SizeBytes: e.SizeBytes,
			}); err != nil {
				return err
			}
		}
		return q.SaveFeedFetched(ctx, dbq.SaveFeedFetchedParams{
			ID: f.ID, Title: res.feed.Title, Author: res.feed.Author, Description: res.feed.Description,
			ImageUrl: res.feed.ImageURL, Etag: res.etag, LastModified: res.lastMd, NextInMinutes: refreshEvery,
		})
	})
}
