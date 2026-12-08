package livetv

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// GuideRef names a guide channel across feeds: "<feed id>/<channel id>".
func GuideRef(feed *uuid.UUID, key string) string {
	if feed == nil || key == "" {
		return ""
	}
	return feed.String() + "/" + key
}

func parseRef(ref string) (*uuid.UUID, string, error) {
	if ref == "" {
		return nil, "", nil
	}
	head, key, ok := strings.Cut(ref, "/")
	id, err := uuid.Parse(head)
	if !ok || err != nil || key == "" {
		return nil, "", ErrNotFound
	}
	return &id, key, nil
}

// rematch pairs every channel the admin has not pinned with its listings.
func (s *Service) rematch(ctx context.Context) error {
	guide, err := s.q.ListLiveGuideChannels(ctx)
	if err != nil {
		return err
	}
	listings := make([]Listing, len(guide))
	for i, g := range guide {
		listings[i] = Listing{Feed: g.FeedID.String(), GuideChannel: GuideChannel{Key: g.Key, Names: g.Names, Icon: g.Icon}}
	}
	m := NewMatcher(listings)
	channels, err := s.q.ListLiveChannels(ctx)
	if err != nil {
		return err
	}
	for _, c := range channels {
		if c.GuideFixed {
			continue
		}
		var feed *uuid.UUID
		key := ""
		if l, ok := m.Match(Channel{TvgID: c.TvgID, Name: c.Name, Number: c.Number}); ok {
			id := uuid.MustParse(l.Feed)
			feed, key = &id, l.Key
		}
		if GuideRef(feed, key) == GuideRef(c.GuideFeed, c.GuideKey) {
			continue
		}
		if _, err := s.q.SetLiveChannelGuide(ctx, dbq.SetLiveChannelGuideParams{ID: c.ID, GuideFeed: feed, GuideKey: key}); err != nil {
			return err
		}
	}
	return nil
}

// ChannelPatch changes only what is set.
type ChannelPatch struct {
	Hidden    *bool
	Guide     *string // a GuideRef; empty for no listings
	GuideAuto bool
}

// UpdateChannel applies an admin's choices.
func (s *Service) UpdateChannel(ctx context.Context, id uuid.UUID, p ChannelPatch) error {
	if _, err := s.Channel(ctx, id); err != nil {
		return err
	}
	if p.Hidden != nil {
		if err := found(s.q.SetLiveChannelHidden(ctx, dbq.SetLiveChannelHiddenParams{ID: id, Hidden: *p.Hidden})); err != nil {
			return err
		}
	}
	switch {
	case p.GuideAuto:
		if _, err := s.q.SetLiveChannelGuide(ctx, dbq.SetLiveChannelGuideParams{ID: id}); err != nil {
			return err
		}
		return s.rematch(ctx)
	case p.Guide != nil:
		feed, key, err := parseRef(*p.Guide)
		if err != nil {
			return err
		}
		_, err = s.q.SetLiveChannelGuide(ctx, dbq.SetLiveChannelGuideParams{ID: id, GuideFeed: feed, GuideKey: key, GuideFixed: true})
		return err
	}
	return nil
}

// Lineup is every channel and every guide channel, for the admin screen.
func (s *Service) Lineup(ctx context.Context) ([]dbq.ListLiveChannelsRow, []dbq.LiveGuideChannel, error) {
	channels, err := s.q.ListLiveChannels(ctx)
	if err != nil {
		return nil, nil, err
	}
	guide, err := s.q.ListLiveGuideChannels(ctx)
	return channels, guide, err
}

// Channel is one channel with its feed's tuner limit.
func (s *Service) Channel(ctx context.Context, id uuid.UUID) (dbq.GetLiveChannelRow, error) {
	c, err := s.q.GetLiveChannel(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

// Guide is the shown channels and what airs on them between since and until.
func (s *Service) Guide(ctx context.Context, since, until time.Time) ([]dbq.ListLiveChannelsRow, map[uuid.UUID][]dbq.LiveProgramsBetweenRow, error) {
	all, err := s.q.ListLiveChannels(ctx)
	if err != nil {
		return nil, nil, err
	}
	shown := all[:0]
	for _, c := range all {
		if !c.Hidden {
			shown = append(shown, c)
		}
	}
	rows, err := s.q.LiveProgramsBetween(ctx, dbq.LiveProgramsBetweenParams{Since: since, Until: until})
	if err != nil {
		return nil, nil, err
	}
	on := map[uuid.UUID][]dbq.LiveProgramsBetweenRow{}
	for _, r := range rows {
		on[r.ChannelID] = append(on[r.ChannelID], r)
	}
	return shown, on, nil
}

// ProgramEnd is when the programme airing now finishes, or half an hour from
// now without a guide.
func (s *Service) ProgramEnd(ctx context.Context, id uuid.UUID) time.Time {
	if end, err := s.q.LiveProgramEnd(ctx, id); err == nil {
		return end
	}
	return time.Now().Add(30 * time.Minute)
}
