package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/nfo"
)

// isVideo reports whether it is a file in a videos library, whose edits are
// also written to an .nfo beside it (ADR 0029).
func (s *Store) isVideo(ctx context.Context, it Item) (bool, error) {
	if it.Kind != media.Movie || it.Path == nil {
		return false, nil
	}
	lib, err := s.q.GetLibrary(ctx, it.LibraryID)
	return err == nil && lib.Kind == media.Videos, err
}

// writeNFO applies changes to a video's .nfo and reads the result back, so
// the catalog matches the file at once. A failure to write the file is a
// *nfoError: the caller keeps the edit and tells the admin.
func (s *Store) writeNFO(ctx context.Context, it Item, changes []nfo.Change) error {
	path := nfo.PathFor(*it.Path)
	current, err := nfo.Read(path)
	if err != nil {
		return &nfoError{err}
	}
	// Keeps only the first version seen, which is the one before any edit.
	if err := s.q.SaveNFOOriginal(ctx, dbq.SaveNFOOriginalParams{ItemID: it.ID, Body: string(current)}); err != nil {
		return err
	}
	original, err := s.q.GetNFOOriginal(ctx, it.ID)
	if err != nil {
		return err
	}
	changes = append(changes, nfo.Change{Field: nfo.Title, Values: []string{it.Name}, IfMissing: true})
	body, err := nfo.Patch(current, []byte(original), changes)
	if err == nil {
		err = nfo.Write(path, body)
	}
	if err != nil {
		return &nfoError{err}
	}
	meta := nfo.Parse(bytes.NewReader(body)).Meta
	var batch error
	s.q.UpsertNFOMetadata(ctx, []dbq.UpsertNFOMetadataParams{{ItemID: it.ID, LibraryID: it.LibraryID, Nfo: meta}}).
		Exec(func(_ int, err error) { batch = errors.Join(batch, err) })
	if batch != nil {
		return batch
	}
	name, sort, year := media.VideoName(*it.Path, it.Year, meta)
	return s.q.SetScannedName(ctx, dbq.SetScannedNameParams{ID: it.ID, Name: name, SortName: sort, Year: year})
}

// nfoError is a file problem, as opposed to a database one.
type nfoError struct{ err error }

func (e *nfoError) Error() string {
	switch {
	case errors.Is(e.err, syscall.EROFS), errors.Is(e.err, fs.ErrPermission):
		return "The .nfo file was not written because Skein cannot change this folder. Mount the folder read-write, then save again."
	case errors.Is(e.err, nfo.ErrUnreadable):
		return "The .nfo file was not written because it is not valid UTF-8 XML. Fix or remove the file, then save again."
	}
	return fmt.Sprintf("The .nfo file was not written: %v. Save again.", e.err)
}

func (e *nfoError) Unwrap() error { return e.err }

// nfoTags returns the tags a video's .nfo holds.
func (s *Store) nfoTags(ctx context.Context, id uuid.UUID) ([]string, error) {
	rows, err := s.q.MetadataForItems(ctx, []uuid.UUID{id})
	if errors.Is(err, pgx.ErrNoRows) || len(rows) == 0 {
		return nil, err
	}
	return rows[0].Nfo.Tags, nil
}
