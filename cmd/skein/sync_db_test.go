package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/scanschedule"
	"github.com/adamsih300u/skein/internal/services"
)

// TestKeysHooksAndSync drives the real handler the way Sonarr and WatchState
// do: what each key can and can't reach, which scans a hook queues, and that a
// synced watch mark keeps its date.
func TestKeysHooksAndSync(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	movies, tv, film := uuid.New(), uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/mnt/movies}'), ($2, 'TV', 'shows', '{/mnt/tv}')`, movies, tv)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name, path, provider_ids, mtime)
		VALUES ($1, $2, 'movie', '/mnt/movies/Heat.mkv', 'Heat', 'heat', '/mnt/movies/Heat.mkv', '{"imdb":"tt0113277","tmdb":"949"}', '2019-05-06T00:00:00Z')`, film, movies)

	svc := auth.NewService(pool, t.TempDir())
	admin, err := svc.CreateUser(ctx, auth.NewUser{Name: "root", Password: "password-root", IsAdmin: true, AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.Principal{UserID: admin.ID, IsAdmin: true}
	serverKey, _, err := svc.CreateKey(ctx, owner, "WatchState", auth.ServerKey)
	if err != nil {
		t.Fatal(err)
	}
	scanKey, scanRow, err := svc.CreateKey(ctx, owner, "Sonarr", auth.ScanKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CreateKey(ctx, auth.Principal{UserID: admin.ID}, "x", auth.ScanKey); err == nil {
		t.Error("a non-admin made a scan key")
	}

	all, err := roles.Parse("all")
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(services.Services{
		Info: httpserver.ServerInfo{ID: "id", Name: "t", Roles: all}, Auth: svc,
		Catalog: catalog.NewStore(pool), 
	})
	call := func(method, path, body string, header ...string) (int, string) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		for i := 0; i+1 < len(header); i += 2 {
			r.Header.Set(header[i], header[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	app := []string{"Authorization", `MediaBrowser Token="` + serverKey + `"`}
	uid := strings.ReplaceAll(admin.ID.String(), "-", "")
	item := "/Users/" + uid + "/items/" + film.String()

	// Keys stay in their lanes.
	for _, c := range []struct {
		name, path string
		header     []string
		want       int
	}{
		{"server key on native API", "/api/v1/users/me", []string{"Authorization", "Bearer " + serverKey}, 401},
		{"scan key on Jellyfin API", "/Users/Me", []string{"X-Emby-Token", scanKey}, 401},
		{"server key on Jellyfin API", "/Users/Me", app, 200},
	} {
		if code, body := call("GET", c.path, "", c.header...); code != c.want {
			t.Errorf("%s: %d, want %d: %s", c.name, code, c.want, body)
		}
	}
	if _, body := call("GET", "/Users/Me", "", app...); strings.Contains(body, `"IsAdministrator":true`) {
		t.Error("a server key carried admin rights")
	}

	// What WatchState reads.
	if _, body := call("GET", "/Users/"+uid+"/items/", "", app...); !strings.Contains(body, `"CollectionType":"movies"`) {
		t.Errorf("bare item list is not the libraries: %s", body)
	}
	_, body := call("GET", "/Users/"+uid+"/items/?parentId="+movies.String()+"&recursive=true&includeItemTypes=Movie,Episode&fields=ProviderIds,Path&limit=1000", "", app...)
	for _, want := range []string{`"Imdb":"tt0113277"`, `"Tmdb":"949"`, `"Path":"/mnt/movies/Heat.mkv"`, `"DateCreated":"2019-05-06T00:00:00Z"`} {
		if !strings.Contains(body, want) {
			t.Errorf("listing lacks %s: %s", want, body)
		}
	}
	if _, body := call("GET", "/Users/"+uid+"/items/?recursive=true&includeItemTypes=Movie&limit=0", "", app...); !strings.Contains(body, `"Items":[]`) || !strings.Contains(body, `"TotalRecordCount":1`) {
		t.Errorf("limit=0 should only count: %s", body)
	}

	// A synced mark keeps its date, in the item and in play history.
	state := func() (played bool, count int, position int64, events string) {
		t.Helper()
		var d struct {
			UserData struct {
				Played                bool
				PlayCount             int
				PlaybackPositionTicks int64
			}
		}
		_, body := call("GET", item, "", app...)
		if err := json.Unmarshal([]byte(body), &d); err != nil {
			t.Fatal(err, body)
		}
		if err := pool.QueryRow(ctx, `SELECT coalesce(string_agg(to_char(played_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'), ','), '') FROM play_events`).Scan(&events); err != nil {
			t.Fatal(err)
		}
		return d.UserData.Played, d.UserData.PlayCount, d.UserData.PlaybackPositionTicks, events
	}
	played := "/Users/" + uid + "/PlayedItems/" + film.String()
	if code, body := call("POST", played+"?DatePlayed=2024-03-02T20:15:00%2B00:00", "", app...); code != 200 || !strings.Contains(body, "2024-03-02") {
		t.Fatalf("dated mark: %d %s", code, body)
	}
	call("POST", played+"?DatePlayed=2024-03-02T20:15:00%2B00:00", "", app...) // a second sync counts nothing
	if p, n, _, ev := state(); !p || n != 1 || ev != "2024-03-02" {
		t.Errorf("after sync: played=%v count=%d events=%q", p, n, ev)
	}
	if code, body := call("POST", item+"/UserData", `{"Played":false,"PlaybackPositionTicks":600000000,"LastPlayedDate":"2024-04-01T00:00:00Z"}`, app...); code != 200 {
		t.Fatalf("progress: %d %s", code, body)
	}
	if p, n, pos, _ := state(); p || n != 0 || pos != 600000000 {
		t.Errorf("after progress: played=%v count=%d position=%d", p, n, pos)
	}
	if code, body := call("GET", "/Sessions", "", app...); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Errorf("sessions: %d %s", code, body)
	}

	// Hooks.
	queued := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `SELECT coalesce(string_agg(l.name || CASE WHEN j.run_after > now() + interval '20 seconds' THEN ' later' ELSE ' now' END, ', ' ORDER BY l.name), '')
			FROM scan_jobs j JOIN libraries l ON l.id = j.library_id WHERE j.state = 'queued'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	sonarr := `{"eventType":"Download","series":{"path":"/tv/Bluey","title":"Bluey"},"episodes":[{"id":1}]}`
	for _, header := range [][]string{nil, {"X-Api-Key", serverKey}, {"X-Api-Key", "nonsense"}} {
		if code, _ := call("POST", "/api/v1/hooks/scan", sonarr, header...); code != 401 {
			t.Errorf("hook with %v: %d, want 401", header, code)
		}
	}
	basic := httptest.NewRequest("POST", "/", nil)
	basic.SetBasicAuth("sonarr", scanKey)
	if code, body := call("POST", "/api/v1/hooks/scan", sonarr, "Authorization", basic.Header.Get("Authorization")); code != 202 || !strings.Contains(body, `"TV"`) {
		t.Fatalf("sonarr hook: %d %s", code, body)
	}
	if got := queued(); got != "TV later" {
		t.Errorf("queued %q", got)
	}
	if code, _ := call("POST", "/api/v1/hooks/scan", "", "X-Api-Key", scanKey); code != 202 {
		t.Errorf("bare hook: %d", code)
	}
	if got := queued(); got != "Movies later, TV later" {
		t.Errorf("queued %q", got)
	}

	checkServerKey(t, svc, owner, call, film)
	checkArrConnection(t, call, queued, func() { exec(`DELETE FROM scan_jobs`) }, scanKey, serverKey)
	exec(`DELETE FROM scan_jobs`)
	if code, _ := call("POST", "/api/v1/hooks/scan", "", "X-Api-Key", scanKey); code != 202 {
		t.Fatalf("hook: %d", code)
	}

	// The timed scan leaves waiting jobs alone and queues only what is due.
	sched := scanschedule.New(pool)
	exec(`UPDATE scan_jobs SET state = 'done', finished_at = now() - interval '7 hours' WHERE library_id = $1`, movies)
	exec(`UPDATE scan_jobs SET state = 'done', finished_at = now() - interval '5 minutes' WHERE library_id = $1`, tv)
	if err := sched.QueueDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got := queued(); got != "Movies now" {
		t.Errorf("timed scan queued %q", got)
	}
	// Each library has its own timer, and 0 turns it off.
	exec(`DELETE FROM scan_jobs WHERE state = 'queued'`)
	exec(`UPDATE libraries SET options = options || '{"scan_interval_minutes": 0}' WHERE id = $1`, movies)
	exec(`UPDATE libraries SET options = options || '{"scan_interval_minutes": 15}' WHERE id = $1`, tv)
	exec(`UPDATE scan_jobs SET finished_at = now() - interval '20 minutes' WHERE library_id = $1`, tv)
	if err := sched.QueueDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got := queued(); got != "TV now" {
		t.Errorf("per-library timer queued %q", got)
	}

	// Revoking works at once on this server, and so does disabling the owner.
	if err := svc.DeleteKey(ctx, owner, scanRow.ID); err != nil {
		t.Fatal(err)
	}
	if code, _ := call("POST", "/api/v1/hooks/scan", "", "X-Api-Key", scanKey); code != 401 {
		t.Errorf("revoked scan key: %d", code)
	}
	exec(`UPDATE users SET disabled = true`)
	time.Sleep(10 * time.Millisecond)
	if _, err := auth.NewService(pool, t.TempDir()).ValidateKey(ctx, serverKey, auth.ServerKey); err == nil {
		t.Error("a disabled user's key still works")
	}
}
