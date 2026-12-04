package catalog

import (
	"context"

	"github.com/google/uuid"
)

// Names returns the names of the given items, for labelling a page of
// episodes with their series and season without a query per row.
func (s *Store) Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.ItemNames(ctx, ids)
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out, err
}
