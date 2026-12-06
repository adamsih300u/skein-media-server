package podcast

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/netguard"
)

// Errors a caller maps to a response.
var (
	ErrDisabled = errors.New("podcasts are not enabled for this account")
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid request")
)

// Defaults and bounds for how many episodes a user keeps.
const (
	DefaultKeep = 10
	maxPageSize = 200
)

// Podcast is a followed feed as one user sees it.
type Podcast = dbq.GetMyPodcastRow

// Episode is one episode with the caller's progress.
type Episode = dbq.ListPodcastEpisodesRow

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// enabled is nil when the caller may use podcasts.
func enabled(ctx context.Context, q *dbq.Queries) error {
	if ok, err := q.PodcastsEnabled(ctx); err != nil {
		return err
	} else if !ok {
		return ErrDisabled
	}
	return nil
}

// Enabled reports whether the caller may use podcasts.
func (s *Service) Enabled(ctx context.Context) (bool, error) {
	var ok bool
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		ok, err = q.PodcastsEnabled(ctx)
		return err
	})
	return ok, err
}

// Subscribe follows the feed at url, fetching it first so a link that is not
// a feed is refused at once. keep is how many recent episodes to keep.
func (s *Service) Subscribe(ctx context.Context, url string, keep int) (Podcast, error) {
	url = strings.TrimSpace(url)
	if err := netguard.ValidateURL(url); err != nil {
		return Podcast{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if keep == 0 {
		keep = DefaultKeep
	}
	if err := checkKeep(keep); err != nil {
		return Podcast{}, err
	}
	if ok, err := s.Enabled(ctx); err != nil {
		return Podcast{}, err
	} else if !ok {
		return Podcast{}, ErrDisabled
	}
	feed, err := s.q.UpsertPodcastFeedURL(ctx, url)
	if err != nil {
		return Podcast{}, err
	}
	if feed.FetchedAt == nil {
		if err := s.Refresh(ctx, feed); err != nil {
			_ = s.q.DeleteFeedIfUnfollowed(ctx, feed.ID)
			return Podcast{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	var out Podcast
	err = db.Write(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := q.SubscribePodcast(ctx, dbq.SubscribePodcastParams{FeedID: feed.ID, KeepLatest: int32(keep)}); err != nil {
			return err
		}
		out, err = q.GetMyPodcast(ctx, feed.ID)
		return err
	})
	return out, err
}

func checkKeep(keep int) error {
	if keep < 1 || keep > 500 {
		return fmt.Errorf("%w: keep between 1 and 500 episodes", ErrInvalid)
	}
	return nil
}

// SetKeep changes how many recent episodes the caller keeps of a feed. The
// worker applies it on its next pass; the largest setting among followers wins.
func (s *Service) SetKeep(ctx context.Context, feed uuid.UUID, keep int) (Podcast, error) {
	if err := checkKeep(keep); err != nil {
		return Podcast{}, err
	}
	var out Podcast
	err := db.Write(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		n, err := q.SetPodcastKeep(ctx, dbq.SetPodcastKeepParams{FeedID: feed, KeepLatest: int32(keep)})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		out, err = q.GetMyPodcast(ctx, feed)
		return err
	})
	return out, err
}

// Unsubscribe stops following a feed.
func (s *Service) Unsubscribe(ctx context.Context, feed uuid.UUID) error {
	return db.Write(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		n, err := q.UnsubscribePodcast(ctx, feed)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}

// Podcasts lists the feeds the caller follows.
func (s *Service) Podcasts(ctx context.Context) ([]Podcast, error) {
	var out []Podcast
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		rows, err := q.ListMyPodcasts(ctx)
		for _, r := range rows {
			out = append(out, Podcast(r))
		}
		return err
	})
	return out, err
}

// Podcast returns one followed feed.
func (s *Service) Podcast(ctx context.Context, feed uuid.UUID) (Podcast, error) {
	var out Podcast
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		out, err = q.GetMyPodcast(ctx, feed)
		return err
	})
	return out, notFound(err)
}

// Episodes lists a followed feed's episodes, newest first.
func (s *Service) Episodes(ctx context.Context, feed uuid.UUID, limit, offset int) ([]Episode, error) {
	if limit <= 0 || limit > maxPageSize {
		limit = maxPageSize
	}
	if offset < 0 {
		offset = 0
	}
	var out []Episode
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		if _, err := q.GetMyPodcast(ctx, feed); err != nil {
			return err
		}
		var err error
		out, err = q.ListPodcastEpisodes(ctx, dbq.ListPodcastEpisodesParams{FeedID: feed, PageSize: int32(limit), PageOffset: int32(offset)})
		return err
	})
	return out, notFound(err)
}

// SetProgress saves the caller's place in an episode. Within the last 5% an
// episode counts as played.
func (s *Service) SetProgress(ctx context.Context, episode uuid.UUID, positionMs int64, played bool) error {
	if positionMs < 0 {
		return fmt.Errorf("%w: position must be 0 or more", ErrInvalid)
	}
	err := db.Write(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		ep, err := q.GetPodcastEpisode(ctx, episode)
		if err != nil {
			return err
		}
		if ep.DurationMs > 0 && positionMs >= ep.DurationMs*95/100 {
			played = true
		}
		return q.UpsertPodcastProgress(ctx, dbq.UpsertPodcastProgressParams{EpisodeID: episode, PositionMs: positionMs, Played: played})
	})
	return notFound(err)
}

// Serve sends an episode's audio to a follower, downloading it first if the
// worker has not (an older episode someone chose to play). Range requests
// work, so players can seek.
func (s *Service) Serve(ctx context.Context, w http.ResponseWriter, r *http.Request, episode uuid.UUID) error {
	var ep dbq.GetPodcastEpisodeRow
	err := db.Read(ctx, s.pool, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		if err := enabled(ctx, q); err != nil {
			return err
		}
		ep, err = q.GetPodcastEpisode(ctx, episode)
		return err
	})
	if err != nil {
		return notFound(err)
	}
	if s.safePath(ep.FilePath) == "" {
		d := download{ID: ep.ID, FeedID: ep.FeedID, URL: ep.EnclosureUrl, Mime: ep.Mime}
		rel, err := s.fetchFile(ctx, d)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		_ = s.q.SetEpisodeFile(ctx, dbq.SetEpisodeFileParams{ID: ep.ID, FilePath: rel})
		ep.FilePath = rel
	}
	f, err := os.Open(s.safePath(ep.FilePath))
	if errors.Is(err, os.ErrNotExist) { // removed under us; the next request fetches it again
		_ = s.q.SetEpisodeFile(ctx, dbq.SetEpisodeFileParams{ID: ep.ID, FilePath: ""})
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if ep.Mime != "" {
		w.Header().Set("Content-Type", ep.Mime)
	}
	http.ServeContent(w, r, "", st.ModTime(), f)
	return nil
}
