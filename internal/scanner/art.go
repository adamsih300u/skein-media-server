package scanner

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
)

// writeArt records sidecar art, and the ids and text of .nfo files, for a scanned library.
// It reuses the walk's listing, so the only extra disk reads are .nfo files
// not read yet.
func (s *Scanner) writeArt(ctx context.Context, lib Library, files []file, sidecars []string) error {
	m := newMatcher(media.LibraryKind(lib.Kind), files)
	var arts []localArt
	var nfos []nfoRef
	for _, p := range sidecars {
		a, n := m.match(p)
		arts, nfos = append(arts, a...), append(nfos, n...)
	}
	known, err := s.known(ctx, lib.Id)
	if err != nil {
		return err
	}
	ids := make(map[string]uuid.UUID, len(known))
	for key, e := range known {
		ids[key] = e.id
	}
	if err := s.writeLocalImages(ctx, lib, arts, ids); err != nil {
		return err
	}
	if !lib.ReadNfo {
		return nil
	}
	return s.writeNFO(ctx, lib.Id, nfos, ids)
}

type imageSlot struct {
	id   uuid.UUID
	kind media.ImageKind
}

func (s *Scanner) writeLocalImages(ctx context.Context, lib Library, arts []localArt, ids map[string]uuid.UUID) error {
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
	in := apitypes.ScannerImages{Images: make([]apitypes.ScannerImage, 0, len(best)), Keep: make([]string, 0, len(best))}
	for slot, path := range best {
		in.Images = append(in.Images, apitypes.ScannerImage{
			ItemId: slot.id, Kind: apitypes.ImageKind(slot.kind), Path: path, PreferLocal: lib.PreferLocalArt,
		})
		in.Keep = append(in.Keep, path)
	}
	return s.st.WriteImages(ctx, lib.Id, in)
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
