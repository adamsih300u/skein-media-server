package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlayedDate(t *testing.T) {
	for raw, want := range map[string]string{
		"2024-03-02T20:15:00+00:00": "2024-03-02 20:15",
		"2024-03-02T15:15:00-05:00": "2024-03-02 20:15",
		"20240302201500":            "2024-03-02 20:15",
		"":                          "",
		"yesterday":                 "",
		"2999-01-01T00:00:00Z":      "",
	} {
		got := ""
		if d := playedDate(raw); d != nil {
			got = d.UTC().Format("2006-01-02 15:04")
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

func TestAsksForRoot(t *testing.T) {
	for query, want := range map[string]bool{
		"":                              true,
		"Fields=ProviderIds&UserId=abc": true,
		"ParentId=abc":                  false,
		"Recursive=true":                false,
		"SortBy=DateCreated&Limit=10":   false,
		"Filters=IsFavorite":            false,
	} {
		r := httptest.NewRequest("GET", "/users/x/items?"+query, nil)
		if got := asksForRoot(readParams(r)); got != want {
			t.Errorf("%q: got %v, want %v", query, got, want)
		}
	}
}

func TestTrailingSlash(t *testing.T) {
	var got string
	h := CaseInsensitive(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.URL.Path }))
	for in, want := range map[string]string{
		"/Users/AB/items/": "/users/ab/items",
		"/Users/":          "/users",
		"/":                "/",
		"/web/":            "/web/",
		"/api/v1/Items/":   "/api/v1/Items/",
	} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", in, nil))
		if got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

// WatchState sends the position as a string; players send a number.
func TestUserDataPosition(t *testing.T) {
	for body, want := range map[string]int64{
		`{"PlaybackPositionTicks":"6000000000"}`: 600000,
		`{"PlaybackPositionTicks":6000000000}`:   600000,
		`{"PlaybackPositionTicks":null}`:         -1,
		`{"Played":false}`:                       -1,
	} {
		var p userDataPatch
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		got := int64(-1)
		if ms := p.state().PositionMs; ms != nil {
			got = *ms
		}
		if got != want {
			t.Errorf("%s: got %d, want %d", body, got, want)
		}
	}
}
