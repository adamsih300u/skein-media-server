// Package config loads typed process configuration from flags and
// SKEIN_* environment variables. Flags win over environment.
package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/adamsih300u/skein/internal/roles"
)

// Config is the full runtime configuration for one Skein process.
type Config struct {
	Listen     string    // HTTP listen address; 8096 matches Jellyfin so clients find us
	DataDir    string    // persistent state: server identity, later SQLite/caches
	ServerName string    // friendly name shown to clients
	Roles      roles.Set // services this process runs
}

// Load parses args (without the program name) over environment defaults.
func Load(args []string) (Config, error) {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("skein", flag.ContinueOnError)
	listen := fs.String("listen", env("SKEIN_LISTEN", ":8096"), "HTTP listen address")
	dataDir := fs.String("data-dir", env("SKEIN_DATA_DIR", "/config"), "persistent data directory")
	name := fs.String("server-name", env("SKEIN_SERVER_NAME", host), "server name shown to clients")
	target := fs.String("target", env("SKEIN_TARGET", "all"), "roles to run: all or a list of api,catalog,scanner,transcode")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	set, err := roles.Parse(*target)
	if err != nil {
		return Config{}, fmt.Errorf("--target: %w", err)
	}
	if *name == "" {
		*name = "Skein"
	}
	return Config{Listen: *listen, DataDir: *dataDir, ServerName: *name, Roles: set}, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
