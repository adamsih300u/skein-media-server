package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/nfo"
)

// AdminTags returns the tags an admin can change on an item. For a video
// that includes the ones in its .nfo, which Skein rewrites.
func (s *Store) AdminTags(ctx context.Context, id uuid.UUID) ([]string, error) {
	it, err := s.adminItem(ctx, id)
	if err != nil {
		return nil, err
	}
	tags, err := s.q.GetAdminTags(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if video, err := s.isVideo(ctx, it); err != nil {
		return nil, err
	} else if video {
		file, err := s.nfoTags(ctx, id)
		if err != nil {
			return nil, err
		}
		tags = append(tags, file...)
	}
	return normalizeTags(tags), nil
}

// SetAdminTags replaces the admin-set tags of an item and refreshes the
// effective tags of it and everything under it, so access rules apply at
// once. warning says why a video's .nfo was not written.
func (s *Store) SetAdminTags(ctx context.Context, id uuid.UUID, tags []string) (clean []string, warning string, err error) {
	it, err := s.adminItem(ctx, id)
	if err != nil {
		return nil, "", err
	}
	clean = normalizeTags(tags)
	if len(clean) > maxAdminTags {
		return nil, "", fmt.Errorf("%w: at most %d tags", ErrInvalid, maxAdminTags)
	}
	if warning, err = s.saveNFOTags(ctx, it, clean); err != nil {
		return nil, "", err
	}
	if len(clean) == 0 {
		err = s.q.ClearAdminTags(ctx, id)
	} else {
		err = s.q.SetAdminTags(ctx, dbq.SetAdminTagsParams{ItemID: id, Tags: clean})
	}
	if err != nil {
		return nil, "", err
	}
	root := id
	return clean, warning, s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: it.LibraryID, RootID: &root})
}

// saveNFOTags writes a video's tags to its .nfo. Removing a tag the file
// holds is refused when the file cannot be written: it would come back.
func (s *Store) saveNFOTags(ctx context.Context, it Item, tags []string) (string, error) {
	if video, err := s.isVideo(ctx, it); err != nil || !video {
		return "", err
	}
	held, err := s.nfoTags(ctx, it.ID)
	if err != nil {
		return "", err
	}
	err = s.writeNFO(ctx, it, []nfo.Change{{Field: nfo.Tag, Values: tags}})
	var file *nfoError
	if !errors.As(err, &file) {
		return "", err
	}
	for _, t := range normalizeTags(held) {
		if !slices.Contains(tags, t) {
			return "", fmt.Errorf("%w: the tag %q is in the .nfo file. %s", ErrInvalid, t, file.Error())
		}
	}
	return file.Error(), nil
}
