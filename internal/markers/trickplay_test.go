package markers

import (
	"bytes"
	"testing"
)

func TestSplitJPEGs(t *testing.T) {
	a := []byte{0xFF, 0xD8, 1, 2, 0xFF, 0x00, 3, 0xFF, 0xD9}
	b := []byte{0xFF, 0xD8, 9, 0xFF, 0xD9}
	got := SplitJPEGs(append(append([]byte{}, a...), b...))
	if len(got) != 2 || !bytes.Equal(got[0], a) || !bytes.Equal(got[1], b) {
		t.Fatalf("got %v", got)
	}
	if len(SplitJPEGs([]byte{1, 2, 3})) != 0 {
		t.Fatal("no end marker means no sheet")
	}
}

func TestTrickplayFrames(t *testing.T) {
	for dur, want := range map[int64]int{0: 0, 5_000: 1, 10_000: 2, 2_700_000: 271} {
		if got := TrickplayFrames(dur); got != want {
			t.Errorf("%d ms: got %d, want %d", dur, got, want)
		}
	}
}
