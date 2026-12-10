package native

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/trackstream"
	"github.com/adamsih300u/skein/internal/transcode"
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
	r := requestFrom(ctx)
	limit, err := s.Network.Limit(ctx, r)
	if err != nil {
		return nil, err
	}
	heard, err := s.filtering(ctx, f, req.Params.LanguageFilter)
	if err != nil {
		return nil, err
	}
	return streamResponse{r: r, m: s.Transcode, f: f, limit: limit, muted: heard.Mark == langjobs.Filtered}, nil
}

// streamResponse hands the file to the shared direct-play server.
type streamResponse struct {
	r     *http.Request
	m     *transcode.Manager
	f     catalog.File
	limit int64
	muted bool
}

func (v streamResponse) VisitGetItemStreamResponse(w http.ResponseWriter) error {
	trackstream.ServeAsIs(w, v.r, v.m, v.f, v.limit, v.muted)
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
	if strings.HasPrefix(r.URL.Path, Prefix+"/livetv/sessions/") {
		return true
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, Prefix+"/radio/"); ok {
		parts := strings.Split(rest, "/")
		return len(parts) == 2 && parts[1] == "stream"
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, Prefix+"/podcast-episodes/"); ok {
		parts := strings.Split(rest, "/")
		return len(parts) == 2 && parts[1] == "audio"
	}
	rest, ok := strings.CutPrefix(r.URL.Path, Prefix+"/items/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	return (len(parts) == 2 && (parts[1] == "stream" || parts[1] == "audio")) || (len(parts) == 4 && parts[1] == "hls")
}
