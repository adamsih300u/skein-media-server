package dirbrowse

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mkdirs(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, n := range names {
		if err := os.MkdirAll(filepath.Join(root, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListFoldersOnly(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "Zebra", "apple", ".hidden", "Movies/Action")
	if err := os.WriteFile(filepath.Join(root, "file.mkv"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "apple"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	got, err := List(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range got.Folders {
		names = append(names, f.Name)
	}
	want := []string{"apple", "link", "Movies", "Zebra"}
	if len(names) != len(want) {
		t.Fatalf("folders = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("folders = %v, want %v", names, want)
		}
	}
	if got.Parent != filepath.Dir(root) {
		t.Fatalf("parent = %q, want %q", got.Parent, filepath.Dir(root))
	}
}

func TestListRootHasNoParent(t *testing.T) {
	got, err := List("")
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "/" || got.Parent != "" {
		t.Fatalf("root listing = %q parent %q", got.Path, got.Parent)
	}
}

func TestCheckRejects(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "f")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"relative/path", filepath.Join(root, "missing"), file} {
		if err := Check(p); !errors.Is(err, ErrInvalid) {
			t.Fatalf("Check(%q) = %v, want ErrInvalid", p, err)
		}
	}
	if err := Check(root); err != nil {
		t.Fatalf("Check(root) = %v", err)
	}
}
