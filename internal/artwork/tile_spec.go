package artwork

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TilePoster is one poster on a library tile.
type TilePoster struct {
	ItemID uuid.UUID `json:"itemId"`
	Tag    string    `json:"tag"`
}

// TileSpec is everything a library tile image is drawn from. Its tag names
// the picture: the same spec always draws the same image, so clients cache by
// tag and a changed theme or poster set gets a new tag.
type TileSpec struct {
	Color   string       `json:"color"` // #rrggbb
	Square  bool         `json:"square"`
	Posters []TilePoster `json:"posters"`
	Card    *TileCard    `json:"card,omitempty"` // a Continue watching card, not a library tile
}

var tagPattern = regexp.MustCompile(`^[0-9a-f]{24}$`)

// tileVersion changes when the drawing changes, so cached pictures are redrawn.
const tileVersion = "1"

// Tag names the picture this spec draws.
func (sp TileSpec) Tag() string {
	b, _ := json.Marshal(sp)
	sum := sha256.Sum256(append([]byte(tileVersion+"|"), b...))
	return hex.EncodeToString(sum[:12])
}

func (s *Service) tileDir() string { return filepath.Join(filepath.Dir(s.cacheDir), "libtiles") }

func (s *Service) tileFile(tag, suffix string) string {
	return filepath.Join(s.tileDir(), tag[:2], tag+suffix)
}

const (
	tileKeep       = 7 * 24 * time.Hour
	tilePruneEvery = time.Hour
)

var (
	pruneMu   sync.Mutex
	prunedAt  time.Time
	pruneFunc = pruneTiles
)

// RegisterTile saves the spec under its tag, so the image can be drawn when a
// client asks for it, and returns the tag. The caller draws the posters under
// the signed-in user's access, so a tag only ever names what that user may see.
func (s *Service) RegisterTile(spec TileSpec) (string, error) {
	tag := spec.Tag()
	path := s.tileFile(tag, ".json")
	now := time.Now()
	if _, err := os.Stat(path); err == nil {
		_ = os.Chtimes(path, now, now)
	} else {
		b, _ := json.Marshal(spec)
		if err := writeAtomic(path, b); err != nil {
			return "", err
		}
	}
	if s.tileMissing(tag) {
		go s.prewarmTile(tag, spec)
	}
	pruneMu.Lock()
	due := now.Sub(prunedAt) > tilePruneEvery
	if due {
		prunedAt = now
	}
	pruneMu.Unlock()
	if due {
		go pruneFunc(s.tileDir(), now.Add(-tileKeep))
	}
	return tag, nil
}

// pruneTiles removes tile files nobody has registered or asked for in a week.
func pruneTiles(dir string, before time.Time) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().Before(before) {
			_ = os.Remove(path)
		}
		return nil
	})
}

func (s *Service) loadTile(tag string) (TileSpec, bool) {
	var sp TileSpec
	if !tagPattern.MatchString(tag) {
		return sp, false
	}
	b, err := os.ReadFile(s.tileFile(tag, ".json"))
	if err != nil || json.Unmarshal(b, &sp) != nil {
		return sp, false
	}
	return sp, true
}
