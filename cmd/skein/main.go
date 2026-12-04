// Command skein is the single Skein binary. --target picks which roles this
// process runs, so the same image works as an all-in-one container or as
// separately scaled services.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/adamsih300u/skein/internal/config"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/identity"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/version"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "skein:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}
	id, err := identity.LoadOrCreate(cfg.DataDir)
	if err != nil {
		return err
	}
	info := httpserver.ServerInfo{ID: id, Name: cfg.ServerName, Roles: cfg.Roles}
	slog.Info("starting skein", "version", version.Version, "id", id, "roles", cfg.Roles.Strings())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for _, r := range cfg.Roles.List() {
		if r != roles.API {
			slog.Warn("role not implemented yet", "role", r)
		}
	}
	// Every role exposes /healthz; only the api role serves clients.
	return httpserver.Run(ctx, cfg.Listen, newHandler(info))
}
