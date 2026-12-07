package readahead

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Process reports where the process pid is reading in path, from Linux's
// /proc. It works for any container format, with no index to parse. Where
// /proc is missing it reports nothing.
func Process(pid int, path string) Position {
	dir := filepath.Join("/proc", strconv.Itoa(pid))
	want, err := filepath.EvalSymlinks(path)
	if err != nil {
		want = path
	}
	fd := ""
	return func() (int64, bool) {
		if target, err := os.Readlink(filepath.Join(dir, "fd", fd)); fd == "" || err != nil || target != want {
			if fd = find(filepath.Join(dir, "fd"), want); fd == "" {
				return 0, false
			}
		}
		info, err := os.ReadFile(filepath.Join(dir, "fdinfo", fd))
		if err != nil {
			return 0, false
		}
		return offset(string(info))
	}
}

// find is the descriptor in dir that has path open, or "".
func find(dir, path string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if target, err := os.Readlink(filepath.Join(dir, e.Name())); err == nil && target == path {
			return e.Name()
		}
	}
	return ""
}

// offset reads the "pos:" line of an fdinfo file.
func offset(info string) (int64, bool) {
	for line := range strings.Lines(info) {
		if v, ok := strings.CutPrefix(line, "pos:"); ok {
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			return n, err == nil
		}
	}
	return 0, false
}
