package scanner

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
)

// Sonarr and Radarr upgrade a title by swapping its file for one with another
// name. Items are keyed by path, so unless the scan recognises the swap it
// deletes the title, with its watch history, and adds a stranger.

// slot names which title a file is, apart from the file's own name. "" means
// the scan can't tell, and the file is treated as its own title.
func slot(e entry) string {
	switch {
	case e.kind == media.Movie && filepath.Dir(e.path) != e.root:
		year := int32(0)
		if e.year != nil {
			year = *e.year
		}
		return fmt.Sprintf("%s|%s|%d", filepath.Dir(e.path), sortName(e.name), year)
	case e.kind == media.Episode && e.episode != nil && e.season != nil:
		return fmt.Sprintf("%s|%d|%d", e.series.key, *e.season, *e.episode)
	}
	return ""
}

// replacements pairs old paths with new ones where exactly one file left a
// title's slot and exactly one arrived.
func replacements(plan *planner, roots []string, known map[string]existing, added []entry, seen map[string]bool, g guard) map[string]string {
	gone := map[string][]string{}
	for key, old := range known {
		if !old.kind.Playable() || seen[key] || g.protects(key) {
			continue
		}
		for _, root := range roots {
			if under(key, root) {
				if s := slot(plan.entry(file{root: filepath.Clean(root), path: key})); s != "" {
					gone[s] = append(gone[s], key)
				}
				break
			}
		}
	}
	arrived := map[string][]string{}
	for _, e := range added {
		if _, ok := known[e.path]; !ok {
			if s := slot(e); s != "" {
				arrived[s] = append(arrived[s], e.path)
			}
		}
	}
	out := map[string]string{}
	for s, old := range gone {
		if len(old) == 1 && len(arrived[s]) == 1 {
			out[old[0]] = arrived[s][0]
		}
	}
	return out
}

// follow moves each replaced title to its new path before the files are
// written, so it keeps its id and everything that hangs off it.
func (s *Scanner) follow(ctx context.Context, lib uuid.UUID, moves map[string]string, known map[string]existing) error {
	list := make([]apitypes.ScannerMove, 0, len(moves))
	for from, to := range moves {
		list = append(list, apitypes.ScannerMove{Id: known[from].id, Key: to})
	}
	if len(list) == 0 {
		return nil
	}
	if err := s.st.Move(ctx, lib, list); err != nil {
		return err
	}
	for from, to := range moves {
		old := known[from]
		delete(known, from)
		known[to] = existing{id: old.id, kind: old.kind}
	}
	return nil
}
