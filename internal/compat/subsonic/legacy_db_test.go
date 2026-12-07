package subsonic

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/services"
)

// TestSubsonicLegacyPasswordWithSymbols sends a login password holding @ and !
// the ways apps send p=: percent-encoded, left raw, hex, and as a POSTed form.
func TestSubsonicLegacyPasswordWithSymbols(t *testing.T) {
	const phrase = "made@up!phrase-42"
	svc := auth.NewService(dbtest.Fresh(t, 4), t.TempDir())
	user := auth.NewUser{Name: "root", IsAdmin: true, AllLibraries: true}
	user.Password = phrase
	if _, err := svc.CreateUser(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, services.Services{Auth: svc})

	const base = "u=root&v=1.16.1&c=test&f=json&p="
	get := func(p string) *http.Request {
		return httptest.NewRequest(http.MethodGet, "/rest/ping?"+base+p, nil)
	}
	post := httptest.NewRequest(http.MethodPost, "/rest/ping", strings.NewReader(base+url.QueryEscape(phrase)))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	for name, req := range map[string]*http.Request{
		"percent-encoded": get(url.QueryEscape(phrase)),
		"raw":             get(phrase),
		"hex":             get("enc:" + hex.EncodeToString([]byte(phrase))),
		"posted form":     post,
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if !strings.Contains(w.Body.String(), `"status":"ok"`) {
			t.Errorf("%s: %s", name, w.Body.String())
		}
	}
}
