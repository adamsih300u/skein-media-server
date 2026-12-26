package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// CollectionsLibraryID names the library that holds every collection
// (ADR 0094). No row in libraries has it. Layouts store it, so it never changes.
var CollectionsLibraryID = uuid.MustParse("c011ec70-0000-4000-8000-000000000001")

const (
	collectionsLibraryName = "Collections"
	uniqueViolation        = "23505"
)

// Collection is a tag with a name people see. Its titles are the movies and
// shows that carry the tag.
type Collection struct {
	ID        uuid.UUID
	Name      string
	Tag       string
	ItemCount int64
}

// TagCount is a tag and how many movies and shows carry it.
type TagCount struct {
	Tag   string
	Count int64
}

// Collections lists the collections with a title the caller can see.
func (s *Store) Collections(ctx context.Context) ([]Collection, error) {
	var out []Collection
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) (err error) {
		out, err = collections(ctx, q)
		return err
	})
	return out, err
}

// AllCollections lists every collection, for the admin screen.
func (s *Store) AllCollections(ctx context.Context) ([]Collection, error) {
	return collections(ctx, s.q)
}

func collections(ctx context.Context, q *dbq.Queries) ([]Collection, error) {
	rows, err := q.ListCollections(ctx)
	out := make([]Collection, len(rows))
	for i, r := range rows {
		out[i] = Collection{ID: r.ID, Name: r.Name, Tag: r.Tag, ItemCount: r.ItemCount}
	}
	return out, err
}

// WithCollections adds the Collections library to libs when the caller can
// see a collection.
func (s *Store) WithCollections(ctx context.Context, libs []Library) ([]Library, error) {
	list, err := s.Collections(ctx)
	if err != nil || len(list) == 0 {
		return libs, err
	}
	lib := Library{ID: CollectionsLibraryID, Name: collectionsLibraryName, Kind: media.Collections, Paths: []string{}, ItemCount: int64(len(list))}
	for _, c := range list {
		lib.PosterTags = append(lib.PosterTags, c.Tag)
	}
	return append(libs, lib), nil
}

// SaveCollection creates a collection when id is nil, or changes that one.
func (s *Store) SaveCollection(ctx context.Context, id *uuid.UUID, name, tag string) (Collection, error) {
	name = strings.TrimSpace(name)
	tags := normalizeTags([]string{tag})
	if name == "" || len(tags) == 0 {
		return Collection{}, fmt.Errorf("%w: enter a name and a tag", ErrInvalid)
	}
	var saved uuid.UUID
	var err error
	if id == nil {
		saved, err = s.q.CreateCollection(ctx, dbq.CreateCollectionParams{Name: name, Tag: tags[0]})
	} else {
		var n int64
		saved = *id
		n, err = s.q.UpdateCollection(ctx, dbq.UpdateCollectionParams{ID: *id, Name: name, Tag: tags[0]})
		if err == nil && n == 0 {
			return Collection{}, ErrNotFound
		}
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return Collection{}, fmt.Errorf("%w: another collection has this name or tag. Change that one, or use a different name and tag", ErrInvalid)
	}
	if err != nil {
		return Collection{}, err
	}
	list, err := s.AllCollections(ctx)
	for _, c := range list {
		if c.ID == saved {
			return c, nil
		}
	}
	return Collection{}, errors.Join(err, ErrNotFound)
}

// DeleteCollection removes a collection. Its titles keep their tag.
func (s *Store) DeleteCollection(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteCollection(ctx, id)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// TitleTags lists the tags on movies and shows, for the admin screen.
func (s *Store) TitleTags(ctx context.Context) ([]TagCount, error) {
	rows, err := s.q.ListTitleTags(ctx)
	out := make([]TagCount, len(rows))
	for i, r := range rows {
		out[i] = TagCount{Tag: r.Tag, Count: r.ItemCount}
	}
	return out, err
}
