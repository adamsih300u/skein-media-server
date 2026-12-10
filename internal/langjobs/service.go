package langjobs

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
)

// ErrNotFound means there is no such job, or it is not in a state that allows
// the action.
var ErrNotFound = errors.New("no such title in the language filter")

// Service reads and changes the language filter. It runs as the owning role:
// callers check that the user may do what they ask.
type Service struct {
	q *dbq.Queries
	// Engine hears the titles (ADR 0049); nil when there is none. Set it
	// before the worker starts.
	Engine hear.Engine
}

// New returns a Service. The engine may be nil.
func New(pool *pgxpool.Pool, engine hear.Engine) *Service {
	return &Service{q: dbq.New(pool), Engine: engine}
}

// SpeechReady says whether an engine can hear a title now.
func (s *Service) SpeechReady(ctx context.Context) bool {
	return s.Engine != nil && s.Engine.Ready(ctx)
}

// SpeechConnected says whether any engine exists, busy or free. Titles queue
// while it is busy; only a missing engine needs the admin.
func (s *Service) SpeechConnected(ctx context.Context) bool {
	if p, ok := s.Engine.(hear.Presence); ok {
		return p.Present(ctx)
	}
	return s.SpeechReady(ctx)
}

// Mark says what the filter does for one user and title.
type Mark string

// The marks. Off means the user is not filtered.
const (
	Off         Mark = ""
	Filtered    Mark = "filtered"
	NotFiltered Mark = "notFiltered"
)

// Playback is what to apply when user plays a movie or episode.
type Playback struct {
	Mark Mark
	// AudioFilter silences the mutes; "" when there is nothing to silence.
	AudioFilter string
}

// ForPlayback decides how user hears item. A title that is not analysed, or
// whose file changed since, is NotFiltered. A nil Service filters nobody.
func (s *Service) ForPlayback(ctx context.Context, user, item uuid.UUID) (Playback, error) {
	return s.ForPlaybackAs(ctx, user, item, nil)
}

// ForPlaybackAs is ForPlayback with the person's choice for this playback.
// want false plays the title unfiltered; nil or true follows the account
// setting, so a person whose filter is off stays unfiltered.
func (s *Service) ForPlaybackAs(ctx context.Context, user, item uuid.UUID, want *bool) (Playback, error) {
	if s == nil {
		return Playback{}, nil
	}
	on, err := s.q.UserLanguageFilter(ctx, user)
	if err != nil || !on {
		return Playback{}, err
	}
	if want != nil && !*want {
		return Playback{Mark: NotFiltered}, nil
	}
	mutes, err := s.Mutes(ctx, item)
	if errors.Is(err, ErrNotFound) {
		return Playback{Mark: NotFiltered}, nil
	}
	if err != nil {
		return Playback{}, err
	}
	return Playback{Mark: Filtered, AudioFilter: langfilter.AudioFilter(langfilter.Spans(mutes.Mutes))}, nil
}

// Analysis is one analysed title: its mutes and its subtitle lines.
type Analysis struct {
	Mutes []langfilter.Mute
	Lines []langfilter.Line
	// Delay is the subtitle delay already applied to Lines and the mutes.
	Delay time.Duration
}

// Mutes works out the mutes of an analysed title from the current word list.
func (s *Service) Mutes(ctx context.Context, item uuid.UUID) (Analysis, error) {
	job, heard, lines, err := s.analysed(ctx, item)
	if err != nil {
		return Analysis{}, err
	}
	set, err := s.Settings(ctx)
	if err != nil {
		return Analysis{}, err
	}
	delay, err := s.Delay(ctx, item)
	if err != nil {
		return Analysis{}, err
	}
	lines = langfilter.Shift(lines, delay)
	review := langfilter.Review{Unmuted: job.Unmuted, MutedLines: job.MutedLines}
	return Analysis{Mutes: langfilter.Mutes(set.matcher(), heard, lines, review), Lines: lines, Delay: delay}, nil
}

func (s *Service) analysed(ctx context.Context, item uuid.UUID) (dbq.GetLanguageJobRow, []langfilter.Heard, []langfilter.Line, error) {
	job, err := s.q.GetLanguageJob(ctx, item)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (job.State != "done" || job.SourceSize != job.SizeNow)) {
		return job, nil, nil, ErrNotFound
	}
	if err != nil {
		return job, nil, nil, err
	}
	var heard []langfilter.Heard
	var lines []langfilter.Line
	err = errors.Join(json.Unmarshal(job.Heard, &heard), json.Unmarshal(job.Lines, &lines))
	return job, heard, lines, err
}

// Change is one review action on a title.
type Change struct {
	StartMs int64
	Muted   bool
	// Line mutes or releases a whole subtitle line the filter did not pick.
	Line bool
}

// Apply records a review action.
func (s *Service) Apply(ctx context.Context, item uuid.UUID, c Change) error {
	job, err := s.q.GetLanguageJob(ctx, item)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	unmuted := toggle(job.Unmuted, c.StartMs, !c.Muted)
	lines := job.MutedLines
	if c.Line {
		lines = toggle(lines, c.StartMs, c.Muted)
	}
	n, err := s.q.SetLanguageReview(ctx, dbq.SetLanguageReviewParams{ItemID: item, Unmuted: unmuted, MutedLines: lines})
	return one(n, err)
}

func toggle(set []int64, v int64, in bool) []int64 {
	set = slices.DeleteFunc(slices.Clone(set), func(x int64) bool { return x == v })
	if in {
		set = append(set, v)
	}
	if set == nil {
		set = []int64{}
	}
	return set
}

// Queue adds a movie, an episode, or every episode of a season or series.
func (s *Service) Queue(ctx context.Context, item uuid.UUID) (int64, error) {
	return s.q.QueueLanguageJobs(ctx, item)
}

// Jobs lists every title, the running one first.
func (s *Service) Jobs(ctx context.Context) ([]dbq.ListLanguageJobsRow, error) {
	return s.q.ListLanguageJobs(ctx)
}

// MoveFirst makes a waiting title the next one.
func (s *Service) MoveFirst(ctx context.Context, item uuid.UUID) error {
	return one(s.q.MoveLanguageJobFirst(ctx, item))
}

// Restart queues a title to be analysed again.
func (s *Service) Restart(ctx context.Context, item uuid.UUID) error {
	return one(s.q.RestartLanguageJob(ctx, item))
}

// Remove drops a title and its analysis. A running one stops.
func (s *Service) Remove(ctx context.Context, item uuid.UUID) error {
	return one(s.q.DeleteLanguageJob(ctx, item))
}

func one(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// BlankSubtitles blanks the listed words in a subtitle track for user, and
// says whether it did. It changes nothing for a user who is not filtered.
func (s *Service) BlankSubtitles(ctx context.Context, user uuid.UUID, track []byte) ([]byte, bool, error) {
	if s == nil {
		return track, false, nil
	}
	on, err := s.q.UserLanguageFilter(ctx, user)
	if err != nil || !on {
		return track, false, err
	}
	set, err := s.Settings(ctx)
	if err != nil {
		return nil, false, err
	}
	return langfilter.Blank(set.matcher(), track), true, nil
}
