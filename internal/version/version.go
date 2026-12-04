// Package version holds build metadata injected with -ldflags.
package version

// Version is the Skein release, set at build time.
var Version = "0.0.0-dev"

// JellyfinCompat is the Jellyfin server version Skein reports to Jellyfin
// clients. Clients gate features on this, so raise it only after the
// matching endpoints are implemented.
const JellyfinCompat = "10.11.0"

// ProductName is shown to native clients.
const ProductName = "Skein"
