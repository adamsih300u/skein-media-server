package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The web player needs blob: media (hls.js via Media Source Extensions);
// losing it leaves a dead video element with no error.
func TestWebCSPAllowsHlsPlayback(t *testing.T) {
	h := SecurityHeaders("/web/", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/web/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"media-src 'self' blob:", "worker-src 'self' blob:"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
}

func TestAPIResponsesCarryNoCSP(t *testing.T) {
	h := SecurityHeaders("/web/", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/items", nil))
	if got := rec.Header().Get("Content-Security-Policy"); got != "" {
		t.Errorf("API response has CSP %q", got)
	}
}
