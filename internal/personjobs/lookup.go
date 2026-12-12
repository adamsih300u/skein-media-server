package personjobs

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/providers/httpx"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

const lang = "en-US"

// outcome is how a lookup ended.
type outcome int

const (
	found   outcome = iota // TMDB knows the person
	unknown                // TMDB has no match; the person leaves the queue
	retry                  // the call failed; the person stays pending
)

// look asks TMDB about one person and saves what it returns.
func (s *Service) look(ctx context.Context, p person) (outcome, error) {
	id, err := s.resolve(ctx, p)
	if err != nil {
		return failure(err)
	}
	if id == 0 {
		return unknown, s.mark(ctx, p, "none")
	}
	t, err := s.Source.Person(ctx, id, lang)
	if err != nil {
		return failure(err)
	}
	if err := s.save(ctx, p, id, t); err != nil {
		return retry, err
	}
	if t.Profile != "" {
		if err := s.savePhoto(ctx, p, s.Source.PhotoURL(t.Profile)); err != nil {
			return retry, fmt.Errorf("photo of %s: %w", p.name, err)
		}
	}
	return found, nil
}

// failure turns an error into an outcome. A 404 means TMDB has no such person.
func failure(err error) (outcome, error) {
	var se *httpx.StatusError
	if errors.As(err, &se) && se.Code == 404 {
		return unknown, nil
	}
	return retry, err
}

// resolve returns the TMDB id: the stored one, or the top search result whose
// name matches exactly. It returns 0 when there is none.
func (s *Service) resolve(ctx context.Context, p person) (int, error) {
	if n, err := strconv.Atoi(p.tmdbID); err == nil && n > 0 {
		return n, nil
	}
	hits, err := s.Source.SearchPerson(ctx, p.name)
	if err != nil {
		return 0, err
	}
	for _, h := range hits {
		if strings.EqualFold(strings.TrimSpace(h.Name), strings.TrimSpace(p.name)) {
			return h.ID, nil
		}
	}
	return 0, nil
}

// save writes the bio and birth year. A locked bio stays as the admin wrote it.
func (s *Service) save(ctx context.Context, p person, id int, t tmdb.Person) error {
	bio := strings.TrimSpace(t.Bio)
	setBio := bio != "" && !p.bioLocked
	year := t.BirthYear()
	url := "https://www.themoviedb.org/person/" + strconv.Itoa(id)
	_, err := s.pool.Exec(ctx, `UPDATE people SET
		tmdb_id = $2,
		bio = CASE WHEN $3 THEN $4 ELSE bio END,
		bio_source_name = CASE WHEN $3 THEN 'TMDB' ELSE bio_source_name END,
		bio_source_url = CASE WHEN $3 THEN $5 ELSE bio_source_url END,
		bio_licence = CASE WHEN $3 THEN '' ELSE bio_licence END,
		birth_year = CASE WHEN birth_year IS NULL AND $6 > 0 THEN $6 ELSE birth_year END,
		lookup_state = 'done', looked_up_at = now()
		WHERE id = $1`, p.id, strconv.Itoa(id), setBio, bio, url, year)
	return err
}

func (s *Service) mark(ctx context.Context, p person, state string) error {
	_, err := s.pool.Exec(ctx, `UPDATE people SET lookup_state = $2, looked_up_at = now() WHERE id = $1`, p.id, state)
	return err
}
