package scanner

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// musicWriter saves tracks with their albums and artists.
type musicWriter struct {
	st    scanstore.Store
	lib   uuid.UUID
	known map[string]existing
	ids   map[*group]uuid.UUID // the catalog's ID for each group, once saved
}

// write saves tracks in one batch with the groups they sit under.
func (w *musicWriter) write(ctx context.Context, tracks []musicTrack) error {
	b := newBatch()
	seen := map[*group]bool{}
	for _, t := range tracks {
		w.addGroup(&b, t.artist, seen)
		w.addGroup(&b, t.album, seen)
		b.Items = append(b.Items, trackItem(w.idOf(t.path), t))
		b.TrackInfos = append(b.TrackInfos, trackInfo(t))
	}
	for g := range seen {
		b.GroupInfos = append(b.GroupInfos, groupInfo(g))
	}
	folders, err := w.st.WriteBatch(ctx, w.lib, b)
	if err != nil {
		return err
	}
	for g := range seen {
		w.ids[g] = folders[g.key]
	}
	return nil
}

func (w *musicWriter) idOf(path string) uuid.UUID {
	if old, ok := w.known[path]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

// addGroup adds an artist or album once per batch, parent first.
func (w *musicWriter) addGroup(b *apitypes.ScannerBatch, g *group, seen map[*group]bool) {
	if seen[g] {
		return
	}
	seen[g] = true
	var parent *string
	if g.parent != nil {
		w.addGroup(b, g.parent, seen)
		pk := g.parent.key
		parent = &pk
	}
	id, ok := w.ids[g]
	if !ok {
		id = w.idOf(g.key)
	}
	b.Folders = append(b.Folders, apitypes.ScannerFolder{
		Id: id, Key: g.key, ParentKey: parent, Kind: apitypes.ItemKind(g.kind), Name: g.name,
		SortName: sortAs(g.sort, g.name), Year: g.year, KeepEarliestYear: true,
	})
}

func trackItem(id uuid.UUID, t musicTrack) apitypes.ScannerMedia {
	album, artist := t.album.key, t.artist.key
	m := apitypes.ScannerMedia{
		Id: id, Kind: apitypes.ItemKind(media.Track), Key: t.path, ParentKey: &album, SeriesKey: &artist, Path: &t.path,
		Name: t.name, SortName: sortAs(t.tags.TitleSort, t.name), Year: t.tags.Year,
		IndexNumber: t.number, ParentIndexNumber: &t.disc,
		SizeBytes: &t.size, Mtime: &t.mtime, DurationMs: t.r.durationMs,
		Container: container(t.path), Streams: t.r.streams,
	}
	if m.Streams == nil {
		m.Streams = media.Streams{}
	}
	return m
}

func trackInfo(t musicTrack) apitypes.ScannerTrackInfo {
	m := t.tags
	return apitypes.ScannerTrackInfo{
		ItemKey: t.path, Artist: m.Artist, AlbumArtist: m.AlbumArtist, Album: t.album.name,
		Genres: nonNil(m.Genres), Compilation: m.Compilation, DiscTotal: m.DiscTotal, TrackTotal: m.TrackTotal,
		Mbid: m.MBID, MbidAlbum: m.MBIDAlbum, MbidArtist: m.MBIDArtist,
		RgTrackGain: f32(m.TrackGain.DB), RgTrackPeak: f32(m.TrackGain.Peak),
		RgAlbumGain: f32(m.AlbumGain.DB), RgAlbumPeak: f32(m.AlbumGain.Peak),
	}
}

func groupInfo(g *group) apitypes.ScannerGroupInfo {
	p := apitypes.ScannerGroupInfo{
		FolderKey: g.key, Genres: nonNil(g.genres), MbidArtist: g.tags.MBIDArtist,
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
