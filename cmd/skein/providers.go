package main

import (
	"log/slog"

	"github.com/adamsih300u/skein/internal/providers"
	"github.com/adamsih300u/skein/internal/providers/fanart"
	"github.com/adamsih300u/skein/internal/providers/keys"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

// newProviders registers each provider that has a key. A provider without
// one is off, and says so in the log and in system info.
func newProviders(ks keys.Set) *providers.Registry {
	var ps []providers.ArtProvider
	if ks.TMDB.Enabled() {
		ps = append(ps, tmdb.New(tmdb.Options{Key: ks.TMDB.Value}))
	}
	if ks.Fanart.Enabled() {
		ps = append(ps, fanart.New(fanart.Options{Key: ks.Fanart.Value, ClientKey: ks.FanartClient}))
	}
	for _, st := range ks.Statuses() {
		slog.Info("metadata provider", "name", st.Name, "enabled", st.Enabled, "key_source", st.KeySource)
	}
	return providers.NewRegistry(ps...)
}
