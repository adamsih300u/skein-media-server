// Package personjobs fills people with a photo, a bio and a birth year from
// TMDB (ADR 0068). The server owns the queue, Postgres and the photo files.
package personjobs

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/personsrc"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

// lease is how long a claimed person stays out of the queue. A crash or a
// network error leaves the person pending, and the lease then runs out.
const lease = 10 * time.Minute

// Source is the part of TMDB the job calls.
type Source interface {
	SearchPerson(ctx context.Context, name string) ([]tmdb.PersonMatch, error)
	Person(ctx context.Context, id int, lang string) (tmdb.Person, error)
	PhotoURL(profilePath string) string
}

// Service looks people up and serves their photos.
type Service struct {
	pool     *pgxpool.Pool
	settings *personsrc.Store
	dir      string
	// Source is TMDB; nil means the job does nothing.
	Source Source
	// Fetch downloads a photo. Tests replace it.
	Fetch func(ctx context.Context, url string) ([]byte, error)
}

// New returns a Service that keeps photos under dataDir.
func New(pool *pgxpool.Pool, settings *personsrc.Store, dataDir string) *Service {
	return &Service{pool: pool, settings: settings, dir: filepath.Join(dataDir, "metadata", "people")}
}

// person is the row a lookup works on.
type person struct {
	id        uuid.UUID
	name      string
	tmdbID    string
	bio       string
	bioLocked bool
	hasYear   bool
}

// claim takes the person with the most credits who is still pending, or
// returns false when none is due.
func (s *Service) claim(ctx context.Context, everyone bool) (person, bool, error) {
	var p person
	err := s.pool.QueryRow(ctx, `
		UPDATE people SET looked_up_at = now() WHERE id = (
			SELECT p.id FROM people p
			LEFT JOIN (SELECT person_id, count(*) AS n FROM item_credits GROUP BY person_id) c ON c.person_id = p.id
			WHERE p.lookup_state = 'pending'
			  AND (p.looked_up_at IS NULL OR p.looked_up_at < now() - $2::interval)
			  AND ($1 OR coalesce(c.n, 0) >= 2)
			ORDER BY coalesce(c.n, 0) DESC, p.created_at
			LIMIT 1 FOR UPDATE OF p SKIP LOCKED)
		RETURNING id, name, coalesce(tmdb_id, ''), bio, bio_locked, birth_year IS NOT NULL`,
		everyone, lease.String()).Scan(&p.id, &p.name, &p.tmdbID, &p.bio, &p.bioLocked, &p.hasYear)
	if errors.Is(err, pgx.ErrNoRows) {
		return person{}, false, nil
	}
	return p, err == nil, err
}

// Photo is a stored person photo.
type Photo struct {
	Path string
	Mod  time.Time
}

// ErrNoPhoto means the person has no photo.
var ErrNoPhoto = errors.New("no photo")

// Photo returns the person's primary photo.
func (s *Service) Photo(ctx context.Context, id uuid.UUID) (Photo, error) {
	var path string
	err := s.pool.QueryRow(ctx, `SELECT path FROM person_images WHERE person_id = $1 AND kind = 'primary' AND idx = 0`, id).Scan(&path)
	if errors.Is(err, pgx.ErrNoRows) {
		return Photo{}, ErrNoPhoto
	}
	if err != nil {
		return Photo{}, err
	}
	st, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Photo{}, ErrNoPhoto
	}
	return Photo{Path: path, Mod: st.ModTime()}, err
}

// Serve writes the photo, or 404 when there is none.
func (s *Service) Serve(w http.ResponseWriter, r *http.Request, id uuid.UUID, tagged bool) {
	ph, err := s.Photo(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(ph.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	if tagged {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, "", ph.Mod, f)
}
