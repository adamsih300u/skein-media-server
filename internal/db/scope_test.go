package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func testPool(t *testing.T, conns int32) *pgxpool.Pool { return dbtest.Fresh(t, conns) }

type fixture struct {
	movies, shows    uuid.UUID // libraries
	movie, episode   uuid.UUID // one item in each
	series           uuid.UUID
	alice, bob       uuid.UUID
	aliceCtx, bobCtx context.Context
}

// seed inserts two libraries with one item each, as the owning role (the
// scanner's path), plus two users: alice sees Movies only, bob sees all.
func seed(t *testing.T, pool *pgxpool.Pool) fixture {
	t.Helper()
	ctx := context.Background()
	f := fixture{
		movies: uuid.New(), shows: uuid.New(), movie: uuid.New(), episode: uuid.New(),
		series: uuid.New(), alice: uuid.New(), bob: uuid.New(),
	}
	q := dbq.New(pool)
	for _, u := range []uuid.UUID{f.alice, f.bob} {
		if _, err := q.CreateUser(ctx, dbq.CreateUserParams{ID: u, Name: u.String(), PasswordHash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	exec := func(sql string, args ...any) {
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'M', 'movies', '{/m}'), ($2, 'S', 'shows', '{/s}')`, f.movies, f.shows)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'movie', $1::uuid::text, 'Heat', 'heat')`, f.movie, f.movies)
	exec(`INSERT INTO items (id, library_id, kind, key, name, sort_name) VALUES ($1, $2, 'series', $1::uuid::text, 'Wire', 'wire')`, f.series, f.shows)
	exec(`INSERT INTO items (id, library_id, parent_id, series_id, kind, key, name, sort_name)
		VALUES ($1, $2, $3, $3, 'episode', $1::uuid::text, 'Ep', 'ep')`, f.episode, f.shows, f.series)
	exec(`INSERT INTO item_images (item_id, kind, source, location, path) VALUES ($1, 'primary', 'local', 'local', '/m/p.jpg'),
		($2, 'primary', 'local', 'local', '/s/p.jpg')`, f.movie, f.series)
	f.aliceCtx = db.WithScope(ctx, db.Scope{UserID: f.alice, Libraries: []uuid.UUID{f.movies}})
	f.bobCtx = db.WithScope(ctx, db.Scope{UserID: f.bob, AllLibraries: true})
	return f
}

func count(t *testing.T, ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	err := db.Read(ctx, pool, func(_ *dbq.Queries, tx pgx.Tx) error {
		return tx.QueryRow(ctx, sql, args...).Scan(&n)
	})
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func TestScopeLibraries(t *testing.T) {
	pool := testPool(t, 4)
	f := seed(t, pool)
	ids := []uuid.UUID{f.movies, f.shows}
	if n := count(t, f.aliceCtx, pool, "SELECT count(*) FROM libraries WHERE id = ANY($1)", ids); n != 1 {
		t.Errorf("alice libraries = %d, want 1", n)
	}
	if n := count(t, f.aliceCtx, pool, "SELECT count(*) FROM items WHERE library_id = ANY($1)", ids); n != 1 {
		t.Errorf("alice items = %d, want 1", n)
	}
	if n := count(t, f.aliceCtx, pool, "SELECT count(*) FROM item_images WHERE item_id = ANY($1)", []uuid.UUID{f.movie, f.series}); n != 1 {
		t.Errorf("alice images = %d, want 1", n)
	}
	if n := count(t, f.bobCtx, pool, "SELECT count(*) FROM items WHERE library_id = ANY($1)", ids); n != 3 {
		t.Errorf("bob items = %d, want 3", n)
	}
	// The owner (scanner path) is not subject to RLS.
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM items WHERE library_id = ANY($1)", ids).Scan(&n); err != nil || n != 3 {
		t.Errorf("owner items = %d (%v), want 3", n, err)
	}
}

func TestScopeUserData(t *testing.T) {
	pool := testPool(t, 4)
	f := seed(t, pool)
	played := func(ctx context.Context, root uuid.UUID) (int64, error) {
		var n int64
		err := db.Write(ctx, pool, func(q *dbq.Queries, _ pgx.Tx) (err error) {
			n, err = q.SetPlayed(ctx, dbq.SetPlayedParams{Played: true, Root: root})
			return err
		})
		return n, err
	}
	if n, err := played(f.aliceCtx, f.movie); err != nil || n != 1 {
		t.Fatalf("alice marks movie: %d, %v", n, err)
	}
	if n, err := played(f.aliceCtx, f.series); err != nil || n != 0 {
		t.Errorf("alice marks hidden series: %d rows, %v; want 0", n, err)
	}
	if n, err := played(f.bobCtx, f.series); err != nil || n != 1 {
		t.Errorf("bob marks series (1 episode): %d, %v", n, err)
	}
	all := []uuid.UUID{f.movie, f.episode}
	if n := count(t, f.aliceCtx, pool, "SELECT count(*) FROM user_item_data WHERE item_id = ANY($1)", all); n != 1 {
		t.Errorf("alice sees %d user_item_data rows, want 1 (her own)", n)
	}
	if n := count(t, f.bobCtx, pool, "SELECT count(*) FROM user_item_data WHERE item_id = ANY($1)", all); n != 1 {
		t.Errorf("bob sees %d user_item_data rows, want 1 (his own)", n)
	}
	// Bob can't change or forge Alice's rows even with raw SQL.
	err := db.Write(f.bobCtx, pool, func(_ *dbq.Queries, tx pgx.Tx) error {
		tag, err := tx.Exec(context.Background(), "UPDATE user_item_data SET played = false WHERE user_id = $1", f.alice)
		if err == nil && tag.RowsAffected() != 0 {
			t.Errorf("bob updated %d of alice's rows", tag.RowsAffected())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Write(f.bobCtx, pool, func(_ *dbq.Queries, tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), "INSERT INTO user_item_data (user_id, item_id) VALUES ($1, $2)", f.alice, f.episode)
		return err
	})
	if err == nil {
		t.Error("bob inserted a row for alice; want RLS violation")
	}
	// Alice can't attach data to an item she can't see.
	err = db.Write(f.aliceCtx, pool, func(_ *dbq.Queries, tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), "INSERT INTO user_item_data (user_id, item_id) VALUES ($1, $2)", f.alice, f.episode)
		return err
	})
	if err == nil {
		t.Error("alice inserted data for a hidden item; want RLS violation")
	}
}

func TestScopeFailsClosed(t *testing.T) {
	pool := testPool(t, 1) // one connection, so the after-check reuses it
	f := seed(t, pool)
	ctx := context.Background()
	err := db.Read(ctx, pool, func(*dbq.Queries, pgx.Tx) error { return nil })
	if !errors.Is(err, db.ErrNoScope) {
		t.Errorf("Read without scope: %v, want ErrNoScope", err)
	}
	// skein_user with no settings sees nothing.
	var n int
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+db.UserRole); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT count(*) FROM items WHERE id = $1", f.movie).Scan(&n)
	})
	if err != nil || n != 0 {
		t.Errorf("bare skein_user sees %d items (%v), want 0", n, err)
	}
	// The role and settings don't outlive the transaction on a pooled connection.
	_ = count(t, f.aliceCtx, pool, "SELECT 1")
	var role, uid string
	if err := pool.QueryRow(ctx, "SELECT current_user, coalesce(current_setting('skein.user_id', true), '')").Scan(&role, &uid); err != nil {
		t.Fatal(err)
	}
	if role == db.UserRole || uid != "" {
		t.Errorf("after scoped tx: role=%s user_id=%q, want owner and empty", role, uid)
	}
}
