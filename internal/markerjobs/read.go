package markerjobs

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/media"
)

// Found is where a title's intro and credits are. A nil span was not found.
type Found struct {
	Intro, Credits *markers.Span
}

// ForItem returns what is known about a title. The credits end with the file,
// at durationMs. The caller checks that the user may open the title.
func (s *Service) ForItem(ctx context.Context, id uuid.UUID, durationMs int64) (Found, error) {
	m, err := s.q.GetItemMarkers(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Found{}, nil
	}
	if err != nil {
		return Found{}, err
	}
	var f Found
	if m.IntroStartMs != nil && m.IntroEndMs != nil {
		f.Intro = &markers.Span{StartMs: *m.IntroStartMs, EndMs: *m.IntroEndMs}
	}
	if m.CreditsStartMs != nil && *m.CreditsStartMs < durationMs {
		f.Credits = &markers.Span{StartMs: *m.CreditsStartMs, EndMs: durationMs}
	}
	return f, nil
}

// Job is one title that is not done.
type Job struct {
	ItemID      uuid.UUID
	Name        string
	State, Step string
	Node, Error string
}

// Summary is the admin's view of the queue.
type Summary struct {
	Queued, Running, Done, Failed int64
	Jobs                          []Job
}

// Summary lists the titles that are not done and counts every state.
func (s *Service) Summary(ctx context.Context) (Summary, error) {
	counts, err := s.q.CountMarkerJobs(ctx)
	if err != nil {
		return Summary{}, err
	}
	var out Summary
	for _, c := range counts {
		switch c.State {
		case "queued":
			out.Queued = c.N
		case "running":
			out.Running = c.N
		case "done":
			out.Done = c.N
		case "failed":
			out.Failed = c.N
		}
	}
	rows, err := s.q.ListMarkerJobs(ctx)
	if err != nil {
		return Summary{}, err
	}
	out.Jobs = make([]Job, len(rows))
	for i, r := range rows {
		out.Jobs[i] = Job{ItemID: r.ItemID, Name: name(r), State: r.State, Step: r.Step, Node: r.Node, Error: r.Error}
	}
	return out, nil
}

func name(r dbq.ListMarkerJobsRow) string {
	if r.Kind != media.Episode {
		return r.Name
	}
	code := ""
	if r.ParentIndexNumber != nil && r.IndexNumber != nil {
		code = fmt.Sprintf(" S%02dE%02d", *r.ParentIndexNumber, *r.IndexNumber)
	}
	return r.SeriesName + code + " · " + r.Name
}
