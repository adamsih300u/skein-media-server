package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStaleNFOKeys(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, mod time.Time) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("<movie/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
		return p
	}
	readAt := time.Now().Add(-time.Hour)
	refs := []nfoRef{
		{key: "edited", path: write("edited.nfo", readAt.Add(time.Minute))},
		{key: "same", path: write("same.nfo", readAt.Add(-time.Minute))},
		{key: "never", path: write("never.nfo", readAt.Add(-time.Minute))},
		{key: "gone", path: filepath.Join(dir, "gone.nfo")},
		{key: "unknown", path: write("unknown.nfo", time.Now())},
	}
	state := map[string]*time.Time{
		"edited": &readAt, "same": &readAt, "never": nil, "gone": &readAt,
	}
	got := staleNFOKeys(context.Background(), refs, state)
	want := map[string]bool{"edited": true, "never": true}
	if len(got) != len(want) {
		t.Fatalf("stale = %v, want %v", got, want)
	}
	for k := range want {
		if !got[k] {
			t.Errorf("stale = %v, missing %q", got, k)
		}
	}
}
