package artwork

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // posters decode through image.Decode
	_ "image/png"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "golang.org/x/image/webp"

	"github.com/adamsih300u/skein/internal/media"
)

// tileWidths are the sizes a tile is drawn at; a request gets the next one up.
var tileWidths = []int{240, 480, 640, 960, 1280}

func tileWidth(want int) int {
	for _, w := range tileWidths {
		if want <= w {
			return w
		}
	}
	return tileWidths[len(tileWidths)-1]
}

// WriteTile answers a library tile request. It reports false when no tile has
// that tag, so the caller can answer 404 or try something else. The tag is the
// only credential: it exists only for posters some signed-in user could see,
// and item images are public by id already.
func (s *Service) WriteTile(w http.ResponseWriter, r *http.Request, tag string, maxWidth int) bool {
	spec, ok := s.loadTile(tag)
	if !ok {
		return false
	}
	width := tileWidth(maxWidth)
	path := s.tileFile(tag, fmt.Sprintf("-%d.jpg", width))
	if _, err := os.Stat(path); err != nil {
		_, err, _ := s.flight.Do("tile|"+path, func() (any, error) { return nil, s.drawTile(r.Context(), spec, width, path) })
		if err != nil {
			slog.Error("library tile", "tag", tag, "err", err)
			http.Error(w, "image unavailable", http.StatusInternalServerError)
			return true
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := w.Header()
	h.Set("Content-Type", "image/jpeg")
	h.Set("ETag", `"`+tag+fmt.Sprintf("-%d", width)+`"`)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, "", time.Time{}, f)
	return true
}

// drawTile holds a slot only while it renders. Loading a poster takes a slot
// of its own, so holding one across the load deadlocks once every slot is
// held by a draw that waits for a second.
func (s *Service) drawTile(ctx context.Context, spec TileSpec, width int, path string) error {
	if spec.Card != nil {
		return s.drawCard(ctx, *spec.Card, width, path)
	}
	imgs := make([]image.Image, 0, len(spec.Posters))
	for _, p := range spec.Posters {
		if img, err := s.loadPoster(ctx, p, width); err == nil {
			imgs = append(imgs, img)
		}
	}
	s.slots <- struct{}{}
	data, err := renderTile(spec, width, imgs)
	<-s.slots
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// loadPoster reads a poster at about the size it is drawn.
func (s *Service) loadPoster(ctx context.Context, p TilePoster, tileWidth int) (image.Image, error) {
	v, err := s.variant(ctx, Request{ItemID: p.ItemID, Kind: media.ImagePrimary, MaxWidth: max(tileWidth/3, 160) * 2})
	if err != nil {
		return nil, err
	}
	f, err := os.Open(v.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}
