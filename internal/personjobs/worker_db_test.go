package personjobs_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/personjobs"
	"github.com/adamsih300u/skein/internal/personsrc"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

// fakeTMDB answers from fixed tables and counts calls.
type fakeTMDB struct {
	matches  map[string][]tmdb.PersonMatch
	people   map[int]tmdb.Person
	failWith error
	searches int
	fetches  int
}

func (f *fakeTMDB) SearchPerson(_ context.Context, name string) ([]tmdb.PersonMatch, error) {
	f.searches++
	return f.matches[name], f.failWith
}

func (f *fakeTMDB) Person(_ context.Context, id int, _ string) (tmdb.Person, error) {
	return f.people[id], f.failWith
}

func (f *fakeTMDB) PhotoURL(p string) string { return "https://img.test/w500" + p }

func jpegBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 6)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type env struct {
	pool *pgxpool.Pool
	svc  *personjobs.Service
	src  *fakeTMDB
	lib  uuid.UUID
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := dbtest.Fresh(t, 3)
	e := &env{pool: pool, lib: uuid.New(), src: &fakeTMDB{matches: map[string][]tmdb.PersonMatch{}, people: map[int]tmdb.Person{}}}
	if _, err := pool.Exec(context.Background(), `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'L', 'movies', ARRAY['/l'])`, e.lib); err != nil {
		t.Fatal(err)
	}
	e.svc = personjobs.New(pool, personsrc.NewStore(pool), t.TempDir())
	e.svc.Source = e.src
	photo := jpegBytes(t)
	e.svc.Fetch = func(context.Context, string) ([]byte, error) { e.src.fetches++; return photo, nil }
	return e
}

// film adds a movie whose cast is cast.
func (e *env) film(t *testing.T, name string, cast ...media.Person) {
	t.Helper()
	id := uuid.New()
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $4, $3, $3)`, id, e.lib, name, id.String()); err != nil {
		t.Fatal(err)
	}
	err := dbq.New(e.pool).UpsertFetchedMetadata(context.Background(), dbq.UpsertFetchedMetadataParams{ItemID: id, LibraryID: e.lib, Fetched: media.Metadata{Cast: cast}})
	if err != nil {
		t.Fatal(err)
	}
}

type row struct {
	state, bio, source, tmdbID string
	year                       *int32
	photo                      bool
}

func (e *env) row(t *testing.T, name string) row {
	t.Helper()
	var r row
	err := e.pool.QueryRow(context.Background(), `SELECT lookup_state, bio, bio_source_name, coalesce(tmdb_id, ''), birth_year,
		EXISTS (SELECT 1 FROM person_images WHERE person_id = people.id) FROM people WHERE name = $1`, name).
		Scan(&r.state, &r.bio, &r.source, &r.tmdbID, &r.year, &r.photo)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCastIDReachesPeopleAndFirstIDStays(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Ada", TMDBID: "7"}, media.Person{Name: "Bo"})
	e.film(t, "B", media.Person{Name: "Ada", TMDBID: "9"}, media.Person{Name: "Bo", TMDBID: "3"})
	if got := e.row(t, "Ada").tmdbID; got != "7" {
		t.Errorf("Ada tmdb_id = %q, want the first id, 7", got)
	}
	if got := e.row(t, "Bo").tmdbID; got != "3" {
		t.Errorf("Bo tmdb_id = %q, want 3 (filled when a later cast has it)", got)
	}
}

func TestLookupFillsBioYearAndPhoto(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Ada", TMDBID: "7"}, media.Person{Name: "Nobody Known"})
	e.film(t, "B", media.Person{Name: "Ada"}, media.Person{Name: "Nobody Known"})
	e.src.people[7] = tmdb.Person{ID: 7, Name: "Ada", Bio: " An actor. ", Birthday: "1970-03-01", Profile: "/ada.jpg"}
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		if !e.svc.Step(ctx) {
			t.Fatalf("step %d took no one", i)
		}
	}
	ada := e.row(t, "Ada")
	if ada.state != "done" || ada.bio != "An actor." || ada.source != "TMDB" || ada.year == nil || *ada.year != 1970 || !ada.photo {
		t.Errorf("Ada = %+v", ada)
	}
	if e.src.searches != 1 { // the stored id needs no search; only the unknown name searches
		t.Errorf("searches = %d, want 1", e.src.searches)
	}
	if got := e.row(t, "Nobody Known").state; got != "none" {
		t.Errorf("unmatched person state = %q, want none", got)
	}
	if _, err := e.svc.Photo(ctx, personID(t, e, "Ada")); err != nil {
		t.Errorf("photo not served: %v", err)
	}
	if e.svc.Step(ctx) {
		t.Error("queue should be empty")
	}
}

func personID(t *testing.T, e *env, name string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM people WHERE name = $1`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestNameSearchNeedsAnExactName(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Sam Rowe"})
	e.film(t, "B", media.Person{Name: "Sam Rowe"})
	e.src.matches["Sam Rowe"] = []tmdb.PersonMatch{{ID: 1, Name: "Samuel Rowe"}, {ID: 2, Name: "sam rowe"}}
	e.src.people[2] = tmdb.Person{ID: 2, Bio: "Right one."}
	e.svc.Step(context.Background())
	if r := e.row(t, "Sam Rowe"); r.tmdbID != "2" || r.bio != "Right one." {
		t.Errorf("row = %+v, want id 2", r)
	}
}

