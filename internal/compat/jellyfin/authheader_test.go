package jellyfin

import (
	"net/http/httptest"
	"testing"
)

func TestReadClientAuth(t *testing.T) {
	r := httptest.NewRequest("GET", "/Users/Me", nil)
	r.Header.Set("X-Emby-Authorization",
		`MediaBrowser Client="Jellyfin Web", Device="Firefox, Linux", DeviceId="abc123", Version="10.11.0", Token="deadbeef"`)
	ca := readClientAuth(r)
	if ca.Token != "deadbeef" || ca.Device.ID != "abc123" || ca.Device.Name != "Firefox, Linux" || ca.Device.Client != "Jellyfin Web" {
		t.Fatalf("got %+v", ca)
	}

	r = httptest.NewRequest("GET", "/Items?api_key=cafe", nil)
	if got := readClientAuth(r).Token; got != "cafe" {
		t.Fatalf("api_key: got %q", got)
	}

	r = httptest.NewRequest("GET", "/Items", nil)
	r.Header.Set("Authorization", `MediaBrowser Client="Findroid", DeviceId="d"`)
	r.Header.Set("X-Emby-Token", "tok")
	if ca := readClientAuth(r); ca.Token != "tok" || ca.Device.Client != "Findroid" {
		t.Fatalf("header token: got %+v", ca)
	}

	r = httptest.NewRequest("GET", "/Items", nil)
	r.Header.Set("Authorization", "Bearer something")
	if ca := readClientAuth(r); ca.Token != "" {
		t.Fatalf("bearer should not be read here: %+v", ca)
	}
}
