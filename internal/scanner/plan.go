package scanner

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/media"
)

// entry is what one media file becomes in the catalog.
type entry struct {
	file
	kind     media.ItemKind
	name     string
	year     *int32
	season   *int32     // episodes: parent_index_number
	airDate  *time.Time // date-coded episodes (ADR 0084)
	episode  *int32     // episodes: index_number
	series   *folder
	seasonOf *folder
}

// folder is a series or season the scanner derives from paths.
type folder struct {
	kind   media.ItemKind
	key    string
	path   *string
	name   string
	year   *int32
	index  *int32
	parent *folder
}

// planner turns files into entries, sharing one folder per series/season.
type planner struct {
	kind    media.LibraryKind
	folders map[string]*folder
}

func newPlanner(kind media.LibraryKind) *planner {
	return &planner{kind: kind, folders: make(map[string]*folder)}
}

func (p *planner) entry(f file) entry {
	switch p.kind {
	case media.Shows:
		return p.episode(f)
	case media.Videos:
		return videoEntry(f)
	}
	return movieEntry(f)
}

// movieEntry names a movie after its folder ("Heat (1995)/heat.mkv") when it
// has one, else after the file itself.
func movieEntry(f file) entry {
	base := strings.TrimSuffix(filepath.Base(f.path), filepath.Ext(f.path))
	if dir := filepath.Dir(f.path); dir != f.root {
		if title, year := titleYear(filepath.Base(dir)); year != nil {
			return entry{file: f, kind: media.Movie, name: title, year: year}
		}
	}
	title, year := titleYear(base)
	return entry{file: f, kind: media.Movie, name: title, year: year}
}

// episode places a file under <root>/<Series>/[Season N/]file.
func (p *planner) episode(f file) entry {
	rel, _ := filepath.Rel(f.root, f.path)
	parts := strings.Split(rel, string(filepath.Separator))
	base := strings.TrimSuffix(parts[len(parts)-1], filepath.Ext(f.path))

	seriesDir := base // a file directly under the root is its own series
	if len(parts) > 1 {
		seriesDir = parts[0]
	}
	series := p.series(filepath.Join(f.root, seriesDir), seriesDir)

	s, e, rest, ok := episodeNumbers(base)
	date, dateRest, dated := time.Time{}, "", false
	if !ok {
		date, dateRest, dated = episodeDate(base)
		s = 1
		if dated {
			s = int32(date.Year())
		}
		if len(parts) > 2 {
			if n, isSeason := seasonFromDir(parts[len(parts)-2]); isSeason {
				s = n
			}
		}
	}
	en := entry{file: f, kind: media.Episode, series: series, seasonOf: p.season(series, s), season: &s}
	en.name = cleanTitle(rest)
	switch {
	case ok:
		en.episode = &e
		if en.name == "" {
			en.name = fmt.Sprintf("Episode %d", e)
		}
	case dated:
		en.airDate = &date
		en.name = cleanTitle(dateRest)
		if en.name == "" {
			en.name = date.Format(time.DateOnly)
		}
	default:
		en.name = cleanTitle(base)
	}
	return en
}

func (p *planner) series(dir, name string) *folder {
	if f, ok := p.folders[dir]; ok {
		return f
	}
	title, year := titleYear(name)
	path := dir
	f := &folder{kind: media.Series, key: dir, path: &path, name: title, year: year}
	p.folders[dir] = f
	return f
}

func (p *planner) season(series *folder, n int32) *folder {
	key := fmt.Sprintf("%s|season:%d", series.key, n)
	if f, ok := p.folders[key]; ok {
		return f
	}
	name := fmt.Sprintf("Season %d", n)
	if n == 0 {
		name = "Specials"
	}
	idx := n
	f := &folder{kind: media.Season, key: key, name: name, index: &idx, parent: series}
	p.folders[key] = f
	return f
}
