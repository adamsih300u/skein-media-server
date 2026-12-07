package scanner

import (
	"fmt"
	"path/filepath"
	"strings"
)

// A scan deletes titles whose files are gone, and a title takes its watch
// history with it. A share that failed to mount looks exactly like an emptied
// folder, so folders that can't be trusted keep what they had.

// guard is the folders whose titles a scan must not delete.
type guard struct {
	keep  []string
	empty error // set when a library folder looks unmounted, for the admin
}

// newGuard keeps everything under unreadable paths, and under any library
// folder that now holds no media at all although the catalog has titles there.
func newGuard(roots []string, files []file, unreadable []string, known map[string]existing) guard {
	g := guard{keep: unreadable}
	holds := map[string]bool{}
	for _, f := range files {
		holds[f.root] = true
	}
	for _, root := range roots {
		if holds[root] {
			continue
		}
		n := 0
		for key, old := range known {
			if old.kind.Playable() && under(key, root) {
				n++
			}
		}
		if n > 0 {
			g.keep = append(g.keep, root)
			g.empty = fmt.Errorf("%s has no media files, so its %d titles were kept. Is the share mounted?", root, n)
		}
	}
	return g
}

func (g guard) protects(path string) bool {
	for _, dir := range g.keep {
		if under(path, dir) {
			return true
		}
	}
	return false
}

func under(path, dir string) bool {
	dir = filepath.Clean(dir)
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/")
}
