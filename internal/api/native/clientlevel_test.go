package native

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/adamsih300u/skein/internal/version"
)

func TestRequireClientLevel(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	h := requireClientLevel(ok)
	below := strconv.Itoa(version.MinClientAPILevel - 1)
	at := strconv.Itoa(version.MinClientAPILevel)
	cases := []struct {
		name, path, level string
		want              int
	}{
		{"no header passes", Prefix + "/me", "", http.StatusOK},
		{"current level passes", Prefix + "/me", at, http.StatusOK},
		{"old level refused", Prefix + "/me", below, http.StatusUpgradeRequired},
		{"old level may read system info", systemInfoPath, below, http.StatusOK},
		{"garbage passes", Prefix + "/me", "x", http.StatusOK},
	}
	for _, c := range cases {
		if c.name == "old level refused" && version.MinClientAPILevel < 1 {
			continue
		}
		r := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.level != "" {
			r.Header.Set(apiLevelHeader, c.level)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, w.Code, c.want)
		}
	}
}
