package media

import (
	"strconv"
	"strings"
)

// Gain is a ReplayGain pair: a gain in dB and a linear peak. Nil means the
// file did not say.
type Gain struct {
	DB   *float64
	Peak *float64
}

// MusicTags is what a file's embedded tags say, normalised across ID3,
// Vorbis comments, MP4 atoms and APE tags. The scanner fills it from ffprobe
// and every other layer reads the stored columns, so no one re-parses tags.
type MusicTags struct {
	Title       string
	Artist      string
	AlbumArtist string
	Album       string
	TitleSort   string // how the title sorts, when the file says
	AlbumSort   string
	Genres      []string
	Year        *int32
	Track       *int32
	TrackTotal  *int32
	Disc        *int32
	DiscTotal   *int32
	Compilation bool
	MBID        string // recording
	MBIDAlbum   string // release
	MBIDArtist  string // album artist, else artist
	TrackGain   Gain
	AlbumGain   Gain
}

// ParseMusicTags reads ffprobe's tag map. Keys are matched case-insensitively
// because FLAC uses TRACKNUMBER, ID3 via ffmpeg uses track, and MP4 uses
// either, depending on the muxer.
func ParseMusicTags(raw map[string]string) MusicTags {
	t := make(map[string]string, len(raw))
	for k, v := range raw {
		t[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	get := func(keys ...string) string {
		for _, k := range keys {
			if v := t[k]; v != "" {
				return v
			}
		}
		return ""
	}
	m := MusicTags{
		Title:       get("title"),
		Artist:      get("artist"),
		AlbumArtist: get("album_artist", "albumartist", "album artist"),
		Album:       get("album"),
		TitleSort:   get("titlesort", "title-sort", "sort_name"),
		AlbumSort:   get("albumsort", "album-sort", "sort_album"),
		Genres:      splitList(get("genre")),
		Year:        parseYear(get("date", "year", "originaldate", "originalyear")),
		Compilation: truthy(get("compilation", "itunescompilation", "cpil")),
		MBID:        get("musicbrainz_trackid", "musicbrainz track id"),
		MBIDAlbum:   get("musicbrainz_albumid", "musicbrainz album id"),
		MBIDArtist:  firstOf(get("musicbrainz_albumartistid", "musicbrainz album artist id"), get("musicbrainz_artistid", "musicbrainz artist id")),
	}
	m.Track, m.TrackTotal = ofTotal(get("track", "tracknumber"), get("tracktotal", "totaltracks"))
	m.Disc, m.DiscTotal = ofTotal(get("disc", "discnumber"), get("disctotal", "totaldiscs"))
	m.TrackGain = Gain{DB: parseDB(get("replaygain_track_gain")), Peak: parseFloat(get("replaygain_track_peak"))}
	m.AlbumGain = Gain{DB: parseDB(get("replaygain_album_gain")), Peak: parseFloat(get("replaygain_album_peak"))}
	// Opus stores gain as Q7.8 fixed point relative to -23 LUFS. ReplayGain
	// uses -18 LUFS, so the equivalent is that value plus 5 dB.
	if m.TrackGain.DB == nil {
		m.TrackGain.DB = parseR128(get("r128_track_gain"))
	}
	if m.AlbumGain.DB == nil {
		m.AlbumGain.DB = parseR128(get("r128_album_gain"))
	}
	return m
}

// DisplayArtist is the artist an album or track is filed under.
func (m MusicTags) DisplayArtist() string {
	if m.Compilation && m.AlbumArtist == "" {
		return "Various Artists"
	}
	return firstOf(m.AlbumArtist, m.Artist, "Unknown Artist")
}

func firstOf(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// splitList splits multi-value tags. Vorbis repeats the key (ffprobe joins
// with ";") and ID3v2.4 uses a NUL.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == 0 }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseYear(s string) *int32 {
	if len(s) < 4 {
		return nil
	}
	y, err := strconv.Atoi(s[:4])
	if err != nil || y < 1000 || y > 2999 {
		return nil
	}
	v := int32(y)
	return &v
}

func truthy(s string) bool {
	return s == "1" || strings.EqualFold(s, "true") || strings.EqualFold(s, "yes")
}

// ofTotal reads "3/12" or "3" plus an optional separate total tag.
func ofTotal(n, total string) (*int32, *int32) {
	num, tot, _ := strings.Cut(n, "/")
	if tot == "" {
		tot = total
	}
	return posInt(num), posInt(tot)
}

func posInt(s string) *int32 {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v <= 0 || v > 1<<20 {
		return nil
	}
	r := int32(v)
	return &r
}

func parseFloat(s string) *float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return nil
	}
	return &v
}

// parseDB reads "-6.50 dB" (the unit is optional, case-insensitive).
func parseDB(s string) *float64 {
	s = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), "db"))
	return parseFloat(s)
}

func parseR128(s string) *float64 {
	v := parseFloat(s)
	if v == nil {
		return nil
	}
	g := *v/256 + 5
	return &g
}
