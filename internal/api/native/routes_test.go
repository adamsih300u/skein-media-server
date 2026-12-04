package native

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/services"
)

func testMux(t *testing.T) *http.ServeMux {
	t.Helper()
	set, _ := roles.Parse("api,scanner")
	mux := http.NewServeMux()
	Register(mux, services.Services{Info: httpserver.ServerInfo{ID: "0123456789abcdef0123456789abcdef", Name: "test", Roles: set}})
	return mux
}

func TestSystemInfo(t *testing.T) {
	rec := httptest.NewRecorder()
	testMux(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/info", nil))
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

func TestProtectedNeedsToken(t *testing.T) {
	for _, path := range []string{"/api/v1/users/me", "/api/v1/libraries", "/api/v1/items"} {
		rec := httptest.NewRecorder()
		testMux(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", path, rec.Code)
		}
	}
}

// TestPublicOpsMatchSpec keeps publicOps in step with `security: []` in the spec.
func TestPublicOpsMatchSpec(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../../api/openapi/skein.yaml")
	if err != nil {
		t.Fatal(err)
	}
	inSpec := map[string]bool{}
	for _, item := range doc.Paths.Map() {
		for _, op := range item.Operations() {
			if op.Security != nil && len(*op.Security) == 0 {
				inSpec[strings.ToUpper(op.OperationID[:1])+op.OperationID[1:]] = true
			}
		}
	}
	for op := range inSpec {
		if !publicOps[op] {
			t.Errorf("%s is public in the spec but not in publicOps", op)
		}
	}
	for op := range publicOps {
		if !inSpec[op] {
			t.Errorf("%s is in publicOps but requires auth in the spec", op)
		}
	}
}
