//go:build linux

// Package diskfree reports the space left on a disk. The derived store and
// the backup store share it.
package diskfree

import (
	"os"
	"syscall"
)

// Free is the space left, in bytes, on the disk that holds dir. It makes dir
// when it is missing.
func Free(dir string) (uint64, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}
