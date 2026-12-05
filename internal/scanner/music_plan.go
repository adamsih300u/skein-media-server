package scanner

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// group is an artist or album the scanner derives from tags.
type group struct {
	kind   media.ItemKind
	key    string
	name   string
	path   *string
	year   *int32
	parent *group
	tags   media.MusicTags // from the first track seen
	genres []string
}

// musicTrack is one audio file placed under an album and an artist.
type musicTrack struct {
	file
	r      probeResult
	tags   media.MusicTags
	name   string
	disc   int32
	number *int32
	album  *group
	artist *group
}

// musicPlanner files tracks under artists and albums. Grouping uses tags,
// not folders, so a multi-disc album split over CD1 and CD2 stays one album
// and a compilation does not scatter over every track artist.
type musicPlanner struct {
	groups map[string]*group
}

func newMusicPlanner() *musicPlanner { return &musicPlanner{groups: map[string]*group{}} }

var (
	leadingNumber = regexp.MustCompile(`^(\d{1,3})\s*[-._)\s]+\s*`)
	discDir       = regexp.MustCompile(`(?i)^(?:cd|disc|disk)\s*0*(\d{1,2})\b`)
)

// plan places one chunk of probed files. The chunk is the unit for the
// compilation check, so callers pass files that sit together on disk.
func (p *musicPlanner) plan(files []file, results []probeResult) []musicTrack {
	tracks := make([]musicTrack, len(files))
	for i, f := range files {
		tracks[i] = musicTrack{file: f, r: results[i], tags: media.ParseMusicTags(results[i].tags)}
	}
	markCompilations(tracks)
	for i := range tracks {
		p.place(&tracks[i])
	}
	return tracks
}

func (p *musicPlanner) place(t *musicTrack) {
	rel, _ := filepath.Rel(t.root, t.path)
	parts := strings.Split(rel, string(filepath.Separator))
	base := strings.TrimSuffix(parts[len(parts)-1], filepath.Ext(t.path))

	artistName := t.tags.DisplayArtist()
	if t.tags.AlbumArtist == "" && t.tags.Artist == "" && !t.tags.Compilation && len(parts) >= 3 {
		artistName = parts[0] // <root>/<Artist>/<Album>/file
	}
	albumName := t.tags.Album
	if albumName == "" {
		albumName = "Unknown Album"
		if len(parts) >= 2 {
			albumName = parts[len(parts)-2]
		}
	}
	t.artist = p.group(media.Artist, "artist:"+norm(artistName), artistName, nil)
	if t.tags.MBIDArtist != "" && t.artist.tags.MBIDArtist == "" {
		t.artist.tags.MBIDArtist = t.tags.MBIDArtist
	}
	albumKey := "album:" + norm(artistName) + "|" + norm(albumName)
	if t.tags.MBIDAlbum != "" {
		albumKey = "album:mb:" + t.tags.MBIDAlbum
	}
	t.album = p.group(media.Album, albumKey, albumName, t.artist)
	t.album.addTrack(t.tags, artistName)

	t.disc = 1
	if t.tags.Disc != nil {
		t.disc = *t.tags.Disc
	} else if len(parts) >= 2 {
		if m := discDir.FindStringSubmatch(parts[len(parts)-2]); m != nil {
			n, _ := strconv.Atoi(m[1])
			t.disc = int32(n)
		}
	}
	t.number = t.tags.Track
	t.name = t.tags.Title
	if m := leadingNumber.FindStringSubmatch(base); m != nil {
		if t.number == nil {
			n, _ := strconv.Atoi(m[1])
			v := int32(n)
			t.number = &v
		}
		if t.name == "" {
			t.name = strings.TrimSpace(base[len(m[0]):])
		}
	}
	if t.name == "" {
		t.name = cleanTitle(base)
	}
}

func (p *musicPlanner) group(kind media.ItemKind, key, name string, parent *group) *group {
	if g, ok := p.groups[key]; ok {
		return g
	}
	g := &group{kind: kind, key: key, name: name, parent: parent}
	p.groups[key] = g
	return g
}

// addTrack folds a track's tags into its album: earliest year, union of genres.
func (g *group) addTrack(t media.MusicTags, artist string) {
	if g.tags.Album == "" {
		g.tags = t
		g.tags.Album = g.name
		g.tags.AlbumArtist = artist
	}
	if t.Year != nil && (g.year == nil || *t.Year < *g.year) {
		y := *t.Year
		g.year = &y
	}
	for _, genre := range t.Genres {
		if !slices.Contains(g.genres, genre) {
			g.genres = append(g.genres, genre)
		}
	}
	if g.tags.AlbumGain.DB == nil {
		g.tags.AlbumGain = t.AlbumGain
	}
	g.tags.Compilation = g.tags.Compilation || t.Compilation
}

// markCompilations settles albums whose tracks carry no album artist. Many
// different artists make it a compilation, filed under Various Artists. If
// one artist covers over half the tracks the album is theirs, so guest
// appearances do not split it into one album per track artist.
func markCompilations(tracks []musicTrack) {
	type bucket struct {
		idx     []int
		artists map[string]int
		names   map[string]string // normalised -> as tagged
	}
	buckets := map[string]*bucket{}
	for i, t := range tracks {
		if t.tags.AlbumArtist != "" || t.tags.Compilation || t.tags.Album == "" || t.tags.Artist == "" {
			continue
		}
		k := filepath.Dir(t.path) + "|" + norm(t.tags.Album)
		b := buckets[k]
		if b == nil {
			b = &bucket{artists: map[string]int{}, names: map[string]string{}}
			buckets[k] = b
		}
		b.idx = append(b.idx, i)
		n := norm(t.tags.Artist)
		b.artists[n]++
		b.names[n] = t.tags.Artist
	}
	for _, b := range buckets {
		top, topName := 0, ""
		for n, c := range b.artists {
			if c > top || (c == top && n < topName) {
				top, topName = c, n
			}
		}
		switch {
		case len(b.artists) >= 3 && top*2 <= len(b.idx):
			for _, i := range b.idx {
				tracks[i].tags.Compilation = true
			}
		case len(b.artists) > 1 && top*2 > len(b.idx):
			for _, i := range b.idx {
				tracks[i].tags.AlbumArtist = b.names[topName]
			}
		}
	}
}

// norm makes names comparable: lowercase, single-spaced.
func norm(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
