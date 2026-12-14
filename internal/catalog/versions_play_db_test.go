package catalog

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// TestVersionPlayback covers ADR 0080 playback: any version id lists the whole
// title with the lead first, every file carries the lead's resume point, and
// progress reported against a version lands on the lead.
func TestVersionPlayback(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := context.Background()
	s := NewStore(pool)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	library, show := uuid.New(), uuid.New()
	ids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'TV', 'shows', '{/tv}')`, library)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', 's', 'Show', 'show')`, show, library)
	at := time.Now().Add(-3 * time.Hour)
	for i, id := range ids {
		path := "/tv/one." + string(rune('a'+i)) + ".mkv"
		exec(`INSERT INTO items (id, library_id, series_id, kind, key, name, sort_name, parent_index_number, index_number, path, container, duration_ms, size_bytes, date_added)
			VALUES ($1, $2, $3, 'episode', $4, 'One', 'one', 1, 1, $4, 'mkv', 3600000, $6, $5)`,
			id, library, show, path, at.Add(time.Duration(i)*time.Hour), int64(1000-i*100))
	}
	alice := uuid.New()
	if _, err := dbq.New(pool).CreateUser(ctx, dbq.CreateUserParams{ID: alice, Name: "alice", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	exec(`SELECT skein_group_versions($1)`, library)

	mine := db.WithScope(ctx, db.Scope{UserID: alice, Libraries: []uuid.UUID{library}})
	if _, err := s.ReportProgress(mine, ids[2], 600_000); err != nil { // a version, not the lead
		t.Fatal(err)
	}
	var onLead, onVersion int
	row := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE item_id = $1), count(*) FILTER (WHERE item_id <> $1) FROM user_item_data`, ids[0])
	if err := row.Scan(&onLead, &onVersion); err != nil || onLead != 1 || onVersion != 0 {
		t.Fatalf("progress rows: lead %d, versions %d, err %v", onLead, onVersion, err)
	}

	for _, from := range ids { // every member lists the same title
		files, err := s.Versions(mine, from)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 3 || files[0].ID != ids[0] {
			t.Fatalf("from %v: %d files, lead first? %v", from, len(files), files[0].ID == ids[0])
		}
		for _, f := range files {
			if f.ResumeMs != 600_000 {
				t.Fatalf("file %v resumes at %d, want 600000", f.ID, f.ResumeMs)
			}
		}
	}

	// Other writes through a version id land on the lead too.
	if _, err := s.SetFavorite(mine, ids[1], true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetPlayed(mine, ids[2], true); err != nil {
		t.Fatal(err)
	}
	var fav, played, rows int
	row = pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE is_favorite AND item_id = $1), count(*) FILTER (WHERE played AND item_id = $1), count(*) FROM user_item_data`, ids[0])
	if err := row.Scan(&fav, &played, &rows); err != nil || fav != 1 || played != 1 || rows != 1 {
		t.Fatalf("lead favorite %d, played %d, rows %d, err %v", fav, played, rows, err)
	}
}
