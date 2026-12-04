package scanner

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// writeArt records sidecar art, and the ids and text of .nfo files, for a scanned library.
// It reuses the walk's listing, so the only extra disk reads are .nfo files
// not read yet.
func (s *Scanner) writeArt(ctx context.Context, lib dbq.Library, files []file, sidecars []string) error {
	m := newMatcher(lib.Kind, files)
	var arts []localArt
	var nfos []nfoRef
	for _, p := range sidecars {
		a, n := m.match(p)
		arts, nfos = append(arts, a...), append(nfos, n...)
	}
	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	ids := make(map[string]uuid.UUID, len(states))
	for _, st := range states {
		ids[st.Key] = st.ID
	}
	if err := s.writeLocalImages(ctx, lib, arts, ids); err != nil {
		return err
	}
	if !lib.Options.ReadNFO {
		return nil
	}
	return s.writeNFO(ctx, lib.ID, nfos, ids)
}

type imageSlot struct {
	id   uuid.UUID
	kind media.ImageKind
}

func (s *Scanner) writeLocalImages(ctx context.Context, lib dbq.Library, arts []localArt, ids map[string]uuid.UUID) error {
	best := map[imageSlot]string{}
	for _, a := range arts {
		id, ok := ids[a.key]
		if !ok {
			continue
		}
		slot := imageSlot{id, a.kind}
		if cur, taken := best[slot]; !taken || rank(a.path) < rank(cur) {
			best[slot] = a.path
		}
	}
	params := make([]dbq.UpsertLocalImageParams, 0, len(best))
	keep := make([]string, 0, len(best))
	for slot, path := range best {
		params = append(params, dbq.UpsertLocalImageParams{
			ItemID: slot.id, Kind: slot.kind, Idx: 0, Path: path, PreferLocal: lib.Options.PreferLocalArt,
		})
		keep = append(keep, path)
	}
	if err := execBatch(s.q.UpsertLocalImage(ctx, params).Exec); err != nil {
		return err
	}
	_, err := s.q.DeleteStaleLocalImages(ctx, dbq.DeleteStaleLocalImagesParams{LibraryID: lib.ID, Keep: keep})
	return err
}

// rank prefers the canonical Radarr/Sonarr names when one item has several
// files for the same kind (poster.jpg over folder.jpg over cover.jpg).
func rank(path string) int {
	name := strings.ToLower(path[strings.LastIndexAny(path, `/\`)+1:])
	for i, p := range []string{"poster", "fanart", "clearlogo", "landscape", "banner", "clearart", "disc", "season"} {
		if strings.HasPrefix(name, p) {
			return i
		}
	}
	if strings.Contains(name, "-") {
		return 10 // <media>-poster.jpg
	}
	return 20
}

// execBatch runs a sqlc batch and returns its first error.
func execBatch(exec func(func(int, error))) error {
	var first error
	exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	return first
}
