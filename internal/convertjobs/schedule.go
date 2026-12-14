package convertjobs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// OpenProfiles lists the profiles whose schedule lets them start work at t,
// in the server's time zone. The list is never nil, so a claim with no open
// profile hands out nothing.
func (s *Service) OpenProfiles(ctx context.Context, t time.Time) ([]uuid.UUID, error) {
	ps, err := s.Profiles(ctx)
	if err != nil {
		return nil, err
	}
	open := []uuid.UUID{}
	for _, p := range ps {
		if id, err := uuid.Parse(p.ID); err == nil && p.OpenAt(t.In(time.Local)) {
			open = append(open, id)
		}
	}
	return open, nil
}
