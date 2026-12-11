package derived

import (
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
)

func TestReplaceSwapsTheWholeSet(t *testing.T) {
	s, id := New(t.TempDir()), uuid.New()
	if err := s.Replace("trickplay", id, map[string][]byte{"0.jpg": []byte("a"), "1.jpg": []byte("b")}); err != nil {
		t.Fatal(err)
	}
	if err := s.Replace("trickplay", id, map[string][]byte{"0.jpg": []byte("c")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Path("trickplay", id, "1.jpg"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old file survived: %v", err)
	}
	p, err := s.Path("trickplay", id, "0.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "c" {
		t.Fatalf("got %q", b)
	}
}

func TestNamesCannotEscape(t *testing.T) {
	s, id := New(t.TempDir()), uuid.New()
	if err := s.Replace("trickplay", id, map[string][]byte{"../x": nil}); err == nil {
		t.Fatal("a path in a name was accepted")
	}
	if _, err := s.Path("trickplay", id, "../../x"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

func TestRemove(t *testing.T) {
	s, id := New(t.TempDir()), uuid.New()
	_ = s.Replace("trickplay", id, map[string][]byte{"0.jpg": nil})
	if err := s.Remove("trickplay", id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Path("trickplay", id, "0.jpg"); err == nil {
		t.Fatal("file remains")
	}
}

func TestRoomyReadsTheDisk(t *testing.T) {
	s := New(t.TempDir())
	free, err := s.Free()
	if err != nil || free == 0 {
		t.Fatalf("free %d, %v", free, err)
	}
	if got, want := s.Roomy(), free > MinFree; got != want {
		t.Fatalf("roomy %v with %d free", got, free)
	}
}
