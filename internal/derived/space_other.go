//go:build !linux

package derived

import "math"

// Free reports no limit where the server does not run in production.
func (s *Store) Free() (uint64, error) { return math.MaxUint64, nil }
