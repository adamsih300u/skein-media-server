package scanner

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// albumArt and artistArt are the sidecar names each level owns. Names the
// two share ("folder", "cover") go to the album, or to the artist when the
// folder holds several albums.
var albumArt = map[string]media.ImageKind{
	"cover": media.ImagePrimary, "folder": media.ImagePrimary, "front": media.ImagePrimary,
	"albumart": media.ImagePrimary, "poster": media.ImagePrimary, "disc": media.ImageDisc, "cd": media.ImageDisc,
}

var artistArt = map[string]media.ImageKind{
	"artist": media.ImagePrimary, "fanart": media.ImageBackdrop, "backdrop": media.ImageBackdrop,
	"background": media.ImageBackdrop, "logo": media.ImageLogo, "clearlogo": media.ImageLogo,
	"banner": media.ImageBanner, "landscape": media.ImageThumb, "thumb": media.ImageThumb,
}

// dirOwners are the albums and artists whose tracks sit in a folder or below it.
type dirOwners struct {
	albums, artists map[uuid.UUID]bool
}

// ownersByDir maps every folder under a library root to the albums and
// artists of the tracks inside it, so a sidecar belongs to whoever owns the
// folder it sits in, however deep the disc subfolders go.
func ownersByDir(rows []dbq.FileOwnersRow, roots []string) map[string]*dirOwners {
	isRoot := make(map[string]bool, len(roots))
	for _, r := range roots {
		isRoot[filepath.Clean(r)] = true
	}
	out := map[string]*dirOwners{}
	for _, r := range rows {
		if r.ParentID == nil || r.SeriesID == nil {
			continue
		}
		for d := filepath.Dir(r.Key); !isRoot[d] && d != filepath.Dir(d); d = filepath.Dir(d) {
			o := out[d]
			if o == nil {
				o = &dirOwners{albums: map[uuid.UUID]bool{}, artists: map[uuid.UUID]bool{}}
				out[d] = o
			}
			o.albums[*r.ParentID], o.artists[*r.SeriesID] = true, true
		}
	}
	return out
}

func only(set map[uuid.UUID]bool) (uuid.UUID, bool) {
	if len(set) != 1 {
		return uuid.Nil, false
	}
	for id := range set {
		return id, true
	}
	return uuid.Nil, false
}

// matchMusicSidecars assigns folder art and NFO files to albums and artists.
// Keys are item ids as strings, which writeLocalImages and writeNFO resolve.
func matchMusicSidecars(sidecars []string, owners map[string]*dirOwners) ([]localArt, []nfoRef) {
	var arts []localArt
	var nfos []nfoRef
	for _, p := range sidecars {
		o := owners[filepath.Dir(p)]
		if o == nil {
			continue
		}
		ext := strings.ToLower(filepath.Ext(p))
		stem := strings.ToLower(strings.TrimSuffix(filepath.Base(p), ext))
		album, oneAlbum := only(o.albums)
		artist, oneArtist := only(o.artists)
		if ext == ".nfo" {
			switch {
			case stem == "album" && oneAlbum:
				nfos = append(nfos, nfoRef{key: album.String(), path: p})
			case stem == "artist" && oneArtist:
				nfos = append(nfos, nfoRef{key: artist.String(), path: p})
			}
			continue
		}
		if kind, ok := albumArt[stem]; ok && oneAlbum {
			arts = append(arts, localArt{key: album.String(), kind: kind, path: p})
			continue
		}
		if !oneArtist {
			continue
		}
		if kind, ok := artistArt[stem]; ok {
			arts = append(arts, localArt{key: artist.String(), kind: kind, path: p})
		} else if kind, ok := albumArt[stem]; ok && len(o.albums) > 1 && kind == media.ImagePrimary {
			arts = append(arts, localArt{key: artist.String(), kind: kind, path: p})
		}
	}
	return arts, nfos
}

// writeMusicSidecars records folder art and NFO files for a scanned music library.
func (s *Scanner) writeMusicSidecars(ctx context.Context, lib dbq.Library, sidecars []string) error {
	rows, err := s.q.FileOwners(ctx, dbq.FileOwnersParams{LibraryID: lib.ID, Kind: media.Track})
	if err != nil {
		return err
	}
	arts, nfos := matchMusicSidecars(sidecars, ownersByDir(rows, lib.Paths))
	ids := map[string]uuid.UUID{}
	for _, a := range arts {
		ids[a.key] = uuid.MustParse(a.key)
	}
	for _, n := range nfos {
		ids[n.key] = uuid.MustParse(n.key)
	}
	if err := s.writeLocalImages(ctx, lib, arts, ids); err != nil {
		return err
	}
	if !lib.Options.ReadNFO {
		return nil
	}
	return s.writeNFO(ctx, lib.ID, nfos, ids)
}
