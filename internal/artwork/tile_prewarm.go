package artwork

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// prewarmWidths are the sizes clients ask for first: phones and desktops.
var prewarmWidths = []int{480, 640}

const prewarmTimeout = 2 * time.Minute

type drawFunc func(ctx context.Context, spec TileSpec, width int, path string) error

// tileMissing reports whether any prewarm width has no drawn picture yet.
func (s *Service) tileMissing(tag string) bool {
	for _, w := range prewarmWidths {
		if _, err := os.Stat(s.tileFile(tag, fmt.Sprintf("-%d.jpg", w))); err != nil {
			return true
		}
	}
	return false
}

// prewarmTile draws the common widths in the background, so the first client
// request finds the file.
func (s *Service) prewarmTile(tag string, spec TileSpec) {
	s.prewarmWith(tag, spec, s.drawTile)
}

func (s *Service) prewarmWith(tag string, spec TileSpec, draw drawFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), prewarmTimeout)
	defer cancel()
	for _, w := range prewarmWidths {
		path := s.tileFile(tag, fmt.Sprintf("-%d.jpg", w))
		if _, err := os.Stat(path); err == nil {
			continue
		}
		// Same key as WriteTile, so a request during the draw shares it.
		_, err, _ := s.flight.Do("tile|"+path, func() (any, error) { return nil, draw(ctx, spec, w, path) })
		if err != nil {
			slog.Warn("library tile prewarm", "tag", tag, "width", w, "err", err)
			return
		}
	}
}
