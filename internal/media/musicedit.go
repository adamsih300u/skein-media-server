package media

import (
	"strconv"
	"strings"
)

// MusicEdit is a change to the tags in music files. Unset fields are left as
// they are. Title, TitleSort, Artist, Track and Disc apply to a single track.
type MusicEdit struct {
	Title       *string   `json:"title,omitempty"`
	Artist      *string   `json:"artist,omitempty"`
	AlbumArtist *string   `json:"album_artist,omitempty"`
	Album       *string   `json:"album,omitempty"`
	TitleSort   *string   `json:"title_sort,omitempty"`
	AlbumSort   *string   `json:"album_sort,omitempty"`
	Track       *int32    `json:"track,omitempty"`
	Disc        *int32    `json:"disc,omitempty"`
	Year        *int32    `json:"year,omitempty"`
	Genres      *[]string `json:"genres,omitempty"`
	Compilation *bool     `json:"compilation,omitempty"`
}

// TrackOnly reports whether e touches fields an album cannot share.
func (e MusicEdit) TrackOnly() bool {
	return e.Title != nil || e.TitleSort != nil || e.Artist != nil || e.Track != nil || e.Disc != nil
}

// Tags is e as TagLib property names. An empty list removes the tag.
func (e MusicEdit) Tags() map[string][]string {
	out := map[string][]string{}
	text := func(key string, v *string) {
		if v != nil {
			out[key] = nonEmpty(*v)
		}
	}
	number := func(key string, v *int32) {
		if v != nil {
			out[key] = []string{strconv.Itoa(int(*v))}
		}
	}
	text("TITLE", e.Title)
	text("ARTIST", e.Artist)
	text("ALBUMARTIST", e.AlbumArtist)
	text("ALBUM", e.Album)
	text("TITLESORT", e.TitleSort)
	text("ALBUMSORT", e.AlbumSort)
	number("TRACKNUMBER", e.Track)
	number("DISCNUMBER", e.Disc)
	number("DATE", e.Year)
	if e.Genres != nil {
		out["GENRE"] = append([]string{}, *e.Genres...)
	}
	if e.Compilation != nil {
		out["COMPILATION"] = []string{}
		if *e.Compilation {
			out["COMPILATION"] = []string{"1"}
		}
	}
	return out
}

func nonEmpty(s string) []string {
	if s == "" {
		return []string{}
	}
	return []string{s}
}

// AlbumKey is the identity the scanner gives an album: its MusicBrainz id,
// or its artist and title.
func AlbumKey(artist, album, mbid string) string {
	if mbid != "" {
		return "album:mb:" + mbid
	}
	return "album:" + NormName(artist) + "|" + NormName(album)
}

// NormName makes names comparable: lowercase, single-spaced.
func NormName(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
