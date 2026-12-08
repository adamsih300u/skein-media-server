package jellyfin

import (
	"bytes"
	"strconv"
)

// looseInt64 reads a number sent bare or as a string. Jellyfin accepts both,
// and WatchState sends positions as strings.
type looseInt64 int64

func (n *looseInt64) UnmarshalJSON(b []byte) error {
	v, err := strconv.ParseInt(string(bytes.Trim(b, `"`)), 10, 64)
	*n = looseInt64(v)
	return err
}
