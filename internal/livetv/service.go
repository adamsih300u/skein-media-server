package livetv

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Errors the API turns into answers.
var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid feed")
)

// Service is the feeds, channels and guide.
type Service struct {
	pool  *pgxpool.Pool
	q     *dbq.Queries
	fetch *Fetcher
}

// New returns a Service over pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: dbq.New(pool), fetch: NewFetcher()}
}

// Allowed reports whether the account may watch Live TV.
func (s *Service) Allowed(ctx context.Context, user uuid.UUID) (bool, error) {
	ok, err := s.q.LiveTvEnabled(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return ok != nil && *ok, err
}

// FeedInput is an admin's tuner, playlist or guide.
type FeedInput struct {
	Kind, Name, URL string
	Tuners          int
}

func (in *FeedInput) clean() error {
	in.Name, in.URL = strings.TrimSpace(in.Name), strings.TrimSpace(in.URL)
	if in.Kind != HDHomeRun && in.Kind != M3U && in.Kind != XMLTV {
		return fmt.Errorf("%w: unknown kind", ErrInvalid)
	}
	if in.Name == "" || in.URL == "" {
		return fmt.Errorf("%w: a name and an address are required", ErrInvalid)
	}
	if in.Tuners < 0 || in.Tuners > 1000 {
		return fmt.Errorf("%w: tuners must be 0 to 1000", ErrInvalid)
	}
	web := strings.HasPrefix(in.URL, "http://") || strings.HasPrefix(in.URL, "https://")
	if in.Kind != HDHomeRun && !web && !strings.HasPrefix(in.URL, "/") {
		return fmt.Errorf("%w: use a web address or a file path starting with /", ErrInvalid)
	}
	return nil
}

// Feeds lists every feed with its channel and listing counts.
func (s *Service) Feeds(ctx context.Context) ([]dbq.ListLiveFeedsRow, error) {
	return s.q.ListLiveFeeds(ctx)
}

// CreateFeed stores a feed; the refresh worker reads it shortly.
func (s *Service) CreateFeed(ctx context.Context, in FeedInput) (dbq.LiveFeed, error) {
	if err := in.clean(); err != nil {
		return dbq.LiveFeed{}, err
	}
	return s.q.CreateLiveFeed(ctx, dbq.CreateLiveFeedParams{Kind: in.Kind, Name: in.Name, Url: in.URL, Tuners: int32(in.Tuners)})
}

// UpdateFeed changes a feed's name, address and tuner limit.
func (s *Service) UpdateFeed(ctx context.Context, id uuid.UUID, in FeedInput) error {
	if err := in.clean(); err != nil {
		return err
	}
	return found(s.q.UpdateLiveFeed(ctx, dbq.UpdateLiveFeedParams{ID: id, Name: in.Name, Url: in.URL, Tuners: int32(in.Tuners)}))
}

// DeleteFeed removes a feed with its channels and listings.
func (s *Service) DeleteFeed(ctx context.Context, id uuid.UUID) error {
	if err := found(s.q.DeleteLiveFeed(ctx, id)); err != nil {
		return err
	}
	return s.rematch(ctx)
}

// RefreshAll queues every feed.
func (s *Service) RefreshAll(ctx context.Context) error { return s.q.RefreshLiveFeeds(ctx) }

// Logo fetches a channel's logo: its own, else the guide's.
func (s *Service) Logo(ctx context.Context, id uuid.UUID) (*http.Response, error) {
	c, err := s.q.GetLiveChannel(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}
	if !webURL(c.Logo) {
		return nil, ErrNotFound
	}
	return s.fetch.get(ctx, c.Logo)
}

func webURL(a string) bool {
	return (strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://")) && streamAllowed(a)
}

func found(rows int64, err error) error {
	if err == nil && rows == 0 {
		return ErrNotFound
	}
	return err
}
