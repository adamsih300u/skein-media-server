package convertjobs

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Queue adds every movie and episode under ids (a movie, a season or a show)
// to the profile's queue. It returns how many files it added and how many it
// skipped because their video codec is not in the profile's source list.
func (s *Service) Queue(ctx context.Context, profile uuid.UUID, ids []uuid.UUID) (added, skipped int64, err error) {
	if _, err := s.Profile(ctx, profile); err != nil {
		return 0, 0, err
	}
	r, err := s.q.QueueConvertItems(ctx, dbq.QueueConvertItemsParams{ProfileID: profile, Ids: ids})
	return r.Queued, r.Skipped, err
}

// Counts returns the jobs per state and the bytes finished jobs freed.
func (s *Service) Counts(ctx context.Context) (map[string]int, int64, error) {
	rows, err := s.q.CountConvertJobs(ctx)
	if err != nil {
		return nil, 0, err
	}
	counts, saved := map[string]int{}, int64(0)
	for _, r := range rows {
		counts[r.State] = int(r.N)
		saved += r.Saved
	}
	return counts, saved, nil
}

// Paused reports whether workers are barred from taking new jobs.
func (s *Service) Paused(ctx context.Context) (bool, error) {
	return s.q.GetConvertPaused(ctx)
}

// SetPaused stops or resumes new jobs. A running job finishes either way.
func (s *Service) SetPaused(ctx context.Context, paused bool) error {
	return s.q.SetConvertPaused(ctx, paused)
}

// Remove deletes a job that is not running. A running job is ErrBusy: its
// machine is writing a file.
func (s *Service) Remove(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.RemoveConvertJob(ctx, id)
	if err != nil || n > 0 {
		return err
	}
	if _, err := s.q.GetConvertJobState(ctx, id); err != nil {
		return mapErr(err)
	}
	return ErrBusy
}

// Retry queues a failed job again. It is ErrBusy when the job has not failed
// or its title has another open job.
func (s *Service) Retry(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.RetryConvertJob(ctx, id)
	if err != nil || n > 0 {
		return err
	}
	if _, err := s.q.GetConvertJobState(ctx, id); err != nil {
		return mapErr(err)
	}
	return ErrBusy
}

// Top moves a waiting job ahead of every other waiting job, so workers take
// it next (ADR 0087). It is ErrBusy when the job is not waiting.
func (s *Service) Top(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.TopConvertJobs(ctx, dbq.TopConvertJobsParams{One: id.String()})
	if err != nil || n > 0 {
		return err
	}
	if _, err := s.q.GetConvertJobState(ctx, id); err != nil {
		return mapErr(err)
	}
	return ErrBusy
}

// ClearFinished drops done, failed and matched jobs from the list.
func (s *Service) ClearFinished(ctx context.Context) error {
	_, err := s.q.ClearConvertFinished(ctx)
	return err
}

// Auto returns the profile a show queues new episodes under.
func (s *Service) Auto(ctx context.Context, series uuid.UUID) (uuid.UUID, error) {
	id, err := s.q.GetConvertAuto(ctx, series)
	return id, mapErr(err)
}

// SetAuto turns on auto-queue for a show.
func (s *Service) SetAuto(ctx context.Context, series, profile uuid.UUID) error {
	if _, err := s.Profile(ctx, profile); err != nil {
		return err
	}
	return s.q.SetConvertAuto(ctx, dbq.SetConvertAutoParams{SeriesID: series, ProfileID: profile})
}

// ClearAuto turns it off.
func (s *Service) ClearAuto(ctx context.Context, series uuid.UUID) error {
	return s.q.ClearConvertAuto(ctx, series)
}
