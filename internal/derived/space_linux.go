//go:build linux

package derived

import (
	"os"
	"syscall"
)

// Free is the space left on the disk that holds the store, in bytes.
func (s *Store) Free() (uint64, error) {
	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return 0, err
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(s.root, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}
