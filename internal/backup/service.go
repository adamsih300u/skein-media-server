package backup

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Service makes backups and applies the keep rule.
type Service struct {
	Store   *Store
	DB      Database
	Setting KeepSetting
	// DataDir is the /config tree; Skip names folders in it to leave out.
	DataDir string
	Skip    []string
	Version string
	// Migration reads the database's newest migration; Newest is the binary's.
	Migration func(context.Context) (int, error)
	Newest    int
	Now       func() time.Time
	// Probe reads the database's version; nil skips the version checks.
	Probe *Probe

	mu      sync.Mutex
	running atomic.Bool
}

// Running reports whether a backup is being made.
func (s *Service) Running() bool { return s.running.Load() }

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// Create makes one archive and prunes. It returns ErrBusy when another
// backup is running.
func (s *Service) Create(ctx context.Context, kind Kind) (Info, error) {
	if !s.mu.TryLock() {
		return Info{}, ErrBusy
	}
	defer s.mu.Unlock()
	s.running.Store(true)
	defer s.running.Store(false)
	if err := os.MkdirAll(s.Store.dir, 0o755); err != nil {
		return Info{}, err
	}
	work, err := os.MkdirTemp(s.Store.dir, ".work-")
	if err != nil {
		return Info{}, err
	}
	defer os.RemoveAll(work)
	dump := filepath.Join(work, dumpEntry)
	if err := s.DB.Dump(ctx, dump); err != nil {
		return Info{}, err
	}
	mig, err := s.Migration(ctx)
	if err != nil {
		return Info{}, fmt.Errorf("read migration: %w", err)
	}
	at := s.now()
	name := fmt.Sprintf("skein-%s-%s.tar.zst", at.Format("20060102T150405Z"), kind)
	final := filepath.Join(s.Store.dir, name)
	meta, err := s.writeTo(final+".partial", dump, Manifest{Format: formatVersion, ServerVersion: s.Version, Migration: mig, CreatedAt: at})
	if err != nil {
		os.Remove(final + ".partial")
		return Info{}, err
	}
	if err := os.Rename(final+".partial", final); err != nil {
		return Info{}, err
	}
	if err := writeMeta(final, Meta{Manifest: meta, Kind: kind}); err != nil {
		return Info{}, err
	}
	s.prune(ctx)
	return s.Store.Get(name)
}

func (s *Service) writeTo(path, dump string, m Manifest) (Manifest, error) {
	f, err := os.Create(path)
	if err != nil {
		return m, err
	}
	m, err = writeArchive(f, dump, s.DataDir, s.Skip, m)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return m, err
}

// Prune applies the admin's keep number now.
func (s *Service) prune(ctx context.Context) {
	keep, err := s.Setting.Keep(ctx)
	if err == nil {
		err = s.Store.Prune(keep)
	}
	if err != nil {
		slog.Warn("backup: prune failed", "err", err)
	}
}

// Restorable says whether this server can restore the archive.
func (s *Service) Restorable(in Info) bool { return in.Migration <= s.Newest }

// SetKeep saves the number and prunes at once.
func (s *Service) SetKeep(ctx context.Context, n int) error {
	if err := s.Setting.SetKeep(ctx, n); err != nil {
		return err
	}
	s.prune(ctx)
	return nil
}

// Upload stores an archive made elsewhere. The archive must pass Verify and
// come from a server no newer than this one. A failed check leaves nothing.
func (s *Service) Upload(name string, r io.Reader) (Info, error) {
	in, err := s.Store.Add(name, r)
	if err != nil {
		return Info{}, err
	}
	if !s.Restorable(in) {
		s.Store.Delete(name)
		return Info{}, ErrTooNew
	}
	return in, nil
}

// Health compares pg_dump with the database and reads the upgrade notice. A
// warning means backups fail. Errors reading the version are logged and
// leave both empty.
func (s *Service) Health(ctx context.Context) (warning, notice string) {
	if s.Probe == nil {
		return "", ""
	}
	major, err := s.Probe.ServerMajor(ctx)
	if err != nil {
		slog.Warn("backup: read database version failed", "err", err)
		return "", ""
	}
	if notice, err = s.Probe.Track(ctx, major); err != nil {
		slog.Warn("backup: record database version failed", "err", err)
	}
	return Versions{Server: major, Client: ClientMajor(ctx)}.Warning(), notice
}
