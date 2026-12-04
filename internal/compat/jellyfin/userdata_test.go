package jellyfin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
)

func TestUserFilters(t *testing.T) {
	cases := []struct {
		query       string
		played, fav string // "", "true", "false"
	}{
		{"", "", ""},
		{"IsPlayed=true", "true", ""},
		{"isplayed=false&IsFavorite=true", "false", "true"},
		{"Filters=IsUnplayed,IsFavorite", "false", "true"},
		{"Filters=IsPlayed", "true", ""},
	}
	str := func(b *bool) string {
		if b == nil {
			return ""
		}
		if *b {
			return "true"
		}
		return "false"
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/Items?"+c.query, nil)
		p, f := userFilters(readParams(r))
		if str(p) != c.played || str(f) != c.fav {
			t.Errorf("%q: played=%s fav=%s, want %s %s", c.query, str(p), str(f), c.played, c.fav)
		}
	}
}

func TestSelfOnly(t *testing.T) {
	me := auth.Principal{UserID: uuid.New()}
	other := uuid.New()
	mux := http.NewServeMux()
	var got bool
	mux.HandleFunc("POST /users/{userId}/playeditems/{itemId}", func(_ http.ResponseWriter, r *http.Request) {
		got = selfOnly(r, me)
	})
	for _, c := range []struct {
		user string
		want bool
	}{{formatID(me.UserID), true}, {me.UserID.String(), true}, {formatID(other), false}, {"placeholder", true}} {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/users/"+c.user+"/playeditems/x", nil))
		if got != c.want {
			t.Errorf("user %s: selfOnly=%v, want %v", c.user, got, c.want)
		}
	}
}
