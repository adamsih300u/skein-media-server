package catalog

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// Folder is a subfolder of a videos library.
type Folder struct {
	Name  string
	Path  string // relative to the library, as passed back to browse it
	Count int    // videos anywhere under it that the caller can see
}

// FolderDirs maps a folder, relative to a videos library, onto the disk
// folders it stands for: one per library path.
func (s *Store) FolderDirs(ctx context.Context, libraryID uuid.UUID, folder string) ([]string, error) {
	lib, err := s.Library(ctx, libraryID)
	if err != nil {
		return nil, err
	}
	if lib.Kind != media.Videos {
		return nil, fmt.Errorf("%w: only a videos library has folders", ErrInvalid)
	}
	rel := strings.Trim(folder, "/")
	if rel != "" && (path.Clean(rel) != rel || rel == ".." || strings.HasPrefix(rel, "../")) {
		return nil, fmt.Errorf("%w: no such folder", ErrInvalid)
	}
	out := make([]string, len(lib.Paths))
	for i, root := range lib.Paths {
		out[i] = filepath.Join(root, rel)
	}
	return out, nil
}

// Folders lists the subfolders that hold something the caller can see.
func (s *Store) Folders(ctx context.Context, libraryID uuid.UUID, folder string) ([]Folder, error) {
	dirs, err := s.FolderDirs(ctx, libraryID, folder)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	err = s.read(ctx, func(_ *dbq.Queries, tx pgx.Tx) error {
		for _, dir := range dirs {
			rows, err := tx.Query(ctx, `
				SELECT split_part(rest, '/', 1), count(*)
				FROM (SELECT substr(path, length($2) + 2) AS rest FROM items
				      WHERE library_id = $1 AND starts_with(path, $2 || '/')) f
				WHERE strpos(rest, '/') > 0 GROUP BY 1`, libraryID, dir)
			if err != nil {
				return err
			}
			var name string
			var n int
			if _, err := pgx.ForEachRow(rows, []any{&name, &n}, func() error { counts[name] += n; return nil }); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]Folder, 0, len(counts))
	for name, n := range counts {
		out = append(out, Folder{Name: name, Path: path.Join(strings.Trim(folder, "/"), name), Count: n})
	}
	slices.SortFunc(out, func(a, b Folder) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
}

// FolderTags returns the tags an admin put on a folder.
func (s *Store) FolderTags(ctx context.Context, libraryID uuid.UUID, folder string) ([]string, error) {
	dirs, err := s.FolderDirs(ctx, libraryID, folder)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, dir := range dirs {
		tags, err := s.q.GetFolderTags(ctx, dbq.GetFolderTagsParams{LibraryID: libraryID, Dir: dir})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		out = append(out, tags...)
	}
	return normalizeTags(out), nil
}

// SetFolderTags replaces a folder's tags and applies access rules at once.
func (s *Store) SetFolderTags(ctx context.Context, libraryID uuid.UUID, folder string, tags []string) ([]string, error) {
	dirs, err := s.FolderDirs(ctx, libraryID, folder)
	if err != nil {
		return nil, err
	}
	clean := normalizeTags(tags)
	if len(clean) > maxAdminTags {
		return nil, fmt.Errorf("%w: at most %d tags", ErrInvalid, maxAdminTags)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, dir := range dirs {
			if len(clean) == 0 {
				err = q.ClearFolderTags(ctx, dbq.ClearFolderTagsParams{LibraryID: libraryID, Dir: dir})
			} else {
				err = q.SetFolderTags(ctx, dbq.SetFolderTagsParams{LibraryID: libraryID, Dir: dir, Tags: clean})
			}
			if err != nil {
				return err
			}
		}
		return q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: libraryID})
	})
	return clean, err
}
