package backup_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/adamsih300u/skein/internal/backup"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

// The real pg_dump and pg_restore against the migrated schema. It skips
// where the Postgres client tools are not installed.
func TestDumpAndRestoreRoundTrip(t *testing.T) {
	for _, tool := range []string{"pg_dump", "pg_restore"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	ctx := context.Background()
	pool := dbtest.Fresh(t, 2)
	pg := backup.PG{URL: os.Getenv("SKEIN_TEST_DATABASE_URL")}
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO server_values (name, value) VALUES ('probe', 'before')`)
	var migrations int
	pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migrations)

	file := filepath.Join(t.TempDir(), "database.dump")
	if err := pg.Dump(ctx, file); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE server_values SET value = 'after' WHERE name = 'probe'`)
	exec(`CREATE TABLE made_later (id int)`)

	if err := pg.Restore(ctx, file); err != nil {
		t.Fatal(err)
	}
	var value string
	if err := pool.QueryRow(ctx, `SELECT value FROM server_values WHERE name = 'probe'`).Scan(&value); err != nil || value != "before" {
		t.Fatalf("probe = %q, %v", value, err)
	}
	var later bool
	pool.QueryRow(ctx, `SELECT to_regclass('made_later') IS NOT NULL`).Scan(&later)
	if later {
		t.Error("a table made after the dump survived the restore")
	}
	var after int
	pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&after)
	if after != migrations {
		t.Errorf("schema_migrations: %d rows, want %d", after, migrations)
	}
}
