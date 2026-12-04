package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// ErrConflict marks a request the server's current state can't satisfy,
// such as saving art next to media on a read-only mount.
var ErrConflict = errors.New("conflict")

// WritableCheck proves Skein can create files in a folder. artwork.CheckWritable
// in production; tests swap it.
type WritableCheck func(dir string) error

// LibraryOptions returns a library's options with defaults filled.
func (s *Store) LibraryOptions(ctx context.Context, id uuid.UUID) (media.LibraryOptions, error) {
	lib, err := s.q.GetLibrary(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return media.LibraryOptions{}, ErrNotFound
	}
	return lib.Options, err
}

// UpdateLibraryOptions applies a patch, validates it and saves it. Choosing
// the media-side image store checks every library folder is writable first.
func (s *Store) UpdateLibraryOptions(ctx context.Context, id uuid.UUID, p media.OptionsPatch, writable WritableCheck) (media.LibraryOptions, error) {
	lib, err := s.q.GetLibrary(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return media.LibraryOptions{}, ErrNotFound
	}
	if err != nil {
		return media.LibraryOptions{}, err
	}
	opts := p.Apply(lib.Options)
	if err := opts.Validate(); err != nil {
		return opts, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if opts.ImageStore == media.StoreMedia && lib.Options.ImageStore != media.StoreMedia {
		for _, dir := range lib.Paths {
			if err := writable(dir); err != nil {
				return opts, fmt.Errorf("%w: Skein can't write to %s, so art can't be saved next to the media. "+
					"Mount it read-write or keep the central store (%v)", ErrConflict, dir, err)
			}
		}
	}
	if _, err := s.q.UpdateLibraryOptions(ctx, dbq.UpdateLibraryOptionsParams{ID: id, Options: opts}); err != nil {
		return opts, err
	}
	return opts, nil
}

// RequestArtRefresh queues an art job. force re-checks every item, not only
// the ones not checked recently; locked images are still left alone.
func (s *Store) RequestArtRefresh(ctx context.Context, id uuid.UUID, force bool) error {
	if _, err := s.q.GetLibrary(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return s.q.EnqueueArt(ctx, dbq.EnqueueArtParams{LibraryID: id, Force: force})
}
