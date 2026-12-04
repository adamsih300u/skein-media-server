// Package services bundles the process-wide services every API surface
// needs. The native API and each compat adapter take the same bundle, so
// they read identity, sessions and the catalog from one place.
package services

import (
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// Services is what an API surface depends on. Auth and Catalog are nil in
// tests that only exercise public, database-free endpoints.
type Services struct {
	Info    httpserver.ServerInfo
	Auth    *auth.Service
	Catalog *catalog.Store
}