func TestLockedBioAndPhotoStay(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Ada", TMDBID: "7"})
	e.film(t, "B", media.Person{Name: "Ada"})
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `UPDATE people SET bio = 'Mine', bio_locked = true, bio_source_name = 'Skein admin' WHERE name = 'Ada'`); err != nil {
		t.Fatal(err)
	}
	id := personID(t, e, "Ada")
	if _, err := e.pool.Exec(ctx, `INSERT INTO person_images (person_id, kind, idx, source, location, path, locked) VALUES ($1, 'primary', 0, 'local', 'central', '/mine.jpg', true)`, id); err != nil {
		t.Fatal(err)
	}
	e.src.people[7] = tmdb.Person{ID: 7, Bio: "Theirs", Profile: "/ada.jpg"}
	e.svc.Step(ctx)
	r := e.row(t, "Ada")
	if r.bio != "Mine" || r.source != "Skein admin" || r.state != "done" {
		t.Errorf("locked bio changed: %+v", r)
	}
	if e.src.fetches != 0 {
		t.Error("a locked photo was fetched again")
	}
}

func TestFailureLeavesThePersonPendingUntilTheLeaseEnds(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Ada", TMDBID: "7"})
	e.film(t, "B", media.Person{Name: "Ada"})
	e.src.failWith = errors.New("network down")
	ctx := context.Background()
	if !e.svc.Step(ctx) {
		t.Fatal("step took no one")
	}
	if got := e.row(t, "Ada").state; got != "pending" {
		t.Errorf("state = %q, want pending", got)
	}
	if e.svc.Step(ctx) {
		t.Error("a leased person came back at once")
	}
	if _, err := e.pool.Exec(ctx, `UPDATE people SET looked_up_at = now() - interval '11 minutes'`); err != nil {
		t.Fatal(err)
	}
	e.src.failWith = nil
	e.src.people[7] = tmdb.Person{ID: 7, Bio: "Back."}
	if !e.svc.Step(ctx) || e.row(t, "Ada").bio != "Back." {
		t.Error("the person was not retried after the lease")
	}
}

func TestScopePopularSkipsSingleCredits(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Solo", TMDBID: "5"})
	e.src.people[5] = tmdb.Person{ID: 5, Bio: "Once."}
	ctx := context.Background()
	if e.svc.Step(ctx) {
		t.Fatal("a person with one credit was taken in the popular scope")
	}
	if err := personsrc.NewStore(e.pool).Set(ctx, personsrc.Settings{Enabled: map[personsrc.Source]bool{personsrc.TMDB: true}, Scope: personsrc.Everyone}); err != nil {
		t.Fatal(err)
	}
	if !e.svc.Step(ctx) || e.row(t, "Solo").bio != "Once." {
		t.Error("the everyone scope did not take the person")
	}
}

func TestStoredPhotoFileIsWritten(t *testing.T) {
	e := newEnv(t)
	e.film(t, "A", media.Person{Name: "Ada", TMDBID: "7"})
	e.film(t, "B", media.Person{Name: "Ada"})
	e.src.people[7] = tmdb.Person{ID: 7, Profile: "/ada.jpg"}
	e.svc.Step(context.Background())
	ph, err := e.svc.Photo(context.Background(), personID(t, e, "Ada"))
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(ph.Path); err != nil || st.Size() == 0 {
		t.Errorf("photo file: %v", err)
	}
}
