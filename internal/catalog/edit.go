package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// ItemEditor is an item's editable values and which of them an admin set.
type ItemEditor struct {
	Current media.ItemEdit
	Edited  media.ItemEdit
	// FromFiles are the fields changed in the music files instead.
	FromFiles []string
	// NFOWarning says why a video's .nfo was not written by this save.
	NFOWarning string
}

// Editor returns what an admin sees when editing an item.
func (s *Store) Editor(ctx context.Context, id uuid.UUID) (ItemEditor, error) {
	it, err := s.adminItem(ctx, id)
	if err != nil {
		return ItemEditor{}, err
	}
	var out ItemEditor
	var shown media.Metadata
	rows, err := s.q.MetadataForItems(ctx, []uuid.UUID{id})
	if err != nil {
		return out, err
	}
	if len(rows) > 0 {
		lib, err := s.q.GetLibrary(ctx, it.LibraryID)
		if err != nil {
			return out, err
		}
		out.Edited.MetadataEdit = rows[0].Edited
		shown = rows[0].Edited.Apply(lib.Options.ResolveMetadata(rows[0].Nfo, rows[0].Fetched))
	}
	e, err := s.q.GetItemEdit(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	out.Edited.Name, out.Edited.Year = e.Name, e.Year
	// A sort name that only follows from the edited name was not chosen.
	if e.SortName != nil && (e.Name == nil || *e.SortName != media.SortName(*e.Name)) {
		out.Edited.SortName = e.SortName
	}
	genres := nonNilStrings(shown.Genres)
	out.Current = media.ItemEdit{Name: &it.Name, SortName: &it.SortName, Year: it.Year, MetadataEdit: media.MetadataEdit{
		Overview: &shown.Overview, Tagline: &shown.Tagline, Genres: &genres, Studio: &shown.Studio,
		Rating: &shown.Rating, ContentRating: &shown.ContentRating, Premiered: &shown.Premiered,
	}}
	out.FromFiles, err = s.fromFiles(ctx, it, out.Edited)
	return out, err
}

// SetEdit replaces an item's edits. Unset fields return to the scanned and
// fetched values.
func (s *Store) SetEdit(ctx context.Context, id uuid.UUID, e media.ItemEdit) (ItemEditor, error) {
	before, err := s.Editor(ctx, id)
	if err != nil {
		return ItemEditor{}, err
	}
	for _, field := range before.FromFiles {
		if e.Sets(field) {
			return ItemEditor{}, fmt.Errorf("%w: %s is changed in the music files", ErrInvalid, field)
		}
	}
	if err := cleanEdit(&e); err != nil {
		return ItemEditor{}, err
	}
	sort := e.SortName
	if sort == nil && e.Name != nil {
		v := media.SortName(*e.Name)
		sort = &v
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.UpsertItemEdit(ctx, dbq.UpsertItemEditParams{ItemID: id, Name: e.Name, SortName: sort, Year: e.Year}); err != nil {
			return err
		}
		if err := q.ApplyItemEdit(ctx, id); err != nil {
			return err
		}
		return q.SetEditedMetadata(ctx, dbq.SetEditedMetadataParams{ItemID: id, Edited: e.MetadataEdit})
	})
	if err != nil {
		return ItemEditor{}, err
	}
	warning, err := s.saveVideoNFO(ctx, id, before.Edited, e)
	if err != nil {
		return ItemEditor{}, err
	}
	out, err := s.Editor(ctx, id)
	out.NFOWarning = warning
	return out, err
}

// saveVideoNFO mirrors an edit into a video's .nfo. The edit is already
// saved, so a file problem is a warning, not a failure.
func (s *Store) saveVideoNFO(ctx context.Context, id uuid.UUID, before, after media.ItemEdit) (string, error) {
	it, err := s.adminItem(ctx, id) // read again: it carries the new name
	if err != nil {
		return "", err
	}
	if video, err := s.isVideo(ctx, it); err != nil || !video {
		return "", err
	}
	err = s.writeNFO(ctx, it, nfoChanges(before, after))
	var file *nfoError
	if errors.As(err, &file) {
		return file.Error(), nil
	}
	return "", err
}

// cleanEdit trims text and rejects values that make no sense.
func cleanEdit(e *media.ItemEdit) error {
	for _, p := range []*string{e.Name, e.SortName, e.Overview, e.Tagline, e.Studio, e.ContentRating, e.Premiered} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	if e.Name != nil && *e.Name == "" {
		return fmt.Errorf("%w: the name cannot be empty", ErrInvalid)
	}
	if e.SortName != nil {
		if *e.SortName == "" {
			e.SortName = nil
		} else {
			*e.SortName = strings.ToLower(*e.SortName)
		}
	}
	if e.Year != nil && (*e.Year < 1 || *e.Year > 3000) {
		return fmt.Errorf("%w: year out of range", ErrInvalid)
	}
	if e.Rating != nil && (*e.Rating < 0 || *e.Rating > 10) {
		return fmt.Errorf("%w: rating is 0 to 10", ErrInvalid)
	}
	if e.Premiered != nil && *e.Premiered != "" {
		if _, err := time.Parse(time.DateOnly, *e.Premiered); err != nil {
			return fmt.Errorf("%w: premiered is YYYY-MM-DD", ErrInvalid)
		}
	}
	if e.Genres != nil {
		out := []string{}
		for _, g := range *e.Genres {
			if g = strings.TrimSpace(g); g != "" {
				out = append(out, g)
			}
		}
		e.Genres = &out
	}
	return nil
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
