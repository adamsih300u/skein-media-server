package backup_test

import (
	"context"
	"errors"
	"testing"

	"github.com/adamsih300u/skein/internal/backup"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func TestKeepDefaultsThenSaves(t *testing.T) {
	ctx := context.Background()
	k := backup.NewKeepSetting(dbtest.Fresh(t, 2))
	if n, err := k.Keep(ctx); err != nil || n != backup.DefaultKeep {
		t.Fatalf("default: %d, %v", n, err)
	}
	if err := k.SetKeep(ctx, 14); err != nil {
		t.Fatal(err)
	}
	if n, _ := k.Keep(ctx); n != 14 {
		t.Fatalf("saved: %d", n)
	}
	for _, bad := range []int{0, 61, -1} {
		if err := k.SetKeep(ctx, bad); !errors.Is(err, backup.ErrKeep) {
			t.Errorf("keep %d: %v", bad, err)
		}
	}
	if n, _ := k.Keep(ctx); n != 14 {
		t.Fatalf("a bad value changed the setting: %d", n)
	}
}
