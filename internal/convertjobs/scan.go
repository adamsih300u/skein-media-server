package convertjobs

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// RequestScan queues a scan of the library that holds the item. Finished files
// in one burst coalesce into one scan (ADR 0082).
func (s *Service) RequestScan(ctx context.Context, item uuid.UUID) error {
	it, err := s.q.GetItem(ctx, item)
	if err != nil {
		return err
	}
	return s.q.EnqueueScan(ctx, dbq.EnqueueScanParams{LibraryID: it.LibraryID, DelaySeconds: int32(scanDelay.Seconds())})
}
