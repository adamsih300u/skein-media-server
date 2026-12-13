package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestLettersMatchListOrder checks that each offset points at the first
// title of its letter in the name-ordered list, that digits and symbols
// fold into #, and that a library the caller cannot see adds no letters.
func TestLettersMatchListOrder(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	movies, hidden := uuid.New(), uuid.New()
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', '{/m}'), ($2, 'Other', 'movies', '{/o}')`, movies, hidden)
	for _, n := range []string{"2001", "Alien", "Aliens", "Brazil", "Heat", "Zodiac", "(500) Days"} {
		exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, $3, $4)`,
			uuid.New(), movies, n, media.SortName(n))
	}
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, 'Xanadu', 'xanadu')`,
		uuid.New(), hidden)

	user := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: user, Name: user.String(), PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	c := db.WithScope(ctx, db.Scope{UserID: user, Libraries: []uuid.UUID{movies}})

	q := Query{LibraryID: &movies, Sort: SortName}
	got, err := s.Letters(c, q)
	if err != nil || len(got) == 0 {
		t.Fatalf("letters: %v, %v", got, err)
	}
	page, err := s.Items(c, q)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range got {
		if l.Letter == "X" {
			t.Error("a hidden library added the letter X")
		}
		first := page.Items[l.Offset].SortName
		want := "#"
		if r := first[0]; r >= 'a' && r <= 'z' {
			want = string(r - 32)
		} else if r >= 'A' && r <= 'Z' {
			want = string(r)
		}
		if want != l.Letter {
			t.Errorf("letter %s offset %d points at %q", l.Letter, l.Offset, first)
		}
		if l.Offset > 0 {
			prev := page.Items[l.Offset-1].SortName
			if prev != "" && (prev[0]|32) == (first[0]|32) && l.Letter != "#" {
				t.Errorf("letter %s offset %d is not its first title", l.Letter, l.Offset)
			}
		}
	}
	if got[0].Letter != "#" || got[0].Offset != 0 {
		t.Errorf("digits and symbols should lead: %+v", got[0])
	}
}
