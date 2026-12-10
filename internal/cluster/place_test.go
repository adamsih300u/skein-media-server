package cluster

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

func TestPlaceNamesTheNodeAndItsEncoder(t *testing.T) {
	pool, srv := api(t)
	var cfg atomic.Pointer[Config]
	join(t, pool, srv, "gar-01", &fakeEngine{id: "w"}, &cfg)
	local := &fakeEngine{id: "l", active: 3}
	r := NewRouter(pool, local)
	if id, err := r.Begin(context.Background(), transcode.Owner{}, transcode.Source{}, playback.Plan{}, 0); err != nil || id != "w" {
		t.Fatalf("begin: %q %v", id, err)
	}
	waitFor(t, func() bool {
		at, ok := r.Place("w")
		return ok && at.Node == "gar-01" && at.Encoder == "fake-enc"
	})
	// A session this process holds is placed here.
	if at, ok := r.Place("not-on-a-worker"); !ok || at != (playback.Placement{Node: playback.ThisServer, Encoder: "fake-enc"}) {
		t.Errorf("local placement = %+v, %v", at, ok)
	}
	// Without a local transcoder an unknown session has no place.
	if _, ok := NewRouter(pool, nil).Place("not-on-a-worker"); ok {
		t.Error("placed a session nobody holds")
	}
}

func TestPlaceOfFallsBackToThisServer(t *testing.T) {
	got := transcode.PlaceOf(&fakeEngine{}, "any", "libx264")
	if got != (playback.Placement{Node: playback.ThisServer, Encoder: "libx264"}) {
		t.Errorf("placement = %+v", got)
	}
}
