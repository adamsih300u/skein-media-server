// Package keys resolves metadata provider API keys. Skein ships its own
// project keys, injected at build time with -ldflags -X from build secrets
// that never enter git; an admin's environment variables override them.
// Key values are never logged or returned by the API: only their Source.
package keys

import "os"

// Built-in project keys. Set at build time:
//
//	-X github.com/adamsih300u/skein/internal/providers/keys.builtinTMDB=...
//	-X github.com/adamsih300u/skein/internal/providers/keys.builtinFanart=...
var (
	builtinTMDB   string
	builtinFanart string
)

// Source says where a key came from.
type Source string

const (
	SourceEnv     Source = "env"
	SourceBuiltin Source = "builtin"
	SourceNone    Source = "none"
)

// Key is one provider key and where it came from.
type Key struct {
	Value  string
	Source Source
}

// Enabled reports whether a key is present.
func (k Key) Enabled() bool { return k.Value != "" }

// Resolve picks the env value, then the built-in one, else none.
func Resolve(envValue, builtin string) Key {
	switch {
	case envValue != "":
		return Key{Value: envValue, Source: SourceEnv}
	case builtin != "":
		return Key{Value: builtin, Source: SourceBuiltin}
	}
	return Key{Source: SourceNone}
}

// Set is every provider key the process uses.
type Set struct {
	TMDB         Key
	Fanart       Key
	FanartClient string // optional fanart.tv personal key
}

// Env names, documented in .env.example.
const (
	EnvTMDB         = "SKEIN_TMDB_API_KEY"
	EnvFanart       = "SKEIN_FANART_API_KEY"
	EnvFanartClient = "SKEIN_FANART_CLIENT_KEY"
)

// Load resolves keys from getenv (os.Getenv when nil) and the built-ins.
func Load(getenv func(string) string) Set {
	if getenv == nil {
		getenv = os.Getenv
	}
	return Set{
		TMDB:         Resolve(getenv(EnvTMDB), builtinTMDB),
		Fanart:       Resolve(getenv(EnvFanart), builtinFanart),
		FanartClient: getenv(EnvFanartClient),
	}
}

// Secrets lists every key value, for log and error redaction.
func (s Set) Secrets() []string {
	var out []string
	for _, v := range []string{s.TMDB.Value, s.Fanart.Value, s.FanartClient} {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Status is what the API may show about one provider.
type Status struct {
	Name        string
	Enabled     bool
	KeySource   Source
	PersonalKey *bool // fanart.tv only
}

// Statuses reports each provider without revealing a key.
func (s Set) Statuses() []Status {
	personal := s.FanartClient != ""
	return []Status{
		{Name: "tmdb", Enabled: s.TMDB.Enabled(), KeySource: s.TMDB.Source},
		{Name: "fanarttv", Enabled: s.Fanart.Enabled(), KeySource: s.Fanart.Source, PersonalKey: &personal},
	}
}
