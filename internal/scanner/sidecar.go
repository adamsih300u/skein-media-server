package scanner

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// localArt is a sidecar image matched to the item with the given key.
type localArt struct {
	key  string
	kind media.ImageKind
	path string
}

// nfoRef is an .nfo file that describes the item with the given key.
type nfoRef struct {
	key  string
	path string
}

// folderKinds maps Radarr/Sonarr/Kodi sidecar names to image kinds.
var folderKinds = map[string]media.ImageKind{
	"poster": media.ImagePrimary, "folder": media.ImagePrimary, "cover": media.ImagePrimary,
	"fanart": media.ImageBackdrop, "backdrop": media.ImageBackdrop, "background": media.ImageBackdrop,
	"clearlogo": media.ImageLogo, "logo": media.ImageLogo,
	"landscape": media.ImageThumb, "thumb": media.ImageThumb,
	"banner":   media.ImageBanner,
	"clearart": media.ImageArt, "art": media.ImageArt,
	"disc": media.ImageDisc, "discart": media.ImageDisc,
}

// seasonArt matches series-folder season art: season01-poster.jpg,
// season-specials-poster.jpg.
var seasonArt = regexp.MustCompile(`^season(\d{1,4}|-specials)-(poster|fanart|banner|landscape|thumb)$`)

// matcher maps sidecar paths onto the items a scan planned.
type matcher struct {
	kind     media.LibraryKind
	roots    map[string]bool
	byDir    map[string][]string // dir -> media file paths in it
	byStem   map[string]string   // dir/stem (no extension) -> media file path
	seriesOf map[string]string   // series dir -> series key
}

func newMatcher(kind media.LibraryKind, files []file) *matcher {
	m := &matcher{kind: kind, roots: map[string]bool{}, byDir: map[string][]string{}, byStem: map[string]string{}, seriesOf: map[string]string{}}
	for _, f := range files {
		m.roots[f.root] = true
		dir := filepath.Dir(f.path)
		m.byDir[dir] = append(m.byDir[dir], f.path)
		m.byStem[strings.ToLower(strings.TrimSuffix(f.path, filepath.Ext(f.path)))] = f.path
		if kind == media.Shows {
			if rel, err := filepath.Rel(f.root, f.path); err == nil {
				if top, _, ok := strings.Cut(rel, string(filepath.Separator)); ok {
					d := filepath.Join(f.root, top)
					m.seriesOf[d] = d
				}
			}
		}
	}
	return m
}

// match returns the art or NFO a sidecar provides, if it belongs to an item.
func (m *matcher) match(path string) ([]localArt, []nfoRef) {
	dir := filepath.Dir(path)
	ext := strings.ToLower(filepath.Ext(path))
	stem := strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if ext == ".nfo" {
		return nil, m.nfo(dir, stem, path)
	}
	// <media>-poster.jpg, <episode>-thumb.jpg, or <media>.jpg.
	if base, suffix, ok := cutLast(stem, "-"); ok {
		if key, hit := m.byStem[filepath.Join(strings.ToLower(dir), base)]; hit {
			if kind, known := folderKinds[suffix]; known {
				return []localArt{{key: key, kind: episodeKind(m.kind, kind), path: path}}, nil
			}
		}
	}
	if key, hit := m.byStem[filepath.Join(strings.ToLower(dir), stem)]; hit {
		return []localArt{{key: key, kind: media.ImagePrimary, path: path}}, nil
	}
	if m.kind == media.Shows {
		return m.showArt(dir, stem, path), nil
	}
	return m.movieArt(dir, stem, path), nil
}

// episodeKind: Sonarr's <episode>-thumb.jpg is the episode's still, which
// Jellyfin calls Primary.
func episodeKind(lib media.LibraryKind, k media.ImageKind) media.ImageKind {
	if lib == media.Shows && k == media.ImageThumb {
		return media.ImagePrimary
	}
	return k
}

func (m *matcher) movieArt(dir, stem, path string) []localArt {
	kind, ok := folderKinds[stem]
	// A videos folder holds unrelated files, so folder art is none of theirs.
	if !ok || m.roots[dir] || m.kind == media.Videos {
		return nil // loose art at the library root belongs to no one movie
	}
	var out []localArt
	for _, f := range m.byDir[dir] {
		out = append(out, localArt{key: f, kind: kind, path: path})
	}
	return out
}

func (m *matcher) showArt(dir, stem, path string) []localArt {
	if series, ok := m.seriesOf[dir]; ok {
		if kind, ok := folderKinds[stem]; ok {
			return []localArt{{key: series, kind: kind, path: path}}
		}
		if g := seasonArt.FindStringSubmatch(stem); g != nil {
			n := 0
			if g[1] != "-specials" {
				fmt.Sscanf(g[1], "%d", &n)
			}
			return []localArt{{key: seasonKey(series, n), kind: folderKinds[g[2]], path: path}}
		}
		return nil
	}
	// poster.jpg inside a "Season 01" folder is that season's poster.
	if series, ok := m.seriesOf[filepath.Dir(dir)]; ok {
		if n, isSeason := seasonFromDir(filepath.Base(dir)); isSeason {
			if kind, ok := folderKinds[stem]; ok {
				return []localArt{{key: seasonKey(series, int(n)), kind: kind, path: path}}
			}
		}
	}
	return nil
}

// nfo matches tvshow.nfo to its series, <media>.nfo to the movie or episode
// beside it, and movie.nfo to the movies in its folder.
func (m *matcher) nfo(dir, stem, path string) []nfoRef {
	if key, hit := m.byStem[filepath.Join(strings.ToLower(dir), stem)]; hit {
		return []nfoRef{{key: key, path: path}}
	}
	if m.kind == media.Shows {
		if series, ok := m.seriesOf[dir]; ok && stem == "tvshow" {
			return []nfoRef{{key: series, path: path}}
		}
		return nil
	}
	if stem != "movie" || m.roots[dir] || m.kind == media.Videos {
		return nil
	}
	var out []nfoRef
	for _, f := range m.byDir[dir] {
		out = append(out, nfoRef{key: f, path: path})
	}
	return out
}

// seasonKey must match planner.season's key format.
func seasonKey(seriesKey string, n int) string { return fmt.Sprintf("%s|season:%d", seriesKey, n) }

func cutLast(s, sep string) (string, string, bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}
