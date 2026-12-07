package scanner

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"time"
)

// videoExts are the containers the scanner picks up.
var videoExts = map[string]bool{
	".mkv": true, ".mp4": true, ".m4v": true, ".mov": true, ".avi": true, ".ts": true,
	".m2ts": true, ".webm": true, ".wmv": true, ".mpg": true, ".mpeg": true, ".flv": true,
}

// sidecarExts are artwork and metadata files that sit next to media.
var sidecarExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".nfo": true}

// skipDirs are folders that never hold anything worth cataloging. Extras
// folders (Trailers, Featurettes, ...) are walked; see classifyExtra.
var skipDirs = map[string]bool{
	"@eadir": true, "#recycle": true, "$recycle.bin": true, "lost+found": true,
	"samples": true, "sample": true,
}

// file is one media file found on disk.
type file struct {
	root  string // the library path it was found under
	path  string
	size  int64
	mtime time.Time
}

// walked is everything one walk of a library root found.
type walked struct {
	unreadable []string // could not be listed; their titles are kept

	files    []file
	extras   []extraFile // bonus videos; only movie libraries use them
	sidecars []string    // artwork and .nfo paths; no stat, so no extra NFS calls
}

// walk lists media files and sidecars under root. Unreadable folders are
// logged and skipped so one bad permission doesn't fail the whole scan.
func walk(ctx context.Context, root string, exts map[string]bool, withExtras bool) (walked, error) {
	var out walked
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == root {
				return err
			}
			slog.Warn("scan: skipping unreadable path", "path", path, "err", err)
			out.unreadable = append(out.unreadable, path)
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || skipDirs[strings.ToLower(name)]) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if sidecarExts[ext] {
			out.sidecars = append(out.sidecars, path)
			return nil
		}
		if !exts[ext] || isSample(strings.TrimSuffix(name, filepath.Ext(name))) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				out.unreadable = append(out.unreadable, path)
			}
			return nil
		}
		f := file{root: root, path: path, size: info.Size(), mtime: info.ModTime().UTC().Truncate(time.Microsecond)}
		if ref, ok := classifyExtra(root, path); withExtras && ok {
			out.extras = append(out.extras, extraFile{file: f, ref: ref})
		} else {
			out.files = append(out.files, f)
		}
		return nil
	})
	return out, err
}
