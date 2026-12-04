package native

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
)

func serve(t *testing.T, path, method, rng string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "/stream", nil)
	if rng != "" {
		r.Header.Set("Range", rng)
	}
	w := httptest.NewRecorder()
	v := streamResponse{r: r, f: catalog.File{ID: uuid.New(), Path: path, Container: "mp4"}}
	if err := v.VisitGetItemStreamResponse(w); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestStreamRanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.mp4")
	data := bytes.Repeat([]byte("0123456789"), 100)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	w := serve(t, path, http.MethodGet, "bytes=10-19")
	if w.Code != http.StatusPartialContent || w.Header().Get("Content-Range") != "bytes 10-19/1000" ||
		w.Body.String() != "0123456789" || w.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("range: %d %v %q", w.Code, w.Header(), w.Body.String())
	}
	if w = serve(t, path, http.MethodGet, ""); w.Code != http.StatusOK || w.Body.Len() != 1000 || w.Header().Get("Accept-Ranges") != "bytes" {
		t.Errorf("whole file: %d, %d bytes, %v", w.Code, w.Body.Len(), w.Header())
	}
	if w = serve(t, path, http.MethodHead, ""); w.Code != http.StatusOK || w.Body.Len() != 0 || w.Header().Get("Content-Length") != "1000" {
		t.Errorf("head: %d, %d bytes, %v", w.Code, w.Body.Len(), w.Header())
	}
	if w = serve(t, path, http.MethodGet, "bytes=5000-"); w.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("range past the end: %d, want 416", w.Code)
	}
	if w = serve(t, filepath.Join(t.TempDir(), "gone.mp4"), http.MethodGet, ""); w.Code != http.StatusNotFound {
		t.Errorf("missing file: %d, want 404", w.Code)
	}
}

// A query token is for media streams only; everywhere else it is ignored.
func TestStreamTokenScope(t *testing.T) {
	const id = "0b6a7f1e-0000-4000-8000-000000000000"
	tests := []struct {
		name, method, target, header, want string
	}{
		{"header on any route", "GET", "/api/v1/libraries", "Bearer abc", "abc"},
		{"query on a stream", "GET", "/api/v1/items/" + id + "/stream?api_key=abc", "", "abc"},
		{"query on a stream HEAD", "HEAD", "/api/v1/items/" + id + "/stream?api_key=abc", "", "abc"},
		{"query on an hls file", "GET", "/api/v1/items/" + id + "/hls/abc/index.m3u8?api_key=k", "", "k"},
		{"query refused on a deeper path", "GET", "/api/v1/items/" + id + "/hls/abc/x/y?api_key=k", "", ""},
		{"header wins over query", "GET", "/api/v1/items/" + id + "/stream?api_key=q", "Bearer h", "h"},
		{"query refused on other reads", "GET", "/api/v1/items/" + id + "?api_key=abc", "", ""},
		{"query refused on lists", "GET", "/api/v1/libraries?api_key=abc", "", ""},
		{"query refused on writes", "POST", "/api/v1/items/" + id + "/stream?api_key=abc", "", ""},
		{"query refused on the plan", "POST", "/api/v1/items/" + id + "/playback?api_key=abc", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.target, nil)
			if tc.header != "" {
				r.Header.Set("Authorization", tc.header)
			}
			got, ok := streamToken(r)
			if got != tc.want || ok != (tc.want != "") {
				t.Fatalf("streamToken = %q, %v; want %q", got, ok, tc.want)
			}
		})
	}
}
