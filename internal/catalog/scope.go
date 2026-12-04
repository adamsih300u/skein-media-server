package catalog

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// read runs fn as the caller in ctx, under row-level security: hidden
// libraries, their items and other users' data are invisible to it. With no
// caller in ctx it fails (db.ErrNoScope) rather than reading everything.
//
// Admin-only writes (libraries, options, scans) use s.q directly: the
// handlers check admin rights, and those paths must see every library.
func (s *Store) read(ctx context.Context, fn func(q *dbq.Queries, tx pgx.Tx) error) error {
	return db.Read(ctx, s.pool, fn)
}

func (s *Store) write(ctx context.Context, fn func(q *dbq.Queries, tx pgx.Tx) error) error {
	return db.Write(ctx, s.pool, fn)
}
