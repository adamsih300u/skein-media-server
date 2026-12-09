package main

import (
	"strings"
	"testing"
)

type testCall func(method, path, body string, header ...string) (int, string)

// checkArrConnection makes the requests the "Emby / Jellyfin" connection of
// Sonarr, Radarr and Lidarr makes. queued describes and clearQueue empties the
// scan queue.
func checkArrConnection(t *testing.T, call testCall, queued func() string, clearQueue func(), scanKey, serverKey string) {
	t.Helper()
	as := func(app, key string) []string {
		return []string{"User-Agent", app + "/4.0 (linux)", "X-MediaBrowser-Token", key,
			"Authorization", `MediaBrowser Token="` + key + `"`}
	}
	sonarr := as("Sonarr", scanKey)

	if code, _ := call("GET", "/System/Configuration", "", sonarr...); code != 200 {
		t.Fatalf("connection test: %d", code)
	}
	if code, _ := call("GET", "/System/Configuration", "", as("Sonarr", "nonsense")...); code != 401 {
		t.Errorf("connection test with a bad key: %d, want 401", code)
	}
	if code, _ := call("GET", "/System/Configuration", "", as("Sonarr", serverKey)...); code != 401 {
		t.Errorf("connection test with a server key: %d, want 401", code)
	}
	// A scan key is shown no titles and no folders.
	for _, path := range []string{"/Items?recursive=true&includeItemTypes=Movie&fields=Path,ProviderIds", "/Library/MediaFolders"} {
		if code, body := call("GET", path, "", sonarr...); code != 200 || !strings.Contains(body, `"Items":[]`) {
			t.Errorf("%s with a scan key: %d %s", path, code, body)
		}
	}
	for _, path := range []string{"/Users", "/Sessions", "/UserViews"} {
		if code, _ := call("GET", path, "", sonarr...); code != 401 {
			t.Errorf("%s with a scan key: %d, want 401", path, code)
		}
	}

	update := `{"Updates":[{"Path":"/elsewhere/Bluey","UpdateType":null}]}`
	for _, c := range []struct{ app, path, body, want string }{
		{"Sonarr", "/Library/Media/Updated", update, "TV later"},
		{"Radarr", "/Library/Media/Updated", update, "Movies later"},
		{"script", "/Library/Media/Updated", `{"Updates":[{"Path":"/mnt/tv/Bluey"}]}`, "TV later"},
		{"Lidarr", "/Library/Refresh", "", ""}, // no music library here
		{"script", "/Library/Refresh", "", "Movies later, TV later"},
	} {
		clearQueue()
		if code, body := call("POST", c.path, c.body, as(c.app, scanKey)...); code != 204 {
			t.Errorf("%s %s: %d %s", c.app, c.path, code, body)
		}
		if got := queued(); got != c.want {
			t.Errorf("%s %s queued %q, want %q", c.app, c.path, got, c.want)
		}
	}
	clearQueue()
	if code, _ := call("POST", "/Library/Refresh", "", as("Sonarr", serverKey)...); code != 401 || queued() != "" {
		t.Errorf("refresh with a server key: %d, queued %q", code, queued())
	}
}
