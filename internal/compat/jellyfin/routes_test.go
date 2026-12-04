package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/services"
)

func TestPublicInfoCaseInsensitive(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, services.Services{Info: httpserver.ServerInfo{ID: "0123456789abcdef0123456789abcdef", Name: "test"}})
	h := CaseInsensitive(mux)

	for _, path := range []string{"/System/Info/Public", "/system/info/public"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		var got PublicSystemInfo
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got.ID != "0123456789abcdef0123456789abcdef" || got.ProductName != "Jellyfin Server" {
			t.Fatalf("%s: unexpected body %+v", path, got)
		}
	}
}

func TestBrowseNeedsToken(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, services.Services{})
	h := CaseInsensitive(mux)
	for _, path := range []string{"/Users/Me", "/UserViews", "/Items", "/Shows/abc/Seasons"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", path, rec.Code)
		}
	}
}
