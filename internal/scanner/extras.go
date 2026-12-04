package scanner

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// extraSuffixRe matches the Plex/Jellyfin/Emby naming for bonus content that
// sits beside a feature: "Heat (1995)-trailer.mkv", "Heat-behindthescenes.mkv".
// The hyphen is required, so titles like "The.Big.Short" are never mistaken
// for extras.
var extraSuffixRe = regexp.MustCompile(`(?i)-(trailer|scene|clip|interview|behindthescenes|deleted|deletedscene|featurette|short|other|bloopers|gag ?reel|outtakes|extra)$`)

// labeled is an extra's type and the name shown when its file name only
// says what it is ("Heat-bloopers" is called "Bloopers").
type labeled struct {
	kind  media.ExtraKind
	label string
}

var suffixKinds = map[string]labeled{
	"trailer":         {media.ExtraTrailer, "Trailer"},
	"scene":           {media.ExtraScene, "Scene"},
	"clip":            {media.ExtraClip, "Clip"},
	"interview":       {media.ExtraInterview, "Interview"},
	"behindthescenes": {media.ExtraBehindTheScenes, "Behind the scenes"},
	"deleted":         {media.ExtraDeletedScene, "Deleted scene"},
	"deletedscene":    {media.ExtraDeletedScene, "Deleted scene"},
	"featurette":      {media.ExtraFeaturette, "Featurette"},
	"short":           {media.ExtraShort, "Short"},
	"other":           {media.ExtraOther, "Extra"},
	"extra":           {media.ExtraOther, "Extra"},
	"bloopers":        {media.ExtraOther, "Bloopers"},
	"outtakes":        {media.ExtraOther, "Outtakes"},
	"gagreel":         {media.ExtraOther, "Gag reel"},
}

// extraDirs are the folder names Plex, Jellyfin and Emby use for extras.
var extraDirs = map[string]media.ExtraKind{
	"trailers": media.ExtraTrailer, "featurettes": media.ExtraFeaturette,
	"behind the scenes": media.ExtraBehindTheScenes, "deleted scenes": media.ExtraDeletedScene,
	"interviews": media.ExtraInterview, "scenes": media.ExtraScene, "shorts": media.ExtraShort,
	"clips": media.ExtraClip, "extras": media.ExtraOther, "other": media.ExtraOther,
}

// extraRef says what an extra is and which movie it belongs to.
type extraRef struct {
	kind  media.ExtraKind
	label string // set when the file name carries no title of its own
	owner string // folder holding the movie it belongs to
	stem  string // movie file name it is named after; empty for folder extras
}

// extraFile is a bonus video found on disk.
type extraFile struct {
	file
	ref extraRef
}

// isSample reports whether a file name (without extension) is a release
// sample, which is never cataloged.
func isSample(base string) bool {
	return strings.Contains(strings.ToLower(base), "sample")
}

// classifyExtra decides whether the video at path is bonus content: named
// "<movie>-trailer.mkv", or inside a Trailers/Featurettes/... folder under
// the movie's own folder. Folders directly under the library root are
// ordinary (a movie in "Shorts/Some Film (2010)/" is still a movie).
func classifyExtra(root, path string) (extraRef, bool) {
	dir := filepath.Dir(path)
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	folderKind, owner, inFolder := extrasFolder(root, dir)
	if m := extraSuffixRe.FindStringSubmatchIndex(base); m != nil {
		l := suffixKinds[strings.ToLower(strings.ReplaceAll(base[m[2]:m[3]], " ", ""))]
		ref := extraRef{kind: l.kind, label: l.label, owner: dir, stem: strings.TrimSpace(base[:m[0]])}
		if inFolder { // "Trailers/Heat-trailer.mkv" still belongs to the movie above Trailers
			ref.owner = owner
		}
		return ref, true
	}
	if inFolder {
		return extraRef{kind: folderKind, owner: owner}, true
	}
	return extraRef{}, false
}

// extrasFolder finds the nearest Trailers/Featurettes/... folder at or above
// dir, below root, and the folder that holds it. A folder directly under the
// library root is a category, not an extras folder.
func extrasFolder(root, dir string) (kind media.ExtraKind, owner string, ok bool) {
	for d := dir; d != root && d != filepath.Dir(d); d = filepath.Dir(d) {
		k, named := extraDirs[strings.ToLower(filepath.Base(d))]
		if o := filepath.Dir(d); named && o != root {
			return k, o, true
		}
	}
	return "", "", false
}

// name is what clients show for the extra.
func (x extraFile) name() string {
	if x.ref.label != "" {
		return x.ref.label
	}
	return cleanTitle(strings.TrimSuffix(filepath.Base(x.path), filepath.Ext(x.path)))
}

// movieIndex finds the movie an extra belongs to.
type movieIndex struct {
	byStem map[string]string // folder + file name -> movie key
	byDir  map[string]string // folder -> its first movie's key
}

func stemKey(dir, stem string) string { return dir + "\x00" + strings.ToLower(stem) }

func newMovieIndex(movies []entry) movieIndex {
	idx := movieIndex{byStem: make(map[string]string, len(movies)), byDir: make(map[string]string, len(movies))}
	keys := make([]string, len(movies))
	for i, m := range movies {
		keys[i] = m.path
	}
	sort.Strings(keys) // the first movie in a folder is the same on every scan
	for _, p := range keys {
		dir := filepath.Dir(p)
		idx.byStem[stemKey(dir, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))] = p
		if _, ok := idx.byDir[dir]; !ok {
			idx.byDir[dir] = p
		}
	}
	return idx
}

// owner returns the key of the movie x belongs to: the one it is named
// after, else the first movie in its folder.
func (m movieIndex) owner(x extraRef) (string, bool) {
	if x.stem != "" {
		if p, ok := m.byStem[stemKey(x.owner, x.stem)]; ok {
			return p, true
		}
	}
	p, ok := m.byDir[x.owner]
	return p, ok
}
