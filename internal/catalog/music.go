package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// MusicInfo is what tags say about an artist, album or track.
type MusicInfo = dbq.MusicInfo

// maxAdminTags bounds one item's admin-set tags.
const maxAdminTags = 50

// MusicInfo returns the tag info of each music item the caller can see.
func (s *Store) MusicInfo(ctx context.Context, items []Item) (map[uuid.UUID]MusicInfo, error) {
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if it.Kind.IsMusic() {
			ids = append(ids, it.ID)
		}
	}
	out := make(map[uuid.UUID]MusicInfo, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.MusicInfoForItems(ctx, ids)
		for _, r := range rows {
			out[r.ItemID] = r
		}
		return err
	})
	return out, err
}

// Genre is a music genre with how many visible albums and songs carry it.
type Genre = dbq.MusicGenresRow

// Genres lists the genres of the music the caller can see.
func (s *Store) Genres(ctx context.Context) ([]Genre, error) {
	var out []Genre
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		out, err = q.MusicGenres(ctx)
		return err
	})
	return out, err
}

// musicItem loads a music item for an admin edit, outside row-level security.
func (s *Store) musicItem(ctx context.Context, id uuid.UUID) (Item, error) {
	it, err := s.q.GetItem(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err == nil && !it.Kind.IsMusic() {
		err = fmt.Errorf("%w: only artists, albums and tracks carry admin tags", ErrInvalid)
	}
	return it, err
}

// AdminTags returns the tags an admin set on a music item.
func (s *Store) AdminTags(ctx context.Context, id uuid.UUID) ([]string, error) {
	if _, err := s.musicItem(ctx, id); err != nil {
		return nil, err
	}
	tags, err := s.q.GetAdminTags(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return []string{}, nil
	}
	return tags, err
}

// SetAdminTags replaces the admin-set tags of a music item and refreshes the
// effective tags of it and everything under it, so access rules apply at once.
func (s *Store) SetAdminTags(ctx context.Context, id uuid.UUID, tags []string) ([]string, error) {
	it, err := s.musicItem(ctx, id)
	if err != nil {
		return nil, err
	}
	clean := normalizeTags(tags)
	if len(clean) > maxAdminTags {
		return nil, fmt.Errorf("%w: at most %d tags", ErrInvalid, maxAdminTags)
	}
	if len(clean) == 0 {
		err = s.q.ClearAdminTags(ctx, id)
	} else {
		err = s.q.SetAdminTags(ctx, dbq.SetAdminTagsParams{ItemID: id, Tags: clean})
	}
	if err != nil {
		return nil, err
	}
	root := id
	return clean, s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: it.LibraryID, RootID: &root})
}

// normalizeTags lowercases, trims and de-duplicates, matching how the tag
// refresh stores them, so what an admin sees is what is enforced.
func normalizeTags(in []string) []string {
	out := make([]string, 0, len(in))
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	slices.Sort(out)
	return out
}
