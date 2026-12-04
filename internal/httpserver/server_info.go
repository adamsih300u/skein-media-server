package httpserver

import (
	"github.com/adamsih300u/skein/internal/identity"
	"github.com/adamsih300u/skein/internal/providers/keys"
	"github.com/adamsih300u/skein/internal/roles"
)

// ServerInfo is the process-wide identity handed to every API surface.
// Native and compat handlers both read from it instead of each loading
// config, which keeps what they report in sync.
type ServerInfo struct {
	ID        identity.ServerID
	Name      string
	Roles     roles.Set
	Providers []keys.Status // metadata providers; never the keys themselves
}
