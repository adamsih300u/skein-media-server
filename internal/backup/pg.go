package backup

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Database dumps and restores the server's Postgres.
type Database interface {
	// Dump writes a custom-format dump to file.
	Dump(ctx context.Context, file string) error
	// Restore replaces the database's content with the dump in file. It
	// either completes or leaves the database as it was.
	Restore(ctx context.Context, file string) error
}

// PG runs pg_dump and pg_restore against one database URL.
type PG struct{ URL string }

// readyWait is how long Restore waits for Postgres at start-up.
const readyWait = 60 * time.Second

// Dump runs pg_dump. Playback continues: pg_dump reads one snapshot.
func (p PG) Dump(ctx context.Context, file string) error {
	return run(ctx, "pg_dump", "--format=custom", "--no-owner", "--file="+file, "--dbname="+p.URL)
}

// ensureRole creates the row-level-security role when the cluster lacks it,
// as migration 0003 does. A dump holds grants to the role but not the role,
// which belongs to the cluster, so a restore into a new cluster needs it.
const ensureRole = `DO $$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'skein_user') THEN
    CREATE ROLE skein_user NOLOGIN;
  END IF;
END $$; GRANT skein_user TO CURRENT_USER`

// Restore waits for Postgres, then replaces the public schema with the
// dump's content in one transaction. Anything made after the dump is
// dropped. A failure rolls back and leaves the database as it was.
func (p PG) Restore(ctx context.Context, file string) error {
	if err := p.waitReady(ctx); err != nil {
		return err
	}
	script := exec.CommandContext(ctx, "pg_restore", "--no-owner", "--file=-", file)
	load := exec.CommandContext(ctx, "psql", "--single-transaction", "--quiet",
		"-v", "ON_ERROR_STOP=1", "--dbname="+p.URL,
		"-c", ensureRole, "-c", "DROP SCHEMA public CASCADE", "-c", "CREATE SCHEMA public", "-f", "-")
	pipe, err := script.StdoutPipe()
	if err != nil {
		return fmt.Errorf("pg_restore failed: %w", err)
	}
	load.Stdin = pipe
	var scriptErr, loadOut bytes.Buffer
	script.Stderr = &scriptErr
	load.Stdout, load.Stderr = &loadOut, &loadOut
	if err := script.Start(); err != nil {
		return fmt.Errorf("pg_restore failed: %w", err)
	}
	loadErr := load.Run()
	scriptWait := script.Wait()
	if scriptWait != nil {
		return fmt.Errorf("pg_restore failed: %v: %s", scriptWait, tail(scriptErr.String()))
	}
	if loadErr != nil {
		return fmt.Errorf("psql failed: %v: %s", loadErr, tail(loadOut.String()))
	}
	return nil
}

func (p PG) waitReady(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readyWait)
	defer cancel()
	for {
		conn, err := pgx.Connect(ctx, p.URL)
		if err == nil {
			conn.Close(ctx)
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("postgres is not reachable: %w", err)
		case <-time.After(2 * time.Second):
		}
	}
}

// run runs a program and returns the tail of its error output on failure.
func run(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s failed: %v: %s", name, err, tail(string(out)))
}

// tail returns the last 600 characters of a program's error output.
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 600 {
		s = s[len(s)-600:]
	}
	return s
}
