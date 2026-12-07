package tcconfig

import (
	"context"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func TestSavedSettingsWinOverDefaults(t *testing.T) {
	ctx := context.Background()
	store := NewStore(dbtest.Fresh(t, 1), Defaults(2*time.Minute, Auto))
	got, err := store.Get(ctx)
	if err != nil || got.AheadSeconds != 120 {
		t.Fatalf("before saving: %+v, %v", got, err)
	}
	want := Settings{AheadSeconds: 300, BehindSeconds: 90, StreamLimitMB: 4096, ScratchLimitMB: 8192, Encoder: Software}
	if err := store.Set(ctx, want); err != nil {
		t.Fatal(err)
	}
	if got, err = store.Get(ctx); err != nil || got != want {
		t.Errorf("after saving: %+v, %v", got, err)
	}
}
