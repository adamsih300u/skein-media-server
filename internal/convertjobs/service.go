// Package convertjobs holds the conversion profiles and the queue of files
// waiting to be converted (ADR 0074). The server owns the queue and Postgres.
// Workers claim jobs through the API and never touch the database.
package convertjobs

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

var (
	// ErrNotFound means the profile, job or show does not exist.
	ErrNotFound = errors.New("not found")
	// ErrBusy means the job is running, or its title already has an open job.
	ErrBusy = errors.New("the job is running or already queued")
	// ErrDuplicate means another profile has the name.
	ErrDuplicate = errors.New("a profile with this name exists")
)

// Invalid is a profile the admin must fix. Its text says what to change.
type Invalid struct{ Msg string }

func (e Invalid) Error() string { return e.Msg }

// Service reads and changes profiles and the queue.
type Service struct{ q *dbq.Queries }

// New returns a Service.
func New(pool *pgxpool.Pool) *Service { return &Service{q: dbq.New(pool)} }

func toProfile(r dbq.ConvertProfile) convert.Profile {
	return convert.Profile{
		ID: r.ID.String(), Name: r.Name, Mode: convert.VideoMode(r.Mode), Codec: convert.Codec(r.Codec),
		CRF: int(r.Crf), VMAF: r.Vmaf, Languages: r.Languages, Output: convert.Output(r.Output),
		SoftwareOnly: r.SoftwareOnly, SourceCodecs: r.SourceCodecs,
		MaxHeight: int(r.MaxHeight), MinSavingPercent: int(r.MinSavingPercent), Audio: audioFrom(r.Audio), Schedule: scheduleFrom(r.Schedule),
		Source: convert.SourceType(r.Source), HDR: r.Hdr,
	}
}

// Profiles lists every profile by name.
func (s *Service) Profiles(ctx context.Context) ([]convert.Profile, error) {
	rows, err := s.q.ListConvertProfiles(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]convert.Profile, len(rows))
	for i, r := range rows {
		out[i] = toProfile(r)
	}
	return out, nil
}

// Profile returns one profile.
func (s *Service) Profile(ctx context.Context, id uuid.UUID) (convert.Profile, error) {
	r, err := s.q.GetConvertProfile(ctx, id)
	return toProfile(r), mapErr(err)
}

// Create validates and stores a profile. A bad profile is an Invalid.
func (s *Service) Create(ctx context.Context, p convert.Profile) (convert.Profile, error) {
	if err := p.Validate(); err != nil {
		return convert.Profile{}, Invalid{err.Error()}
	}
	r, err := s.q.CreateConvertProfile(ctx, dbq.CreateConvertProfileParams{
		Name: p.Name, Mode: string(p.Mode), Codec: string(p.Codec), Crf: int32(p.CRF), Vmaf: p.VMAF,
		Languages: languages(p), Output: string(p.Output), SoftwareOnly: p.SoftwareOnly,
		SourceCodecs: sources(p),
		MaxHeight:    int32(p.MaxHeight), MinSavingPercent: int32(p.MinSavingPercent), Audio: audioJSON(p), Schedule: scheduleJSON(p),
		Source: sourceType(p), Hdr: p.HDR,
	})
	return toProfile(r), mapErr(err)
}

// Update validates and replaces a profile.
func (s *Service) Update(ctx context.Context, id uuid.UUID, p convert.Profile) (convert.Profile, error) {
	if err := p.Validate(); err != nil {
		return convert.Profile{}, Invalid{err.Error()}
	}
	r, err := s.q.UpdateConvertProfile(ctx, dbq.UpdateConvertProfileParams{
		ID: id, Name: p.Name, Mode: string(p.Mode), Codec: string(p.Codec), Crf: int32(p.CRF), Vmaf: p.VMAF,
		Languages: languages(p), Output: string(p.Output), SoftwareOnly: p.SoftwareOnly,
		SourceCodecs: sources(p),
		MaxHeight:    int32(p.MaxHeight), MinSavingPercent: int32(p.MinSavingPercent), Audio: audioJSON(p), Schedule: scheduleJSON(p),
		Source: sourceType(p), Hdr: p.HDR,
	})
	return toProfile(r), mapErr(err)
}

// Delete removes a profile and, with it, its jobs.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteConvertProfile(ctx, id)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func languages(p convert.Profile) []string {
	if p.Languages == nil {
		return []string{}
	}
	return p.Languages
}

func sources(p convert.Profile) []string {
	if p.SourceCodecs == nil {
		return []string{}
	}
	return p.SourceCodecs
}

// sourceType stores an empty source type as Standard.
func sourceType(p convert.Profile) string {
	if p.Source == "" {
		return string(convert.Standard)
	}
	return string(p.Source)
}

func mapErr(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505":
		return ErrDuplicate
	}
	return err
}
