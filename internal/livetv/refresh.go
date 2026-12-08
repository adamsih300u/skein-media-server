package livetv

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Run reads feeds as they come due, until ctx ends.
func (s *Service) Run(ctx context.Context) {
	for ctx.Err() == nil {
		feed, err := s.q.ClaimLiveFeed(ctx)
		if err == nil {
			s.Refresh(ctx, feed)
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
			slog.Warn("live tv: claim failed", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
}

// Refresh reads one feed and records how it went. A failed read keeps what
// was there before.
func (s *Service) Refresh(ctx context.Context, feed dbq.LiveFeed) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	tuners, err := s.read(ctx, feed)
	if err == nil {
		err = s.rematch(ctx)
	}
	msg := ""
	if err != nil {
		msg = err.Error()
		slog.Warn("live tv: refresh failed", "feed", feed.Name, "err", err)
	}
	if err := s.q.FinishLiveFeed(ctx, dbq.FinishLiveFeedParams{ID: feed.ID, Error: msg, Tuners: int32(tuners)}); err != nil {
		slog.Warn("live tv: finish failed", "feed", feed.Name, "err", err)
	}
}

// read stores a feed's content and returns its tuner limit.
func (s *Service) read(ctx context.Context, feed dbq.LiveFeed) (int, error) {
	tuners := int(feed.Tuners)
	switch feed.Kind {
	case HDHomeRun:
		channels, n, err := s.fetch.HDHomeRunLineup(ctx, feed.Url)
		if err != nil {
			return tuners, err
		}
		return n, s.saveChannels(ctx, feed, channels)
	case M3U:
		body, err := s.fetch.Open(ctx, feed.Url)
		if err != nil {
			return tuners, err
		}
		defer body.Close()
		channels, err := ParseM3U(body)
		if err != nil {
			return tuners, err
		}
		return tuners, s.saveChannels(ctx, feed, channels)
	default:
		body, err := s.fetch.Open(ctx, feed.Url)
		if err != nil {
			return tuners, err
		}
		defer body.Close()
		channels, programs, err := ParseXMLTV(body, time.Now().Add(-6*time.Hour))
		if err != nil {
			return tuners, err
		}
		return tuners, s.saveGuide(ctx, feed, channels, programs)
	}
}

func (s *Service) saveChannels(ctx context.Context, feed dbq.LiveFeed, channels []Channel) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		keep := make([]string, len(channels))
		for i, c := range channels {
			keep[i] = c.Key
			if err := q.UpsertLiveChannel(ctx, dbq.UpsertLiveChannelParams{
				FeedID: feed.ID, Key: c.Key, Number: c.Number, Name: c.Name, Grouping: c.Group, LogoUrl: c.Logo,
				StreamUrl: c.URL, TvgID: c.TvgID, VideoCodec: c.VideoCodec, Position: int32(i),
			}); err != nil {
				return err
			}
		}
		return q.PruneLiveChannels(ctx, dbq.PruneLiveChannelsParams{FeedID: feed.ID, Keep: keep})
	})
}

func (s *Service) saveGuide(ctx context.Context, feed dbq.LiveFeed, channels []GuideChannel, programs []Program) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.ClearLiveGuide(ctx, feed.ID); err != nil {
			return err
		}
		if err := q.ClearLivePrograms(ctx, feed.ID); err != nil {
			return err
		}
		for _, c := range channels {
			names := c.Names
			if names == nil {
				names = []string{}
			}
			if err := q.AddLiveGuideChannel(ctx, dbq.AddLiveGuideChannelParams{FeedID: feed.ID, Key: c.Key, Names: names, Icon: c.Icon}); err != nil {
				return err
			}
		}
		rows := make([]dbq.AddLiveProgramsParams, len(programs))
		for i, p := range programs {
			cats := p.Categories
			if cats == nil {
				cats = []string{}
			}
			rows[i] = dbq.AddLiveProgramsParams{FeedID: feed.ID, ChannelKey: p.Channel, Starts: p.Start, Stops: p.Stop,
				Title: p.Title, Subtitle: p.Subtitle, Description: p.Description, Episode: p.Episode, Rating: p.Rating, Categories: cats}
		}
		_, err := q.AddLivePrograms(ctx, rows)
		return err
	})
}
