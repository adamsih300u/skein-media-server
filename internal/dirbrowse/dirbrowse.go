// Package dirbrowse lists folders on the server's disk for the folder picker
// (ADR 0071). It lists folders only, never files.
package dirbrowse

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrInvalid marks a path the caller must change.
var ErrInvalid = errors.New("invalid folder")

// Folder is one folder inside a listing.
type Folder struct {
	Name string
	Path string
}

// Listing is the folders inside one folder. Parent is empty at the root.
type Listing struct {
	Path    string
	Parent  string
	Folders []Folder
}

// Check reports whether path is an absolute path to a folder the server can read.
func Check(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("%w: %q is not an absolute path. Pick a folder with the folder picker.", ErrInvalid, path)
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%w: the server cannot find a folder at %q. Pick another folder.", ErrInvalid, path)
	}
	if _, err := os.ReadDir(path); err != nil {
		return fmt.Errorf("%w: the server cannot read %q. Check its permissions or pick another folder.", ErrInvalid, path)
	}
	return nil
}

// List returns the folders inside path, sorted by name. An empty path lists
// the root. Hidden folders (names that start with a dot) are left out.
func List(path string) (Listing, error) {
	if path == "" {
		path = string(filepath.Separator)
	}
	path = filepath.Clean(path)
	if err := Check(path); err != nil {
		return Listing{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return Listing{}, fmt.Errorf("%w: the server cannot read %q. Check its permissions or pick another folder.", ErrInvalid, path)
	}
	out := Listing{Path: path, Folders: []Folder{}}
	if parent := filepath.Dir(path); parent != path {
		out.Parent = parent
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		full := filepath.Join(path, e.Name())
		if info, err := os.Stat(full); err != nil || !info.IsDir() {
			continue
		}
		out.Folders = append(out.Folders, Folder{Name: e.Name(), Path: full})
	}
	sort.Slice(out.Folders, func(i, j int) bool {
		return strings.ToLower(out.Folders[i].Name) < strings.ToLower(out.Folders[j].Name)
	})
	return out, nil
}
