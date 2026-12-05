package jellyfin

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// withMusic adds the tag fields music clients show: album and artist lines,
// the album's cover for a track, and ReplayGain as Jellyfin's normalization
// gain. It reads tag info in one query, under the caller's row-level
// security, so an item they can't see has none.
func (a *api) withMusic(ctx context.Context, items []catalog.Item, dtos []BaseItemDto) error {
	info, err := a.Catalog.MusicInfo(ctx, items)
	if err != nil || len(info) == 0 {
		return err
	}
	var albums []catalog.Item
	for _, it := range items {
		if it.Kind == media.Track && it.ParentID != nil {
			albums = append(albums, catalog.Item{ID: *it.ParentID})
		}
	}
	var albumTags map[uuid.UUID]map[media.ImageKind]string
	if a.Art != nil && len(albums) > 0 {
		if albumTags, err = a.Art.Tags(ctx, albums); err != nil {
			return err
		}
	}
	for i, it := range items {
		if m, ok := info[it.ID]; ok {
			applyMusic(&dtos[i], it, m, albumTags)
		}
	}
	return nil
}

func applyMusic(d *BaseItemDto, it catalog.Item, m catalog.MusicInfo, albumTags map[uuid.UUID]map[media.ImageKind]string) {
	d.Genres = m.Genres
	for _, g := range m.Genres {
		d.GenreItems = append(d.GenreItems, NameIDPair{Name: g, ID: nameID("genre", g)})
	}
	albumArtist := m.AlbumArtist
	if albumArtist == "" {
		albumArtist = d.SeriesName // the artist item this one hangs under
	}
	var artistPair []NameIDPair
	if it.SeriesID != nil && albumArtist != "" {
		artistPair = []NameIDPair{{Name: albumArtist, ID: formatID(*it.SeriesID)}}
	}
	switch it.Kind {
	case media.Album:
		d.Album, d.AlbumID, d.AlbumArtist, d.AlbumArtists = m.Album, d.ID, albumArtist, artistPair
		d.Artists, d.ArtistItems = nonEmpty(albumArtist), artistPair
	case media.Track:
		d.Album, d.AlbumArtist, d.AlbumArtists = m.Album, albumArtist, artistPair
		if it.ParentID != nil {
			d.AlbumID = formatID(*it.ParentID)
			d.AlbumPrimaryImageTag = albumTags[*it.ParentID][media.ImagePrimary]
		}
		d.Artists = nonEmpty(m.Artist)
		d.ArtistItems = trackArtistItems(m.Artist, albumArtist, artistPair)
		if m.RgTrackGain != nil {
			g := float64(*m.RgTrackGain)
			d.NormalizationGain = &g
		}
	}
}

// trackArtistItems points a track's artist at the album artist's item when
// they are the same person, else at an id derived from the name.
func trackArtistItems(artist, albumArtist string, albumPair []NameIDPair) []NameIDPair {
	switch {
	case artist == "":
		return albumPair
	case artist == albumArtist && len(albumPair) > 0:
		return albumPair
	}
	return []NameIDPair{{Name: artist, ID: nameID("artist", artist)}}
}

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// musicScope applies the artist and album filters music clients send with
// /Items: ArtistIds and AlbumArtistIds select an artist's albums or tracks,
// AlbumIds an album's tracks. Albums hang under their artist, tracks under
// their album and, through the series, under their artist.
func musicScope(q *catalog.Query, ps params) {
	if album := firstID(ps, "AlbumIds"); album != nil {
		q.ParentID = album
		return
	}
	artist := firstID(ps, "AlbumArtistIds")
	if artist == nil {
		artist = firstID(ps, "ArtistIds")
	}
	if artist == nil {
		artist = firstID(ps, "ContributingArtistIds")
	}
	if artist == nil {
		return
	}
	if len(q.Kinds) == 1 && q.Kinds[0] == media.Album {
		q.ParentID = artist
	} else {
		q.SeriesID = artist
	}
}

func firstID(ps params, key string) *uuid.UUID {
	for _, s := range ps.list(key) {
		if id, err := parseID(s); err == nil {
			return &id
		}
	}
	return nil
}
