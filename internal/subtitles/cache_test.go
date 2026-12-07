package subtitles

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCacheReadsOnceUntilTheFileChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.mkv")
	write := func(body string) {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	var c cache
	reads := 0
	read := func() ([]byte, error) { reads++; return []byte("WEBVTT"), nil }
	fail := func() ([]byte, error) { return nil, errors.New("storage hiccup") }

	if _, err := c.get(path, 2, fail); err == nil {
		t.Fatal("a failed read must be reported")
	}
	for range 2 {
		if got, err := c.get(path, 2, read); err != nil || string(got) != "WEBVTT" {
			t.Fatalf("got %q, %v", got, err)
		}
	}
	if reads != 1 {
		t.Errorf("read %d times, want 1", reads)
	}
	write("longer")
	if _, err := c.get(path, 2, read); err != nil || reads != 2 {
		t.Errorf("a changed file must be read again: reads %d, %v", reads, err)
	}
}
