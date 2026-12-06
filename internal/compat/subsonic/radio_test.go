package subsonic

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/uuid"
)

// A station is played through this server, with the caller's own login, and
// never from the station's address.
func TestRelayURL(t *testing.T) {
	id := uuid.New()
	r := httptest.NewRequest("GET", "http://skein.lan:8096/rest/getInternetRadioStations", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	c := &call{r: r, v: url.Values{"u": {"ann"}, "t": {"tok"}, "s": {"salt"}, "other": {"x"}}}

	u, err := url.Parse(c.relayURL(id))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Scheme != "https" || u.Host != "skein.lan:8096" || u.Path != "/rest/stream" {
		t.Fatalf("relay address = %s", u)
	}
	if q.Get("id") != id.String() || q.Get("u") != "ann" || q.Get("t") != "tok" || q.Get("s") != "salt" {
		t.Fatalf("query = %v", q)
	}
	if q.Has("other") {
		t.Fatal("unrelated parameters must not be copied")
	}
}
