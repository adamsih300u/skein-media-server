// Package roles parses the --target flag that decides which services a
// Skein process runs. One image, many shapes: "all" for a single container,
// or a comma list to split services across pods.
package roles

import (
	"fmt"
	"slices"
	"strings"
)

// Role is one service a Skein process can run.
type Role string

const (
	All       Role = "all"
	API       Role = "api"
	Catalog   Role = "catalog"
	Scanner   Role = "scanner"
	Transcode Role = "transcode"
)

// Known lists every concrete role (excluding All), in start order.
var Known = []Role{Catalog, Scanner, Transcode, API}

// Set is an immutable set of enabled roles.
type Set struct {
	roles []Role
}

// Parse reads a comma-separated target list such as "api,scanner".
func Parse(target string) (Set, error) {
	var out []Role
	for _, part := range strings.Split(target, ",") {
		r := Role(strings.ToLower(strings.TrimSpace(part)))
		switch {
		case r == "":
			continue
		case r == All:
			return Set{roles: slices.Clone(Known)}, nil
		case !slices.Contains(Known, r):
			return Set{}, fmt.Errorf("unknown target %q (want all, %s)", r, joined())
		case !slices.Contains(out, r):
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return Set{}, fmt.Errorf("empty target")
	}
	return Set{roles: out}, nil
}

// Has reports whether r is enabled.
func (s Set) Has(r Role) bool { return slices.Contains(s.roles, r) }

// List returns the enabled roles in start order.
func (s Set) List() []Role {
	out := make([]Role, 0, len(s.roles))
	for _, r := range Known {
		if s.Has(r) {
			out = append(out, r)
		}
	}
	return out
}

// Strings returns the enabled roles as strings, for APIs and logs.
func (s Set) Strings() []string {
	list := s.List()
	out := make([]string, len(list))
	for i, r := range list {
		out[i] = string(r)
	}
	return out
}

func joined() string {
	parts := make([]string, len(Known))
	for i, r := range Known {
		parts[i] = string(r)
	}
	return strings.Join(parts, ", ")
}
