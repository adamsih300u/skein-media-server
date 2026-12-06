package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/netguard"
)

// maxPersonalStations bounds how many stations one user keeps.
const maxPersonalStations = 100

// Station is an internet radio station as one viewer sees it.
type Station = dbq.GetStationRow

// StationInput is what a client supplies for a station.
type StationInput struct {
	Name, StreamURL, Homepage string
	Tags                      []string // shared stations only
}

func (in StationInput) clean() (StationInput, error) {
	in.Name, in.Homepage = strings.TrimSpace(in.Name), strings.TrimSpace(in.Homepage)
	in.StreamURL = strings.TrimSpace(in.StreamURL)
	if in.Name == "" || len(in.Name) > 200 {
		return in, fmt.Errorf("%w: a name of 1 to 200 characters is required", ErrInvalid)
	}
	if err := netguard.ValidateURL(in.StreamURL); err != nil {
		return in, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if in.Homepage != "" {
		if err := netguard.ValidateURL(in.Homepage); err != nil {
			return in, fmt.Errorf("%w: homepage: %v", ErrInvalid, err)
		}
	}
	in.Tags = normalizeTags(in.Tags)
	return in, nil
}

// Stations lists the stations the caller may use: their own, and the shared
// ones their tag rules allow.
func (s *Store) Stations(ctx context.Context) ([]Station, error) {
	var out []Station
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.ListStations(ctx)
		for _, r := range rows {
			out = append(out, Station(r))
		}
		return err
	})
	return out, err
}

// Station returns one station the caller may use.
func (s *Store) Station(ctx context.Context, id uuid.UUID) (Station, error) {
	var out Station
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		out, err = q.GetStation(ctx, id)
		return err
	})
	return out, notFound(err)
}

// CreateStation adds a personal station for the caller.
func (s *Store) CreateStation(ctx context.Context, in StationInput) (Station, error) {
	in, err := in.clean()
	if err != nil {
		return Station{}, err
	}
	var out Station
	err = s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if n, err := q.CountMyStations(ctx); err != nil {
			return err
		} else if n >= maxPersonalStations {
			return fmt.Errorf("%w: at most %d personal stations", ErrInvalid, maxPersonalStations)
		}
		id, err := q.CreateStation(ctx, dbq.CreateStationParams{Name: in.Name, StreamUrl: in.StreamURL, Homepage: in.Homepage})
		if err != nil {
			return err
		}
		out, err = q.GetStation(ctx, id)
		return err
	})
	return out, err
}

// UpdateStation changes one of the caller's own stations.
func (s *Store) UpdateStation(ctx context.Context, id uuid.UUID, in StationInput) (Station, error) {
	in, err := in.clean()
	if err != nil {
		return Station{}, err
	}
	var out Station
	err = s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		n, err := q.UpdateStation(ctx, dbq.UpdateStationParams{ID: id, Name: in.Name, StreamUrl: in.StreamURL, Homepage: in.Homepage})
		if err == nil && n == 0 {
			err = pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		out, err = q.GetStation(ctx, id)
		return err
	})
	return out, notFound(err)
}

// DeleteStation removes one of the caller's own stations.
func (s *Store) DeleteStation(ctx context.Context, id uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		n, err := q.DeleteStation(ctx, id)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}

// CreateSharedStation adds a station every user can see (subject to tags).
// The caller must have checked that the user is an admin.
func (s *Store) CreateSharedStation(ctx context.Context, in StationInput) (uuid.UUID, error) {
	in, err := in.clean()
	if err != nil {
		return uuid.Nil, err
	}
	return s.q.CreateSharedStation(ctx, dbq.CreateSharedStationParams{
		Name: in.Name, StreamUrl: in.StreamURL, Homepage: in.Homepage, Tags: in.Tags,
	})
}

// UpdateSharedStation changes a shared station. Admin only, like create.
func (s *Store) UpdateSharedStation(ctx context.Context, id uuid.UUID, in StationInput) error {
	in, err := in.clean()
	if err != nil {
		return err
	}
	n, err := s.q.UpdateSharedStation(ctx, dbq.UpdateSharedStationParams{
		ID: id, Name: in.Name, StreamUrl: in.StreamURL, Homepage: in.Homepage, Tags: in.Tags,
	})
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}

// DeleteSharedStation removes a shared station. Admin only.
func (s *Store) DeleteSharedStation(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteSharedStation(ctx, id)
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}
