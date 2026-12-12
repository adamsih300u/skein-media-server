package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/personjobs"
	"github.com/adamsih300u/skein/internal/personsrc"
	"github.com/adamsih300u/skein/internal/providers/httpx"
	"github.com/adamsih300u/skein/internal/providers/keys"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

// newPeople returns the person lookup (ADR 0068). Without a TMDB key it has no
// source and does nothing.
func newPeople(pool *pgxpool.Pool, dataDir string, ks keys.Set) *personjobs.Service {
	svc := personjobs.New(pool, personsrc.NewStore(pool), dataDir)
	if ks.TMDB.Enabled() {
		svc.Source = tmdb.New(tmdb.Options{Key: ks.TMDB.Value})
		svc.Fetch = personjobs.NewFetch(httpx.New(httpx.Options{Name: "person-photos", Rate: 10, Burst: 5, Secrets: ks.Secrets()}))
	}
	return svc
}
