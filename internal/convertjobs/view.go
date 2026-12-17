package convertjobs

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// ErrView is returned for a view or action the queue does not know.
var ErrView = errors.New("unknown queue view")

// View is one slice of the queue the admin looks at (ADR 0084).
type View string

const (
	Active  View = "active"
	Waiting View = "waiting"
	Failed  View = "failed"
	Done    View = "done"
)

// states are the job states a view covers. Done also holds files that
// already matched their profile.
func (v View) states() ([]string, error) {
	switch v {
	case Active:
		return []string{"running"}, nil
	case Waiting:
		return []string{"queued"}, nil
	case Failed:
		return []string{"failed"}, nil
	case Done:
		return []string{"done", "matched"}, nil
	}
	return nil, ErrView
}

// Filter picks jobs. Group is a show id or "movies". Error is a failed
// group's key. Limit and Offset page the result.
type Filter struct {
	View          View
	Group, Error  string
	Limit, Offset int
}

// Group is a bundle of jobs that share a show or a failure cause.
type Group struct {
	Key, Label string
	Count      int
}

// Page is the answer for one filter: jobs, or groups of jobs.
type Page struct {
	Jobs   []dbq.ListConvertViewRow
	Groups []Group
	Total  int
}

// View lists jobs for an active view or an opened group, and groups for a
// waiting, failed or done view.
func (s *Service) View(ctx context.Context, f Filter) (Page, error) {
	states, err := f.View.states()
	if err != nil {
		return Page{}, err
	}
	if f.View == Active || f.Group != "" || f.Error != "" {
		return s.jobsOf(ctx, f, states)
	}
	if f.View == Failed {
		rows, err := s.q.GroupConvertByError(ctx, dbq.GroupConvertByErrorParams{MaxRows: int32(f.Limit), Skip: int32(f.Offset)})
		if err != nil {
			return Page{}, err
		}
		p := Page{Groups: make([]Group, len(rows))}
		for i, r := range rows {
			p.Groups[i], p.Total = Group{Key: r.Key, Label: r.Label, Count: int(r.N)}, int(r.Total)
		}
		return p, nil
	}
	rows, err := s.q.GroupConvertBySeries(ctx, dbq.GroupConvertBySeriesParams{States: states, MaxRows: int32(f.Limit), Skip: int32(f.Offset)})
	if err != nil {
		return Page{}, err
	}
	p := Page{Groups: make([]Group, len(rows))}
	for i, r := range rows {
		p.Groups[i], p.Total = Group{Key: r.Key, Label: r.Label, Count: int(r.N)}, int(r.Total)
	}
	return p, nil
}

func (s *Service) jobsOf(ctx context.Context, f Filter, states []string) (Page, error) {
	rows, err := s.q.ListConvertView(ctx, dbq.ListConvertViewParams{
		States: states, Grp: f.Group, Err: f.Error, MaxRows: int32(f.Limit), Skip: int32(f.Offset)})
	if err != nil {
		return Page{}, err
	}
	n, err := s.q.CountConvertView(ctx, dbq.CountConvertViewParams{States: states, Grp: f.Group, Err: f.Error})
	return Page{Jobs: rows, Total: int(n)}, err
}

// Jobs lists every job, running first. Tests use it; the pane pages through View.
func (s *Service) Jobs(ctx context.Context) ([]dbq.ListConvertViewRow, error) {
	p, err := s.jobsOf(ctx, Filter{Limit: 1000}, []string{"running", "queued", "done", "failed", "matched"})
	return p.Jobs, err
}

// RetryMany queues every failed job in the filter again, and returns how many.
func (s *Service) RetryMany(ctx context.Context, f Filter) (int64, error) {
	return s.q.RetryConvertBulk(ctx, dbq.RetryConvertBulkParams{Grp: f.Group, Err: f.Error})
}

// TopMany moves the waiting jobs of one group ahead of every other waiting
// job, and returns how many moved (ADR 0087).
func (s *Service) TopMany(ctx context.Context, group string) (int64, error) {
	if group == "" {
		return 0, ErrView
	}
	return s.q.TopConvertJobs(ctx, dbq.TopConvertJobsParams{Grp: group})
}

// RemoveMany deletes the jobs in the filter that are not running.
func (s *Service) RemoveMany(ctx context.Context, f Filter) (int64, error) {
	states, err := f.View.states()
	if err != nil {
		return 0, err
	}
	return s.q.RemoveConvertBulk(ctx, dbq.RemoveConvertBulkParams{States: states, Grp: f.Group, Err: f.Error})
}
