package scanner

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/convert"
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
	case e.kind == media.Episode && e.airDate != nil:
		return fmt.Sprintf("%s|%s", e.series.key, e.airDate.Format(time.DateOnly))
	}
	return ""
}

// sameName names a file by its folder and its name apart from codec words, so
// a converted file is known whatever its title says.
func sameName(e entry) string {
	return filepath.Join(filepath.Dir(e.path), convert.StemWithoutCodec(filepath.Base(e.path)))
}

// replacements pairs old paths with new ones where exactly one file left a
// title and exactly one arrived: first by file name, then by slot.
func replacements(plan *planner, roots []string, known map[string]existing, added []entry, seen map[string]bool, g guard) map[string]string {
	var gone, arrived []entry
	for key, old := range known {
		if !old.kind.Playable() || seen[key] || g.protects(key) {
			continue
		}
		if e, ok := entryAt(plan, roots, key); ok {
			gone = append(gone, e)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	for _, e := range added {
		if _, ok := known[e.path]; !ok {
			arrived = append(arrived, e)
		}
	}
	out, taken := map[string]string{}, map[string]bool{}
	for _, p := range pairs(gone, arrived, sameName) {
		out[p.from.path], taken[p.to.path] = p.to.path, true
	}
	left := func(list []entry) (rest []entry) {
		for _, e := range list {
			if _, moved := out[e.path]; !moved && !taken[e.path] {
				rest = append(rest, e)
			}
		}
		return rest
	}
	for _, p := range pairs(left(gone), left(arrived), slot) {
		if p.from.airDate != nil && !onlyOfDate(plan, roots, p, known, arrived) {
			continue
		}
		out[p.from.path] = p.to.path
	}
	return out
}

// entryAt plans a file the catalog knows by its path alone.
func entryAt(plan *planner, roots []string, path string) (entry, bool) {
	for _, root := range roots {
		if under(path, root) {
			return plan.entry(file{root: filepath.Clean(root), path: path}), true
		}
	}
	return entry{}, false
}

type pair struct{ from, to entry }

// pairs matches the entries that are alone on both sides under one key.
func pairs(gone, arrived []entry, key func(entry) string) []pair {
	group := func(list []entry) map[string][]entry {
		m := map[string][]entry{}
		for _, e := range list {
			if k := key(e); k != "" {
				m[k] = append(m[k], e)
			}
		}
		return m
	}
	to := group(arrived)
	var out []pair
	for k, from := range group(gone) {
		if len(from) == 1 && len(to[k]) == 1 {
			out = append(out, pair{from: from[0], to: to[k][0]})
		}
	}
	return out
}

// onlyOfDate reports whether the pair's air date belongs to one episode of the
// show. Some shows hold many files under one date, so there the date does not
// say which episode a file is.
func onlyOfDate(plan *planner, roots []string, p pair, known map[string]existing, arrived []entry) bool {
	date := slot(p.from)
	for key, old := range known {
		if key == p.from.path || !old.kind.Playable() || !under(key, p.from.series.key) {
			continue
		}
		if e, ok := entryAt(plan, roots, key); ok && slot(e) == date {
			return false
		}
	}
	for _, e := range arrived {
		if e.path != p.to.path && slot(e) == date {
			return false
		}
	}
	return true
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
