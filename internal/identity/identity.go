// Package identity gives each Skein install a stable server id. Clients key
// saved servers and credentials on it, so it must survive restarts.
package identity

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const fileName = "server-id"

// ServerID is a 32-char lowercase hex id, the format Jellyfin clients expect.
type ServerID string

// LoadOrCreate reads the id from dataDir, creating it on first run.
func LoadOrCreate(dataDir string) (ServerID, error) {
	path := filepath.Join(dataDir, fileName)
	b, err := os.ReadFile(path)
	if err == nil {
		if id := strings.TrimSpace(string(b)); len(id) == 32 {
			return ServerID(id), nil
		}
		return "", fmt.Errorf("identity: malformed %s", path)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("identity: %w", err)
	}
	id, err := newID()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", fmt.Errorf("identity: %w", err)
	}
	if err := os.WriteFile(path, []byte(id+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("identity: %w", err)
	}
	return ServerID(id), nil
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("identity: %w", err)
	}
	return hex.EncodeToString(b), nil
}
