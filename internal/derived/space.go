package derived

import "github.com/adamsih300u/skein/internal/diskfree"

// Free is the space left on the disk that holds the store, in bytes.
func (s *Store) Free() (uint64, error) { return diskfree.Free(s.root) }
