package radio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// station serves one reply on a loopback address, which the proxy refuses by default.
func station(t *testing.T, contentType string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Icy-Name", "Test FM")
		_, _ = w.Write([]byte("audio-bytes"))
	}))
	t.Cleanup(s.Close)
	return s
}

func get(p *Proxy, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	p.Serve(context.Background(), rec, httptest.NewRequest(http.MethodGet, "/radio", nil), url)
	return rec
}

func TestProxyRefusesLoopbackByDefault(t *testing.T) {
	s := station(t, "audio/mpeg")
	rec := get(NewProxy(func() bool { return false }), s.URL)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("loopback station: status %d, want 502", rec.Code)
	}
}

func TestProxyRelaysWhenPrivateAllowed(t *testing.T) {
	p := NewProxy(func() bool { return true })
	rec := get(p, station(t, "audio/mpeg").URL)
	if rec.Code != http.StatusOK || rec.Body.String() != "audio-bytes" || rec.Header().Get("Icy-Name") != "Test FM" {
		t.Errorf("relay: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	if rec := get(p, station(t, "text/html").URL); rec.Code != http.StatusBadGateway {
		t.Errorf("a web page is not a stream: status %d, want 502", rec.Code)
	}
}
