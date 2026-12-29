package markers

import "time"

const (
	baseLimit = 15 * time.Minute // a hung mount must not hold a worker for ever
	// slowestRead is the lowest read speed, in bytes a second, that still
	// finishes. Four previews at once read about 21 MB/s each on the cluster.
	slowestRead = 8_000_000
)

// Limit is how long the operation may run. Trickplay reads the whole file, so
// its limit grows with the file. The others read a part of it.
func (r Request) Limit() time.Duration {
	if r.Op != Trickplay || r.SizeBytes <= 0 {
		return baseLimit
	}
	return baseLimit + time.Duration(r.SizeBytes/slowestRead)*time.Second
}
