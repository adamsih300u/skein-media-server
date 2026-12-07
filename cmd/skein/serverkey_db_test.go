package main

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
)

// checkServerKey syncs two other users with one admin key, as WatchState does,
// and checks what the key must not reach.
func checkServerKey(t *testing.T, svc *auth.Service, owner auth.Principal,
	call func(method, path, body string, header ...string) (int, string), film uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	add := func(n auth.NewUser) (uuid.UUID, string) {
		t.Helper()
		n.Password = "password-" + n.Name
		u, err := svc.CreateUser(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		return u.ID, strings.ReplaceAll(u.ID.String(), "-", "")
	}
	kidID, kid := add(auth.NewUser{Name: "kid", AllLibraries: true})
	_, walled := add(auth.NewUser{Name: "walled"}) // sees no library
	key, _, err := svc.CreateKey(ctx, owner, "WatchState all", auth.ServerKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CreateKey(ctx, auth.Principal{UserID: kidID}, "x", auth.ServerKey); err == nil {
		t.Error("a non-admin made a server key")
	}
	server := []string{"X-Emby-Token", key}
	expect := func(method, path string, want int, contains string) {
		t.Helper()
		code, body := call(method, path, "", server...)
		if code != want || !strings.Contains(body, contains) {
			t.Errorf("%s %s: %d %s, want %d with %q", method, path, code, body, want, contains)
		}
	}
	expect("GET", "/System/Info", 200, "")
	for _, name := range []string{`"Name":"root"`, `"Name":"kid"`, `"Name":"walled"`} {
		expect("GET", "/Users/", 200, name)
	}
	expect("GET", "/Users/"+kid, 200, `"Name":"kid"`)
	expect("GET", "/Users/"+kid+"/items/"+film.String(), 200, `"Path":"/mnt/movies/Heat.mkv"`)
	expect("POST", "/Users/"+kid+"/PlayedItems/"+film.String()+"?DatePlayed=2023-01-05T00:00:00Z", 200, "2023-01-05")
	expect("GET", "/Users/"+kid+"/items/"+film.String(), 200, `"Played":true`)
	// The mark is the kid's, not the key owner's.
	expect("GET", "/Users/"+strings.ReplaceAll(owner.UserID.String(), "-", "")+"/items/"+film.String(), 200, `"Played":false`)
	// Each user's library limits still hold.
	expect("GET", "/Users/"+walled+"/items/"+film.String(), 404, "")
	expect("POST", "/Users/"+walled+"/PlayedItems/"+film.String(), 404, "")
	// A write names its user, and unknown users are not invented.
	expect("POST", "/UserPlayedItems/"+film.String(), 403, "")
	expect("GET", "/Users/"+uuid.NewString()+"/items/", 404, "")
	expect("GET", "/Sessions", 200, "[]")
	// Outside sync it is nobody.
	expect("GET", "/Items/"+film.String()+"/PlaybackInfo?userId="+kid, 401, "")
	expect("POST", "/Library/Refresh", 401, "")
	if code, _ := call("GET", "/api/v1/users/me", "", "Authorization", "Bearer "+key); code != 401 {
		t.Errorf("server key on native API: %d", code)
	}
	off := true
	if _, err := svc.UpdateUser(ctx, kidID, auth.UserPatch{Disabled: &off}); err != nil {
		t.Fatal(err)
	}
	expect("GET", "/Users/"+kid+"/items/", 403, "")
}
