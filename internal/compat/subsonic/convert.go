package subsonic

import (
	"context"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// ignoredArticles is what getArtists tells clients to skip when sorting.
const ignoredArticles = "The El La Los Las Le Les"

// suffixTypes is the Content-Type of the audio files clients are told about.
var suffixTypes = map[string]string{
	"mp3": "audio/mpeg", "flac": "audio/flac", "m4a": "audio/mp4", "m4b": "audio/mp4", "aac": "audio/aac",
	"ogg": "audio/ogg", "oga": "audio/ogg", "opus": "audio/ogg", "wav": "audio/wav", "wv": "audio/x-wavpack",
	"ape": "audio/x-ape", "wma": "audio/x-ms-wma", "aif": "audio/aiff", "aiff": "audio/aiff", "dsf": "audio/x-dsf",
}

// view is what the items of one answer need besides the items themselves:
// tag info and the caller's own data, each read once for the whole list.
type view struct {
	info map[uuid.UUID]catalog.MusicInfo
	ud   map[uuid.UUID]catalog.UserData
	kids map[uuid.UUID]int64
}

// viewOf reads the tag info of items, and their user data and child counts
// when the page did not bring them.
func (c *call) viewOf(ctx context.Context, items []catalog.Item, pg catalog.Page) (view, error) {
	info, err := c.Catalog.MusicInfo(ctx, items)
	if err != nil {
		return view{}, err
	}
	v := view{info: info, ud: pg.UserData, kids: pg.ChildCount}
	if v.ud == nil {
		if v.ud, err = c.Catalog.UserData(ctx, items); err != nil {
			return view{}, err
		}
	}
	return v, nil
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func (v view) starred(it catalog.Item) string {
	if v.ud[it.ID].IsFavorite {
		return stamp(it.DateAdded)
	}
	return ""
}

func (v view) rating(it catalog.Item) int { return v.ud[it.ID].Rating }

func idOf(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func num(n *int32) int {
	if n == nil {
		return 0
	}
	return int(*n)
}

func first(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[0]
}

func gainPtr(f *float32) *float64 {
	if f == nil {
		return nil
	}
	g := float64(*f)
	return &g
}

func (v view) song(it catalog.Item) Child {
	m := v.info[it.ID]
	artist := m.Artist
	if artist == "" {
		artist = m.AlbumArtist
	}
	suffix, size, dur := "", int64(0), 0
	if it.Path != nil {
		suffix = strings.ToLower(strings.TrimPrefix(path.Ext(*it.Path), "."))
	}
	if it.SizeBytes != nil {
		size = *it.SizeBytes
	}
	if it.DurationMs != nil {
		dur = int((*it.DurationMs + 500) / 1000)
	}
	ch := Child{
		ID: it.ID.String(), Parent: idOf(it.ParentID), Title: it.Name, Album: m.Album, Artist: artist,
		Track: num(it.IndexNumber), DiscNumber: num(it.ParentIndexNumber), Year: num(it.Year), Genre: first(m.Genres),
		CoverArt: idOf(it.ParentID), Size: size, ContentType: suffixTypes[suffix], Suffix: suffix, Duration: dur,
		BitRate: audioKbps(it.Streams), Path: virtualPath(m, it, suffix), PlayCount: v.ud[it.ID].PlayCount,
		Created: stamp(it.DateAdded), Starred: v.starred(it), UserRating: v.rating(it), AlbumID: idOf(it.ParentID), ArtistID: idOf(it.SeriesID),
		Type: "music", MediaType: "song", MusicBrainzID: m.Mbid,
	}
	if m.RgTrackGain != nil || m.RgAlbumGain != nil {
		ch.ReplayGain = &ReplayGain{
			TrackGain: gainPtr(m.RgTrackGain), AlbumGain: gainPtr(m.RgAlbumGain),
			TrackPeak: gainPtr(m.RgTrackPeak), AlbumPeak: gainPtr(m.RgAlbumPeak),
		}
	}
	return ch
}

// virtualPath is the path clients show: artist, album and file name from the
// tags. The real path stays on the server.
func virtualPath(m catalog.MusicInfo, it catalog.Item, suffix string) string {
	name := it.Name
	if suffix != "" {
		name += "." + suffix
	}
	parts := []string{}
	for _, p := range []string{first([]string{m.AlbumArtist, m.Artist}), m.Album, name} {
		if p != "" {
			parts = append(parts, strings.ReplaceAll(p, "/", "-"))
		}
	}
	return strings.Join(parts, "/")
}

func audioKbps(ss media.Streams) int {
	if a, ok := ss.PrimaryAudio(); ok {
		return int(a.BitRate / 1000)
	}
	return 0
}

func (v view) album(it catalog.Item) AlbumID3 {
	m := v.info[it.ID]
	return AlbumID3{
		ID: it.ID.String(), Name: it.Name, Artist: m.AlbumArtist, ArtistID: idOf(it.SeriesID), CoverArt: it.ID.String(),
		SongCount: int(v.kids[it.ID]), Year: num(it.Year), Genre: first(m.Genres), Created: stamp(it.DateAdded),
		Starred: v.starred(it), UserRating: v.rating(it), MusicBrainzID: m.MbidAlbum,
	}
}

func (v view) artist(it catalog.Item) ArtistID3 {
	return ArtistID3{
		ID: it.ID.String(), Name: it.Name, CoverArt: it.ID.String(), AlbumCount: int(v.kids[it.ID]),
		Starred: v.starred(it), UserRating: v.rating(it), MusicBrainzID: v.info[it.ID].MbidArtist,
	}
}

func (v view) songs(items []catalog.Item) []Child {
	out := make([]Child, len(items))
	for i, it := range items {
		out[i] = v.song(it)
	}
	return out
}

func (v view) albums(items []catalog.Item) []AlbumID3 {
	out := make([]AlbumID3, len(items))
	for i, it := range items {
		out[i] = v.album(it)
	}
	return out
}

func (v view) artists(items []catalog.Item) []ArtistID3 {
	out := make([]ArtistID3, len(items))
	for i, it := range items {
		out[i] = v.artist(it)
	}
	return out
}

// dirOf shows an album as a folder child, for getMusicDirectory.
func (v view) dirOf(it catalog.Item) Child {
	a := v.album(it)
	return Child{
		ID: a.ID, Parent: idOf(it.SeriesID), IsDir: true, Title: a.Name, Album: a.Name, Artist: a.Artist,
		Year: a.Year, Genre: a.Genre, CoverArt: a.CoverArt, Created: a.Created, Starred: a.Starred, UserRating: a.UserRating,
		ArtistID: a.ArtistID, AlbumID: a.ID,
	}
}

// indexLetter files an artist under its first letter, or # for the rest.
func indexLetter(sortName string) string {
	for _, r := range sortName {
		if unicode.IsLetter(r) {
			return strings.ToUpper(string(r))
		}
		break
	}
	return "#"
}

// indexed groups artists, already in name order, into letter buckets: #
// first, then the letters in order.
func indexed(items []catalog.Item, v view) *Artists {
	buckets := map[string][]ArtistID3{}
	for _, it := range items {
		l := indexLetter(it.SortName)
		buckets[l] = append(buckets[l], v.artist(it))
	}
	names := make([]string, 0, len(buckets))
	for l := range buckets {
		names = append(names, l)
	}
	slices.SortFunc(names, func(a, b string) int {
		if (a == "#") != (b == "#") {
			if a == "#" {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	out := &Artists{IgnoredArticles: ignoredArticles, Index: make([]Index, len(names))}
	for i, l := range names {
		out.Index[i] = Index{Name: l, Artist: buckets[l]}
	}
	return out
}
