package scanner

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// musicWriter persists planned tracks with their artists and albums.
type musicWriter struct {
	q     *dbq.Queries
	pool  *pgxpool.Pool
	lib   uuid.UUID
	known map[string]existing
	ids   map[*group]uuid.UUID
}

// write commits one chunk in a single transaction.
func (w *musicWriter) write(ctx context.Context, tracks []musicTrack) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		seen := map[*group]bool{}
		media_ := make([]dbq.UpsertMediaParams, 0, len(tracks))
		infos := make([]dbq.UpsertTrackInfoParams, 0, len(tracks))
		for _, t := range tracks {
			artist, err := w.groupID(ctx, q, t.artist, seen)
			if err != nil {
				return err
			}
			album, err := w.groupID(ctx, q, t.album, seen)
			if err != nil {
				return err
			}
			id := w.trackID(t.path)
			media_ = append(media_, trackParams(w.lib, id, album, artist, t))
			infos = append(infos, trackInfo(w.lib, id, t))
		}
		for g := range seen {
			if err := q.UpsertGroupInfo(ctx, groupInfo(w.lib, w.ids[g], g)); err != nil {
				return err
			}
		}
		if err := execBatch(q.UpsertMedia(ctx, media_).Exec); err != nil {
			return err
		}
		return execBatch(q.UpsertTrackInfo(ctx, infos).Exec)
	})
}

func (w *musicWriter) trackID(path string) uuid.UUID {
	if old, ok := w.known[path]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

// groupID returns the id of an artist or album, creating or refreshing it
// once per chunk.
func (w *musicWriter) groupID(ctx context.Context, q *dbq.Queries, g *group, seen map[*group]bool) (uuid.UUID, error) {
	if seen[g] {
		return w.ids[g], nil
	}
	var parent *uuid.UUID
	if g.parent != nil {
		pid, err := w.groupID(ctx, q, g.parent, seen)
		if err != nil {
			return uuid.Nil, err
		}
		parent = &pid
	}
	id, ok := w.ids[g]
	if !ok {
		id = uuid.Must(uuid.NewV7())
		if old, known := w.known[g.key]; known {
			id = old.id
		}
	}
	id, err := q.UpsertMusicFolder(ctx, dbq.UpsertMusicFolderParams{
		ID: id, LibraryID: w.lib, ParentID: parent, SeriesID: parent, Kind: g.kind, Key: g.key,
		Name: g.name, SortName: sortAs(g.sort, g.name), Year: g.year,
	})
	if err != nil {
		return uuid.Nil, err
	}
	w.ids[g], seen[g] = id, true
	return id, nil
}

func trackParams(lib, id, album, artist uuid.UUID, t musicTrack) dbq.UpsertMediaParams {
	p := dbq.UpsertMediaParams{
		ID: id, LibraryID: lib, ParentID: &album, SeriesID: &artist, Kind: media.Track,
		Key: t.path, Path: &t.path, Name: t.name, SortName: sortAs(t.tags.TitleSort, t.name), Year: t.tags.Year,
		IndexNumber: t.number, ParentIndexNumber: &t.disc,
		SizeBytes: &t.size, Mtime: &t.mtime, DurationMs: t.r.durationMs,
		Container: container(t.path), Streams: t.r.streams,
	}
	if p.Streams == nil {
		p.Streams = media.Streams{}
	}
	return p
}

func trackInfo(lib, id uuid.UUID, t musicTrack) dbq.UpsertTrackInfoParams {
	m := t.tags
	return dbq.UpsertTrackInfoParams{
		ItemID: id, LibraryID: lib, Artist: m.Artist, AlbumArtist: m.AlbumArtist, Album: t.album.name,
		Genres: nonNil(m.Genres), Compilation: m.Compilation, DiscTotal: m.DiscTotal, TrackTotal: m.TrackTotal,
		Mbid: m.MBID, MbidAlbum: m.MBIDAlbum, MbidArtist: m.MBIDArtist,
		RgTrackGain: f32(m.TrackGain.DB), RgTrackPeak: f32(m.TrackGain.Peak),
		RgAlbumGain: f32(m.AlbumGain.DB), RgAlbumPeak: f32(m.AlbumGain.Peak),
	}
}

func groupInfo(lib, id uuid.UUID, g *group) dbq.UpsertGroupInfoParams {
	p := dbq.UpsertGroupInfoParams{
		ItemID: id, LibraryID: lib, Genres: nonNil(g.genres),
		MbidArtist: g.tags.MBIDArtist,
	}
	if g.kind == media.Album {
		p.Artist, p.AlbumArtist, p.Album = g.parent.name, g.parent.name, g.name
		p.Compilation, p.MbidAlbum = g.tags.Compilation, g.tags.MBIDAlbum
		p.RgAlbumGain, p.RgAlbumPeak = f32(g.tags.AlbumGain.DB), f32(g.tags.AlbumGain.Peak)
	} else {
		p.Artist, p.AlbumArtist = g.name, g.name
	}
	return p
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func f32(v *float64) *float32 {
	if v == nil {
		return nil
	}
	f := float32(*v)
	return &f
}
