package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/nowplaying"
	"github.com/adamsih300u/skein/internal/subtitles"
)

// newSubtitlesAhead reads the catalog's unindexed subtitles before anyone
// presses play.
func newSubtitlesAhead(pool *pgxpool.Pool, subs *subtitles.Service, playing *nowplaying.Store) *subtitles.Ahead {
	return &subtitles.Ahead{
		Subtitles: subs,
		Watching:  playing.Watching,
		List: func(ctx context.Context) ([]subtitles.Title, error) {
			rows, err := dbq.New(pool).ListSubtitledVideos(ctx)
			if err != nil {
				return nil, err
			}
			out := make([]subtitles.Title, len(rows))
			for i, r := range rows {
				out[i] = subtitles.Title{Path: r.Path, Streams: r.Streams}
			}
			return out, nil
		},
	}
}
