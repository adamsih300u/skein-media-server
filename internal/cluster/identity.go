package cluster

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// DeriveID returns the worker's stable ID. It is a hash of the worker's name,
// so a restart, a reschedule or a new image keeps the ID and the admin's
// overrides. The worker keeps no file. Two workers with one name share an ID.
func DeriveID(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("the worker has no name")
	}
	sum := sha256.Sum256([]byte("skein-worker:" + name))
	return hex.EncodeToString(sum[:8]), nil
}
