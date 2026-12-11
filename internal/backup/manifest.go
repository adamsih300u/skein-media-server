// Package backup makes, checks, keeps and restores the server's backup
// archives (ADR 0060). An archive holds a Postgres dump, the /config tree and
// a manifest with a checksum of every file.
package backup

import (
	"errors"
	"regexp"
	"time"
)

// Entry names inside an archive.
const (
	dumpEntry     = "database.dump"
	manifestEntry = "manifest.json"
	configPrefix  = "config/"
)

// formatVersion changes when the archive layout does.
const formatVersion = 1

// Kind says why an archive exists.
type Kind string

// The kinds of archive. Only the first three are made by Create.
const (
	Manual        Kind = "manual"
	Nightly       Kind = "nightly"
	BeforeRestore Kind = "before-restore"
	Uploaded      Kind = "uploaded"
)

// Errors a caller can tell apart.
var (
	ErrBadName    = errors.New("the archive name must look like skein-<text>.tar.zst")
	ErrNotFound   = errors.New("no such backup")
	ErrExists     = errors.New("a backup with that name exists")
	ErrBusy       = errors.New("a backup is already running")
	ErrCorrupt    = errors.New("the archive is damaged or not a Skein backup")
	ErrTooNew     = errors.New("the archive comes from a newer server")
	ErrBadConfirm = errors.New("the confirmation must equal the archive name")
)

var namePattern = regexp.MustCompile(`^skein-[0-9A-Za-z._-]+\.tar\.zst$`)

// ValidName reports whether name is a safe archive file name.
func ValidName(name string) bool { return len(name) <= 120 && namePattern.MatchString(name) }

// Manifest is the last file in an archive. Files maps each entry to the
// SHA-256 of its content, in hex.
type Manifest struct {
	Format        int               `json:"format"`
	ServerVersion string            `json:"serverVersion"`
	Migration     int               `json:"migration"`
	CreatedAt     time.Time         `json:"createdAt"`
	Files         map[string]string `json:"files"`
}

// Meta is a manifest plus the reason the archive exists. It sits beside the
// archive in a .json file, so a list needs no archive read.
type Meta struct {
	Manifest
	Kind Kind `json:"kind"`
}

// Info is one kept archive.
type Info struct {
	Name string
	Size int64
	Meta
}
