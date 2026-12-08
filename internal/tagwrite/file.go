// Package tagwrite writes tags into music files without ever editing the
// original in place.
package tagwrite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"go.senan.xyz/taglib"

	"github.com/adamsih300u/skein/internal/artwork"
)

// Writable reports why files in dir cannot be changed, or nil.
func Writable(dir string) error {
	err := artwork.CheckWritable(dir)
	switch {
	case errors.Is(err, syscall.EROFS):
		return errors.New("this folder is mounted read-only")
	case errors.Is(err, fs.ErrPermission):
		return errors.New("Skein does not have permission to write in this folder")
	}
	return err
}

// File sets tags on path and returns the tags it had. It works on a copy in
// the same folder, checks the audio is unchanged, then renames over the
// original, so a failure at any point leaves the original as it was.
func File(ctx context.Context, ffmpeg, path string, tags map[string][]string) (map[string][]string, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	// A leading dot keeps the scanner away from the working copy.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".skein-tag-*"+strings.ToLower(filepath.Ext(path)))
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	if err := copyInto(tmp, path); err != nil {
		return nil, err
	}
	before, err := taglib.ReadTags(tmp.Name())
	if err != nil {
		return nil, fmt.Errorf("read tags: %w", err)
	}
	if err := taglib.WriteTags(tmp.Name(), tags, 0); err != nil {
		return nil, fmt.Errorf("write tags: %w", err)
	}
	want, err := audioHash(ctx, ffmpeg, path)
	if err != nil {
		return nil, err
	}
	got, err := audioHash(ctx, ffmpeg, tmp.Name())
	if err != nil {
		return nil, err
	}
	if got != want {
		return nil, errors.New("the audio would have changed; file left alone")
	}
	if err := os.Chmod(tmp.Name(), st.Mode().Perm()); err != nil {
		return nil, err
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		_ = os.Chown(tmp.Name(), int(sys.Uid), int(sys.Gid)) // best effort: needs privilege
	}
	if err := flush(tmp.Name()); err != nil {
		return nil, err
	}
	return before, os.Rename(tmp.Name(), path)
}

func copyInto(dst *os.File, path string) error {
	src, err := os.Open(path)
	if err != nil {
		dst.Close()
		return err
	}
	defer src.Close()
	_, err = io.Copy(dst, src)
	return errors.Join(err, dst.Sync(), dst.Close())
}

func flush(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// audioHash is a checksum of the encoded audio, tags and pictures aside.
func audioHash(ctx context.Context, ffmpeg, path string) (string, error) {
	out, err := exec.CommandContext(ctx, ffmpeg, "-v", "error", "-nostdin", "-i", "file:"+path,
		"-map", "0:a", "-c", "copy", "-f", "md5", "-").Output()
	if err != nil {
		return "", fmt.Errorf("check audio of %s: %w", filepath.Base(path), err)
	}
	return strings.TrimSpace(string(out)), nil
}
