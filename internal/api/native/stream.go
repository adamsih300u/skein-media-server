package native

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/playback"
)

// GetItemStream serves the media file itself. The caller's access to it was
// checked by the catalog (under row-level security) before the response is
// built.
func (s *Server) GetItemStream(ctx context.Context, req apitypes.GetItemStreamRequestObject) (apitypes.GetItemStreamResponseObject, error) {
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetItemStream404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	return streamResponse{r: requestFrom(ctx), f: f}, nil
}

// streamResponse hands the file to http.ServeContent, which does byte
// ranges (206, 416), If-Range, conditional GETs and HEAD.
type streamResponse struct {
	r *http.Request
	f catalog.File
}

func (v streamResponse) VisitGetItemStreamResponse(w http.ResponseWriter) error {
	file, err := os.Open(v.f.Path)
	if err == nil {
		defer file.Close()
		var st fs.FileInfo
		if st, err = file.Stat(); err == nil && !st.IsDir() {
			w.Header().Set("Content-Type", playback.MIME(playback.Family(v.f.Container)))
			w.Header().Set("Cache-Control", "private, no-cache")
			http.ServeContent(w, v.r, "", st.ModTime(), file)
			return nil
		}
	}
	// A file the catalog lists but the disk lost (an unmounted share, a
	// deletion the scanner hasn't seen yet) is a missing file, not a crash.
	if errors.Is(err, fs.ErrNotExist) || err == nil {
		http.Error(w, "file is not available", http.StatusNotFound)
		return nil
	}
	slog.Error("open media file", "item", v.f.ID, "err", err)
	http.Error(w, "file is not readable", http.StatusInternalServerError)
	return nil
}

// streamToken reads the session token from the Authorization header, or,
// for a media stream only, from `api_key`: a <video> element can't send
// headers. Query tokens are refused everywhere else.
func streamToken(r *http.Request) (string, bool) {
	if t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return strings.TrimSpace(t), true
	}
	if isStreamRequest(r) {
		if k := r.URL.Query().Get("api_key"); k != "" {
			return k, true
		}
	}
	return "", false
}

// isStreamRequest is true for the reads a media element makes: the file
// itself and the files of an HLS session.
func isStreamRequest(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	rest, ok := strings.CutPrefix(r.URL.Path, Prefix+"/items/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	return (len(parts) == 2 && parts[1] == "stream") || (len(parts) == 4 && parts[1] == "hls")
}
