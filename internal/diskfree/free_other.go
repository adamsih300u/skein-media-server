//go:build !linux

// Package diskfree reports the space left on a disk. The derived store and
// the backup store share it.
package diskfree

import "math"

// Free reports no limit where the server does not run in production.
func Free(string) (uint64, error) { return math.MaxUint64, nil }
