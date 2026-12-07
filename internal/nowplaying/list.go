package nowplaying

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// Active is one thing being played, worded for an admin.
type Active struct {
	User, Device, Client string
	Away, Paused         bool
	Title, Subtitle      string
	Art                  *uuid.UUID // an item with a poster or cover
	PositionMs           int64
	DurationMs           int64
	StartedAt            time.Time
	Delivery             *Delivery // nil when the server never saw the file go out
}

// Delivery is how the server is sending it.
type Delivery struct {
	Mode         playback.Mode
	Label        string // "Direct play", "Converting video", ...
	Video, Audio playback.Action
	Reasons      []string
	Encoder      string
}

// List is everything playing now, oldest first. Entries whose media no longer
// exists are left out.
func (s *Store) List(ctx context.Context) ([]Active, error) {
	rows, err := s.q.ListNowPlaying(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Active, 0, len(rows))
	for _, r := range rows {
		a := Active{
			User: r.UserName, Device: r.DeviceName, Client: r.Client, Away: r.Away, Paused: r.Paused,
			PositionMs: r.PositionMs, DurationMs: r.DurationMs, StartedAt: r.StartedAt, Delivery: delivery(r),
		}
		a.Title, a.Subtitle, a.Art = describe(r)
		if a.Title == "" {
			continue
		}
		if a.DurationMs == 0 && r.ItemDurationMs != nil {
			a.DurationMs = *r.ItemDurationMs
		}
		out = append(out, a)
	}
	return out, nil
}

func delivery(r dbq.ListNowPlayingRow) *Delivery {
	switch Kind(r.MediaKind) {
	case Episode, Station: // always relayed as they are
		return &Delivery{Mode: playback.Direct, Label: "Direct play", Video: playback.None, Audio: playback.Copy}
	}
	if r.Mode == nil {
		return nil
	}
	d := &Delivery{
		Mode: playback.Mode(*r.Mode), Video: playback.Action(text(r.Video)), Audio: playback.Action(text(r.Audio)),
		Reasons: r.Reasons, Encoder: text(r.Encoder),
	}
	d.Label = label(d.Mode, d.Video, d.Audio)
	return d
}

func label(mode playback.Mode, video, audio playback.Action) string {
	switch {
	case mode == playback.Direct:
		return "Direct play"
	case video == playback.Encode && audio == playback.Encode:
		return "Converting video and audio"
	case video == playback.Encode:
		return "Converting video"
	case audio == playback.Encode:
		return "Converting audio"
	}
	return "Repackaging"
}

// describe is the headline, the line under it and where to find a picture.
func describe(r dbq.ListNowPlayingRow) (title, subtitle string, art *uuid.UUID) {
	switch {
	case r.StationName != nil:
		return *r.StationName, "Internet radio", nil
	case r.EpisodeTitle != nil:
		return *r.EpisodeTitle, text(r.FeedTitle), nil
	case r.ExtraName != nil:
		return *r.ExtraName, text(r.ExtraParentName), r.ExtraParentID
	case r.ItemName == nil:
		return "", "", nil
	}
	id := r.MediaID
	switch media.ItemKind(r.ItemKind) {
	case media.Episode:
		code := ""
		if r.ParentIndexNumber != nil {
			code = "S" + strconv.Itoa(int(*r.ParentIndexNumber))
		}
		if r.IndexNumber != nil {
			code += "E" + strconv.Itoa(int(*r.IndexNumber))
		}
		return text(r.SeriesName), join(code, *r.ItemName), r.SeriesID
	case media.Track: // parent is the album, its parent the artist
		return *r.ItemName, join(text(r.GrandName), text(r.ParentName)), r.ParentID
	case media.Part: // parent is the book, its parent the author
		return text(r.ParentName), text(r.GrandName), r.ParentID
	}
	if r.Year != nil {
		subtitle = fmt.Sprint(*r.Year)
	}
	return *r.ItemName, subtitle, &id
}

func join(parts ...string) string {
	kept := parts[:0]
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " · ")
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
