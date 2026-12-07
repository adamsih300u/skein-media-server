package netpolicy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/httpserver"
)

const valueName = "network"

// Policy keeps the settings in server_values and applies them to requests.
// A nil Policy limits nothing.
type Policy struct {
	q       *dbq.Queries
	proxies httpserver.TrustedProxies
}

// New returns a Policy over pool, believing the given proxies.
func New(pool *pgxpool.Pool, proxies httpserver.TrustedProxies) *Policy {
	return &Policy{q: dbq.New(pool), proxies: proxies}
}

// Get returns the saved settings, or the defaults.
func (p *Policy) Get(ctx context.Context) (Settings, error) {
	raw, err := p.q.GetServerValue(ctx, valueName)
	if errors.Is(err, pgx.ErrNoRows) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if json.Unmarshal([]byte(raw), &s) != nil {
		return Defaults(), nil
	}
	if s, err = s.Normalize(); err != nil {
		return Defaults(), nil
	}
	return s, nil
}

// Set validates and saves the settings.
func (p *Policy) Set(ctx context.Context, s Settings) error {
	s, err := s.Normalize()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return p.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: valueName, Value: string(raw)})
}

// Seen is how the server sees the caller of one request.
type Seen struct {
	Address        string
	Local          bool
	UntrustedProxy bool // a forwarding header came from a proxy not listed as trusted
}

// See describes r's caller under s.
func (p *Policy) See(r *http.Request, s Settings) Seen {
	addr := p.proxies.ClientIP(r)
	return Seen{
		Address: addr, Local: s.IsLocal(addr),
		UntrustedProxy: r.Header.Get("X-Forwarded-For") != "" && !p.proxies.TrustsPeer(r),
	}
}

// Limit is the most bits per second a stream answering r may use, 0 for no
// limit.
func (p *Policy) Limit(ctx context.Context, r *http.Request) (int64, error) {
	if p == nil || r == nil {
		return 0, nil
	}
	s, err := p.Get(ctx)
	if err != nil || s.RemoteMaxKbps == 0 || p.See(r, s).Local {
		return 0, err
	}
	return int64(s.RemoteMaxKbps) * 1000, nil
}
