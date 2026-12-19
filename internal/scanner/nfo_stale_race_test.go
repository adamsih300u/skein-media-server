package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestStaleNFOKeysMixed interleaves never-read and edited files, so the
// loop and the stat goroutines write the result at the same time. Run it
// with -race; before the fix it also crashed with concurrent map writes.
func TestStaleNFOKeysMixed(t *testing.T) {
	dir := t.TempDir()
	readAt := time.Now().Add(-time.Hour)
	edited := readAt.Add(time.Minute)
	var refs []nfoRef
	state := map[string]*time.Time{}
	for i := range 2000 {
		key := fmt.Sprintf("k%d", i)
		p := filepath.Join(dir, key+".nfo")
		if err := os.WriteFile(p, []byte("<episodedetails/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, edited, edited); err != nil {
			t.Fatal(err)
		}
		refs = append(refs, nfoRef{key: key, path: p})
		if i%2 == 0 {
			state[key] = nil
		} else {
			state[key] = &readAt
		}
	}
	got := staleNFOKeys(context.Background(), refs, state)
	if len(got) != len(refs) {
		t.Fatalf("stale has %d keys, want %d", len(got), len(refs))
	}
}
