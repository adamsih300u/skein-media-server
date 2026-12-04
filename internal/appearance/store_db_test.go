package appearance

import (
	"context"
	"errors"
	"testing"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func TestStoreRoundTrip(t *testing.T) {
	pool := dbtest.Fresh(t, 1)
	ctx := context.Background()
	s := NewStore(pool)

	got, err := s.Get(ctx)
	if err != nil || got != Defaults() {
		t.Fatalf("fresh Get = %+v, %v; want defaults", got, err)
	}

	want := Settings{Theme: "christmas", LibraryTiles: TileColors}
	if err := s.Set(ctx, want); err != nil {
		t.Fatal(err)
	}
	if got, err = s.Get(ctx); err != nil || got != want {
		t.Fatalf("Get after Set = %+v, %v; want %+v", got, err, want)
	}

	if err := s.Set(ctx, Settings{Theme: "nope", LibraryTiles: TilePosters}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Set(unknown theme) = %v, want ErrInvalid", err)
	}
	if got, _ = s.Get(ctx); got != want {
		t.Fatalf("a rejected Set changed the settings to %+v", got)
	}
}

// A theme removed in a later release must not break every page load.
func TestStoreFallsBackWhenSavedThemeIsGone(t *testing.T) {
	pool := dbtest.Fresh(t, 1)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO server_values (name, value) VALUES ($1, $2)`,
		valueName, `{"theme":"halloween","libraryTiles":"posters"}`); err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(pool).Get(ctx)
	if err != nil || got != Defaults() {
		t.Fatalf("Get = %+v, %v; want defaults", got, err)
	}
}
