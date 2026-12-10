package artwork

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func newTileService(t *testing.T) *Service {
	t.Helper()
	return &Service{cacheDir: filepath.Join(t.TempDir(), "images")}
}

func TestPrewarmDrawsBothWidthsOnce(t *testing.T) {
	s := newTileService(t)
	spec := TileSpec{Color: "#112233"}
	tag := spec.Tag()
	var widths []int
	draw := func(_ context.Context, _ TileSpec, w int, path string) error {
		widths = append(widths, w)
		return writeAtomic(path, []byte("jpg"))
	}
	if !s.tileMissing(tag) {
		t.Fatal("new tile should be missing")
	}
	s.prewarmWith(tag, spec, draw)
	if len(widths) != 2 || widths[0] != 480 || widths[1] != 640 {
		t.Fatalf("drew widths %v, want [480 640]", widths)
	}
	if s.tileMissing(tag) {
		t.Fatal("tile still missing after prewarm")
	}
	s.prewarmWith(tag, spec, draw)
	if len(widths) != 2 {
		t.Fatalf("drew again: %v", widths)
	}
}

func TestPrewarmSkipsExistingWidth(t *testing.T) {
	s := newTileService(t)
	spec := TileSpec{Color: "#445566"}
	tag := spec.Tag()
	if err := writeAtomic(s.tileFile(tag, "-480.jpg"), []byte("jpg")); err != nil {
		t.Fatal(err)
	}
	var widths []int
	s.prewarmWith(tag, spec, func(_ context.Context, _ TileSpec, w int, path string) error {
		widths = append(widths, w)
		return writeAtomic(path, []byte("jpg"))
	})
	if len(widths) != 1 || widths[0] != 640 {
		t.Fatalf("drew widths %v, want [640]", widths)
	}
}

func TestPrewarmFailureStopsAndLeavesNoFile(t *testing.T) {
	s := newTileService(t)
	spec := TileSpec{Color: "#778899"}
	tag := spec.Tag()
	calls := 0
	s.prewarmWith(tag, spec, func(context.Context, TileSpec, int, string) error {
		calls++
		return errors.New("no poster")
	})
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if _, err := os.Stat(s.tileFile(tag, fmt.Sprintf("-%d.jpg", 480))); err == nil {
		t.Fatal("file written despite failure")
	}
}
