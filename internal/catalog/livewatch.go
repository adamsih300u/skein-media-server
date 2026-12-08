package catalog

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// RecordLiveWatch counts Live TV toward the caller's viewing budget. A live
// stream has no position, so the server's clock is one: the caller records
// only while the viewer is fetching picture.
func (s *Store) RecordLiveWatch(ctx context.Context, channel uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		return recordWatch(ctx, q, channel, time.Now().UnixMilli())
	})
}
