package nfo

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// PathFor is the .nfo that describes one media file: the same name beside it.
func PathFor(media string) string {
	return strings.TrimSuffix(media, filepath.Ext(media)) + ".nfo"
}

// Read returns a file's content, or nothing when there is no file.
func Read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err == nil && len(body) > MaxSize {
		return nil, errors.New("the .nfo file is too large to rewrite")
	}
	return body, err
}

// Write replaces path in one step, so a failure leaves the old file whole.
func Write(path string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".skein-nfo-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // gone already after the rename
	_, err = tmp.Write(body)
	if err == nil {
		err = tmp.Chmod(0o644)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
