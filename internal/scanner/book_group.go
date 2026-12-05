package scanner

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// bookExts are the containers an audiobook library picks up: everything a
// music library does, plus M4B.
var bookExts = func() map[string]bool {
	m := map[string]bool{".m4b": true}
	for ext := range audioExts {
		m[ext] = true
	}
	return m
}()

// splitDir matches folders that cut one book into pieces: CD1, Disc 2, Part 3.
var splitDir = regexp.MustCompile(`(?i)^(?:cd|disc|disk|part|pt)[\s._-]*\d{1,3}$`)

// bookUnit is the files of one book, in listening order. A unit is a folder
// of audio files (with CD or Part subfolders folded in) or, for files that
// sit loose in the library root, a single file.
type bookUnit struct {
	root  string
	dir   string // the book's folder, or the file itself for a loose file
	files []file
}

// rel is the unit's path under its library root, split into folder names.
func (u bookUnit) rel() []string {
	r, err := filepath.Rel(u.root, u.dir)
	if err != nil || r == "." {
		return nil
	}
	return strings.Split(r, string(filepath.Separator))
}

// groupBooks sorts files into books. Each book's files are in natural order,
// so "2" comes before "10", and books come out in path order.
func groupBooks(files []file) []bookUnit {
	byDir := map[string]*bookUnit{}
	var order []string
	for _, f := range files {
		dir := bookDir(f)
		u := byDir[dir]
		if u == nil {
			u = &bookUnit{root: f.root, dir: dir}
			byDir[dir] = u
			order = append(order, dir)
		}
		u.files = append(u.files, f)
	}
	slices.Sort(order)
	units := make([]bookUnit, 0, len(order))
	for _, dir := range order {
		u := byDir[dir]
		slices.SortFunc(u.files, func(a, b file) int { return media.CompareNatural(a.path, b.path) })
		units = append(units, *u)
	}
	return units
}

// bookDir is the folder a file's book lives in: its own folder, minus any
// CD or Part folders. A file loose in the root is its own book.
func bookDir(f file) string {
	dir := filepath.Dir(f.path)
	for dir != f.root && splitDir.MatchString(filepath.Base(dir)) {
		dir = filepath.Dir(dir)
	}
	if dir == f.root {
		return f.path
	}
	return dir
}

// bookKey and authorKey are the items.key values of a book and an author.
func bookKey(dir string) string { return "book:" + dir }

func authorKey(name string) string { return "author:" + norm(name) }
