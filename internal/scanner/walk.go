package scanner

import (
	"context"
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

// skipDirs are folders that never hold main features or episodes.
var skipDirs = map[string]bool{
	"@eadir": true, "#recycle": true, "$recycle.bin": true, "lost+found": true,
	"extras": true, "featurettes": true, "behind the scenes": true, "deleted scenes": true,
	"trailers": true, "samples": true, "sample": true, "interviews": true, "shorts": true,
}

// file is one media file found on disk.
type file struct {
	root  string // the library path it was found under
	path  string
	size  int64
	mtime time.Time
}

// walk lists media files under root. Unreadable folders are logged and
// skipped so one bad permission doesn't fail the whole scan.
func walk(ctx context.Context, root string) ([]file, error) {
	var out []file
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == root {
				return err
			}
			slog.Warn("scan: skipping unreadable path", "path", path, "err", err)
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || skipDirs[strings.ToLower(name)]) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || !videoExts[strings.ToLower(filepath.Ext(name))] {
			return nil
		}
		if strings.Contains(strings.ToLower(name), "sample") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		out = append(out, file{root: root, path: path, size: info.Size(), mtime: info.ModTime().UTC().Truncate(time.Microsecond)})
		return nil
	})
	return out, err
}
