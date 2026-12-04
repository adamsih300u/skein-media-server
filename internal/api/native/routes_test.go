package native

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
)

func TestSystemInfo(t *testing.T) {
	set, _ := roles.Parse("api,scanner")
	mux := http.NewServeMux()
	Register(mux, httpserver.ServerInfo{ID: "0123456789abcdef0123456789abcdef", Name: "test", Roles: set})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/info", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var got apitypes.SystemInfo
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "test" || len(got.Roles) != 2 {
		t.Fatalf("unexpected body: %+v", got)
	}
	for _, r := range got.Roles {
		if !r.Valid() {
			t.Errorf("role %q not in spec enum", r)
		}
	}
}
