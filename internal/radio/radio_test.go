package radio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestBlocked(t *testing.T) {
	for _, tc := range []struct {
		ip      string
		blocked bool
	}{
		{"127.0.0.1", true}, {"10.1.2.3", true}, {"172.16.0.1", true}, {"192.168.80.104", true},
		{"169.254.169.254", true}, {"100.64.0.1", true}, {"0.0.0.0", true}, {"224.0.0.1", true},
		{"::1", true}, {"fe80::1", true}, {"fc00::1", true}, {"::ffff:127.0.0.1", true}, {"::ffff:10.0.0.1", true},
		{"8.8.8.8", false}, {"1.1.1.1", false}, {"2606:4700:4700::1111", false}, {"::ffff:8.8.8.8", false},
	} {
		if got := Blocked(netip.MustParseAddr(tc.ip)); got != tc.blocked {
			t.Errorf("Blocked(%s) = %v, want %v", tc.ip, got, tc.blocked)
		}
	}
}

func TestValidateURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"http://radio.example.com/live": true, "https://radio.example.com:8443/a.mp3": true,
		"": false, "ftp://radio.example.com/a": false, "file:///etc/passwd": false, "http:///x": false,
		"http://user:pw@radio.example.com/": false, "radio.example.com": false, "gopher://x/": false,
	} {
		if err := ValidateURL(raw); (err == nil) != ok {
			t.Errorf("ValidateURL(%q) = %v, want ok=%v", raw, err, ok)
		}
	}
}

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
