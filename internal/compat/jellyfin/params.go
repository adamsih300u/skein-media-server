package jellyfin

import (
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// params reads query parameters case-insensitively, as ASP.NET model
// binding does: Jellyfin web sends ParentId, the Kotlin SDK sends parentId.
type params map[string]string

func readParams(r *http.Request) params {
	p := params{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			p[strings.ToLower(k)] = v[0]
		}
	}
	return p
}

func (p params) str(key string) string { return p[strings.ToLower(key)] }

func (p params) int(key string, fallback int) int {
	if n, err := strconv.Atoi(p.str(key)); err == nil {
		return n
	}
	return fallback
}

func (p params) bool(key string) bool {
	b, _ := strconv.ParseBool(p.str(key))
	return b
}

func (p params) list(key string) []string {
	raw := p.str(key)
	if raw == "" {
		return nil
	}
	var out []string
	for _, s := range strings.Split(raw, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (p params) id(key string) *uuid.UUID {
	id, err := parseID(p.str(key))
	if err != nil {
		return nil
	}
	return &id
}

// parseID accepts both dashed GUIDs and Jellyfin's 32-hex "N" format.
func parseID(s string) (uuid.UUID, error) { return uuid.Parse(s) }

// formatID writes Jellyfin's "N" format: 32 lowercase hex chars, no dashes.
func formatID(id uuid.UUID) string { return hex.EncodeToString(id[:]) }

func formatIDp(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return formatID(*id)
}
