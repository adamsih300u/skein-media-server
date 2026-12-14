package artwork

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
)

// Request is one image request, already adapted from native or Jellyfin
// query parameters.
type Request struct {
	ItemID    uuid.UUID
	Kind      media.ImageKind
	Index     int
	MaxWidth  int
	MaxHeight int
	Quality   int  // 1-100; 0 = 90
	Tagged    bool // the URL carries the image tag, so it can be cached forever
}

// Cache outcomes, reported in the X-Skein-Image header.
const (
	cacheOriginal = "original"
	cacheHit      = "hit"
	cacheMiss     = "miss"
)

// variant is the file that answers a request.
type variant struct {
	path, etag, contentType, cache string
	mod                            time.Time
}

// Write answers an image request: 404 when there is no image, 304 when the
// client's ETag matches, otherwise the (resized) file.
func (s *Service) Write(w http.ResponseWriter, r *http.Request, req Request) {
	v, err := s.variant(r.Context(), req)
	if errors.Is(err, ErrNoImage) || errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("image", "item", req.ItemID, "kind", req.Kind, "err", err)
		http.Error(w, "image unavailable", http.StatusInternalServerError)
		return
	}
	f, err := os.Open(v.path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	h := w.Header()
	h.Set("ETag", v.etag)
	h.Set("Content-Type", v.contentType)
	h.Set("X-Skein-Image", v.cache)
	if req.Tagged {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, "", v.mod, f)
}

// variant resolves the image and returns the original file or a cached
// resize of it, creating the resize once even under concurrent requests.
func (s *Service) variant(ctx context.Context, req Request) (variant, error) {
	img, err := s.resolve(ctx, req.ItemID, req.Kind, req.Index)
	if err != nil {
		return variant{}, err
	}
	st, err := os.Stat(img.Path)
	if err != nil {
		return variant{}, err
	}
	srcExt := strings.ToLower(filepath.Ext(img.Path))
	orig := variant{
		path: img.Path, mod: st.ModTime(), cache: cacheOriginal, contentType: typeOf(srcExt),
		etag: `"` + cacheKey(img.Path, st.Size(), st.ModTime().UnixNano(), 0, 0, 0, srcExt) + `"`,
	}
	maxW, maxH := snapWidth(clamp(req.MaxWidth)), clamp(req.MaxHeight)
	if maxW == 0 && maxH == 0 {
		return orig, nil
	}
	if img.Width != nil && img.Height != nil && *img.Width <= int32(max(maxW, 0)) && maxH == 0 {
		return orig, nil // already small enough; known without decoding
	}
	q := req.Quality
	if q <= 0 || q > 100 {
		q = 90
	}
	ext := ".jpg"
	if srcExt == ".png" && req.Kind.Transparent() {
		ext = ".png"
	}
	key := cacheKey(img.Path, st.Size(), st.ModTime().UnixNano(), maxW, maxH, q, ext)
	out := variant{path: filepath.Join(s.cacheDir, key[:2], key+ext), etag: `"` + key + `"`, contentType: typeOf(ext), cache: cacheHit}
	if cst, err := os.Stat(out.path); err == nil {
		out.mod = cst.ModTime()
		return out, nil
	}
	// A marker records that this size needs no resize, so the original is
	// not decoded again on every request.
	same := out.path + ".same"
	if _, err := os.Stat(same); err == nil {
		return orig, nil
	}
	resized, err, _ := s.flight.Do(key, func() (any, error) {
		s.slots <- struct{}{}
		defer func() { <-s.slots }()
		return resize(img.Path, out.path, maxW, maxH, q, ext == ".png")
	})
	if err != nil {
		return variant{}, err
	}
	if !resized.(bool) {
		_ = writeAtomic(same, nil)
		return orig, nil
	}
	out.cache, out.mod = cacheMiss, time.Now()
	return out, nil
}

func clamp(n int) int { return min(max(n, 0), maxSide) }

func typeOf(ext string) string {
	switch ext {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	}
	return "image/jpeg"
}
