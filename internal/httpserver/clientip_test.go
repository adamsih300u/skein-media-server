package httpserver

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	tp, err := ParseTrustedProxies("10.0.0.0/8, 192.168.80.126")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, peer, xff, want string
	}{
		{"untrusted peer ignores header", "203.0.113.9:5000", "1.2.3.4", "203.0.113.9"},
		{"trusted peer uses header", "192.168.80.126:443", "198.51.100.7", "198.51.100.7"},
		{"skips trusted hops from the right", "10.1.2.3:80", "198.51.100.7, 10.9.9.9", "198.51.100.7"},
		{"forged left entry is not trusted", "10.1.2.3:80", "6.6.6.6, 198.51.100.7", "198.51.100.7"},
		{"garbage falls back to peer", "10.1.2.3:80", "nonsense", "10.1.2.3"},
		{"no header", "10.1.2.3:80", "", "10.1.2.3"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.peer
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := tp.ClientIP(r); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
	if _, err := ParseTrustedProxies("not-an-ip"); err == nil {
		t.Error("bad proxy accepted")
	}
}
