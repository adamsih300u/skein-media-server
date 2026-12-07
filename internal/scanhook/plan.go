// Package scanhook decides which libraries a "files changed" webhook means.
// It reads what Sonarr, Radarr and Lidarr send, or a plain {"path": "..."}.
package scanhook

import (
	"path"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
)

// Event is the part of a notification that matters.
type Event struct {
	Type string // eventType; empty for a plain request
	Path string // the folder that changed, as the sender sees it
	Kind media.LibraryKind
}

// Library is one candidate to scan.
type Library struct {
	ID    uuid.UUID
	Name  string
	Kind  media.LibraryKind
	Paths []string
}

// quiet events change nothing on disk.
var quiet = map[string]bool{
	"test": true, "grab": true, "health": true, "healthrestored": true,
	"applicationupdate": true, "manualinteractionrequired": true,
}

// Plan returns the libraries to scan. A folder inside a library picks that
// library. The sender often mounts media somewhere else than Skein does, so a
// folder that matches nothing picks every library of the sender's kind, and
// with no kind either, every library: an unchanged library is cheap to scan.
func Plan(e Event, libs []Library) []Library {
	if quiet[strings.ToLower(e.Type)] {
		return nil
	}
	var inside, kind []Library
	for _, l := range libs {
		if e.Kind != "" && l.Kind != e.Kind {
			continue
		}
		kind = append(kind, l)
		if e.Path != "" && contains(l.Paths, e.Path) {
			inside = append(inside, l)
		}
	}
	if len(inside) > 0 {
		return inside
	}
	return kind
}

func contains(roots []string, p string) bool {
	p = path.Clean(p)
	for _, r := range roots {
		r = path.Clean(r)
		if p == r || strings.HasPrefix(p, strings.TrimSuffix(r, "/")+"/") {
			return true
		}
	}
	return false
}
