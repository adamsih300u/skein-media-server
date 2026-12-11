package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/backup"
	"github.com/adamsih300u/skein/internal/config"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/trickplay"
	"github.com/adamsih300u/skein/internal/version"
)

func backupSkip(cfg config.Config) []string {
	return backup.SkipDirs(cfg.DataDir, cfg.CacheDir, cfg.DerivedDir)
}

// newBackups builds the backup service for the api role (ADR 0060).
func newBackups(cfg config.Config, pool *pgxpool.Pool) *backup.Service {
	return &backup.Service{
		Store: backup.NewStore(cfg.BackupDir), DB: backup.PG{URL: cfg.DatabaseURL}, Setting: backup.NewKeepSetting(pool),
		DataDir: cfg.DataDir, Skip: backupSkip(cfg), Version: version.Version, Newest: db.Newest(), Probe: backup.NewProbe(pool),
		Migration: func(ctx context.Context) (int, error) { return db.Applied(ctx, pool) },
	}
}

// applyStagedRestore runs a restore the admin staged. It runs before the
// database pool opens, so no live session sees the swap.
func applyStagedRestore(ctx context.Context, cfg config.Config) error {
	if !cfg.Roles.Has("api") {
		return nil
	}
	did, err := backup.Apply(ctx, backup.NewStore(cfg.BackupDir), backup.PG{URL: cfg.DatabaseURL}, cfg.DataDir, backupSkip(cfg))
	if did && err == nil {
		slog.Info("restore complete")
	}
	return err
}

// runRestore is `skein restore <archive> [flags]` on a stopped server. The
// archive is a name in the backup folder or a path to a file, which the
// command checks and copies in first.
func runRestore(args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("usage: skein restore <archive> [flags]; the archive is a name in the backup folder or a file path")
	}
	cfg, err := config.Load(args[1:])
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store := backup.NewStore(cfg.BackupDir)
	name, err := adopt(store, args[0])
	if err != nil {
		return err
	}
	if err := backup.Restore(ctx, store, backup.PG{URL: cfg.DatabaseURL}, name, cfg.DataDir, backupSkip(cfg)); err != nil {
		return err
	}
	fmt.Println("restored", name)
	return nil
}

// adopt returns the archive's name in store, copying a file in when arg is a path.
func adopt(store *backup.Store, arg string) (string, error) {
	if !strings.ContainsRune(arg, filepath.Separator) {
		return arg, nil
	}
	f, err := os.Open(arg)
	if err != nil {
		return "", err
	}
	defer f.Close()
	name := filepath.Base(arg)
	if _, err := store.Add(name, f); err != nil && !errors.Is(err, backup.ErrExists) {
		return "", err
	}
	return name, nil
}

// requeueLostSheets queues again every title whose scrub-preview sheets are
// gone, as after a restore (ADR 0060).
func requeueLostSheets(ctx context.Context, plays *trickplay.Service) {
	n, err := plays.Reconcile(ctx)
	if err != nil {
		slog.Warn("trickplay reconcile failed", "err", err)
	} else if n > 0 {
		slog.Info("trickplay: sheets missing, queued again", "titles", n)
	}
}
