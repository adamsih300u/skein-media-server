package artwork

import (
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
)

// mediaNames are the Radarr/Sonarr/Kodi file names Skein writes next to
// media, so other tools read them too.
var mediaNames = map[media.ImageKind]string{
	media.ImagePrimary: "poster", media.ImageBackdrop: "fanart", media.ImageLogo: "clearlogo",
	media.ImageThumb: "landscape", media.ImageBanner: "banner", media.ImageArt: "clearart", media.ImageDisc: "disc",
}

// CentralPath is where art lives in the central store, whoever wrote it.
func CentralPath(dataDir string, id uuid.UUID, kind media.ImageKind, idx int, ext string) string {
	s := id.String()
	name := string(kind)
	if idx > 0 {
		name = fmt.Sprintf("%s-%d", kind, idx)
	}
	return filepath.Join(dataDir, "metadata", "items", s[:2], s, name+ext)
}

// placement is what refresh knows about an item's place on disk.
type placement struct {
	kind      media.ItemKind
	path      string   // media file, or series folder; "" for virtual seasons
	seriesDir string   // seasons and episodes
	season    int      // seasons
	roots     []string // library roots
}

// mediaPath is where Skein writes art next to the media, or "" when the
// item has no folder of its own to write into.
func mediaPath(p placement, kind media.ImageKind, ext string) string {
	name, ok := mediaNames[kind]
	if !ok {
		return ""
	}
	switch p.kind {
	case media.Movie:
		if p.path == "" {
			return ""
		}
		dir := filepath.Dir(p.path)
		for _, r := range p.roots {
			if filepath.Clean(r) == dir { // loose file at the root: name it after the file
				return strings.TrimSuffix(p.path, filepath.Ext(p.path)) + "-" + name + ext
			}
		}
		return filepath.Join(dir, name+ext)
	case media.Series:
		if p.path == "" {
			return ""
		}
		return filepath.Join(p.path, name+ext)
	case media.Season:
		if p.seriesDir == "" {
			return ""
		}
		prefix := fmt.Sprintf("season%02d", p.season)
		if p.season == 0 {
			prefix = "season-specials"
		}
		return filepath.Join(p.seriesDir, prefix+"-"+name+ext)
	case media.Episode:
		if p.path == "" || kind != media.ImagePrimary {
			return ""
		}
		return strings.TrimSuffix(p.path, filepath.Ext(p.path)) + "-thumb" + ext
	}
	return ""
}

// extOf picks .png or .jpg from a download URL.
func extOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ".jpg"
	}
	switch strings.ToLower(path.Ext(u.Path)) {
	case ".png":
		return ".png"
	}
	return ".jpg"
}
