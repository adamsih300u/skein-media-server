package scanner

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// maxMetaBytes bounds a metadata.json read; real ones are a few kilobytes.
const maxMetaBytes = 4 << 20

// scanBooks brings an audiobook library in line with its folders. A book is
// planned from all of its files, so when any file of a book is new, changed
// or gone, the whole book is probed and written again; untouched books are
// not probed.
func (s *Scanner) scanBooks(ctx context.Context, lib dbq.Library, prog *Progress) error {
	start := time.Now()
	var files []file
	var sidecars []string
	var unreadable []string
	for _, root := range lib.Paths {
		found, err := walk(ctx, root, bookExts, false)
		if err != nil {
			return fmt.Errorf("walk %s: %w", root, err)
		}
		files = append(files, found.files...)
		sidecars = append(sidecars, found.sidecars...)
		unreadable = append(unreadable, found.unreadable...)
	}
	prog.Seen.Store(int64(len(files)))

	states, err := s.q.ListItemStates(ctx, lib.ID)
	if err != nil {
		return err
	}
	known := make(map[string]existing, len(states))
	for _, st := range states {
		known[st.Key] = existing{id: st.ID, kind: st.Kind, size: st.SizeBytes, mtime: st.Mtime}
	}
	seen := make(map[string]bool, len(files))
	for _, f := range files {
		seen[f.path] = true
	}

	changed := changedBooks(groupBooks(files), known, seen)
	w := &bookWriter{q: s.q, pool: s.pool, lib: lib.ID, known: known}
	for len(changed) > 0 {
		n, count := 0, 0
		for n < len(changed) && (n == 0 || count+len(changed[n].files) <= musicChunk) {
			count += len(changed[n].files)
			n++
		}
		chunk := changed[:n]
		changed = changed[n:]
		books, err := s.planChunk(ctx, chunk, prog)
		if err != nil {
			return err
		}
		covers, err := w.write(ctx, books)
		if err != nil {
			return err
		}
		s.extractCovers(ctx, covers)
	}
	g := newGuard(lib.Paths, files, unreadable, known)
	gone, err := (&writer{q: s.q, lib: lib.ID, known: known}).removeMissing(ctx, seen, g)
	if err != nil {
		return err
	}
	prog.Removed = gone
	s.finishBooks(ctx, lib, sidecars)
	slog.Info("book scan finished", "library", lib.Name, "files", len(files), "probed", prog.Probed.Load(),
		"removed", gone, "took", time.Since(start).Round(time.Millisecond))
	return g.empty
}

// finishBooks does the work that follows a scan and never fails it: sidecars,
// durations, tags and the empty-series sweep.
func (s *Scanner) finishBooks(ctx context.Context, lib dbq.Library, sidecars []string) {
	warn := func(what string, err error) {
		if err != nil && ctx.Err() == nil {
			slog.Warn("scan: "+what, "library", lib.Name, "err", err)
		}
	}
	warn("book sidecars", s.writeBookSidecars(ctx, lib, sidecars))
	warn("book durations", s.q.RefreshBookDurations(ctx, lib.ID))
	_, err := s.q.DeleteEmptyBookSeries(ctx, lib.ID)
	warn("empty series", err)
	warn("book tags", s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib.ID}))
	warn("queue art job", s.q.EnqueueArt(ctx, dbq.EnqueueArtParams{LibraryID: lib.ID}))
}

// changedBooks picks the books to plan again: any with a new or modified
// file, and any that lost a file since the last scan.
func changedBooks(units []bookUnit, known map[string]existing, seen map[string]bool) []bookUnit {
	byDir := make(map[string]int, len(units))
	dirty := make([]bool, len(units))
	for i, u := range units {
		byDir[u.dir] = i
		for _, f := range u.files {
			if old, ok := known[f.path]; !ok || !unchanged(old, f) {
				dirty[i] = true
				break
			}
		}
	}
	for key, old := range known {
		if old.kind != media.Part || seen[key] {
			continue
		}
		for d := filepath.Dir(key); d != filepath.Dir(d); d = filepath.Dir(d) {
			if i, ok := byDir[d]; ok {
				dirty[i] = true
				break
			}
		}
	}
	var out []bookUnit
	for i, u := range units {
		if dirty[i] {
			out = append(out, u)
		}
	}
	return out
}

// planChunk probes the files of the given books and plans each.
func (s *Scanner) planChunk(ctx context.Context, units []bookUnit, prog *Progress) ([]plannedBook, error) {
	var all []file
	for _, u := range units {
		all = append(all, u.files...)
	}
	results := s.probeAll(ctx, all, prog)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	books := make([]plannedBook, 0, len(units))
	for _, u := range units {
		books = append(books, planBook(u, results[:len(u.files)], readBookMeta(u)))
		results = results[len(u.files):]
	}
	return books, nil
}

// readBookMeta reads the metadata.json in a book's folder, if there is one.
// A missing or unreadable file is not an error: the book is planned without it.
func readBookMeta(u bookUnit) *media.BookMeta {
	if len(u.files) == 1 && u.dir == u.files[0].path {
		return nil // loose file: its folder holds other books
	}
	f, err := os.Open(filepath.Join(u.dir, "metadata.json"))
	if err != nil {
		return nil
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxMetaBytes))
	if err != nil {
		return nil
	}
	m, err := media.ParseBookMeta(raw)
	if err != nil {
		slog.Warn("scan: bad metadata.json", "dir", u.dir, "err", err)
		return nil
	}
	return &m
}

// writeBookSidecars records folder art and album.nfo files for a book library.
func (s *Scanner) writeBookSidecars(ctx context.Context, lib dbq.Library, sidecars []string) error {
	rows, err := s.q.FileOwners(ctx, dbq.FileOwnersParams{LibraryID: lib.ID, Kind: media.Part})
	if err != nil {
		return err
	}
	owners := ownersByDir(rows, lib.Paths)
	arts, nfos := matchMusicSidecars(sidecars, owners)
	arts = append(arts, namedBookArt(sidecars, owners)...)
	ids := map[string]uuid.UUID{}
	for _, a := range arts {
		ids[a.key] = uuid.MustParse(a.key)
	}
	for _, n := range nfos {
		ids[n.key] = uuid.MustParse(n.key)
	}
	if err := s.writeLocalImages(ctx, lib, arts, ids); err != nil {
		return err
	}
	if !lib.Options.ReadNFO {
		return nil
	}
	return s.writeNFO(ctx, lib.ID, nfos, ids)
}

// namedBookArt takes a folder's only image as the book's cover when its name
// is not a conventional one, as with "Killing Reagan.jpg". Conventional names
// (cover, folder) are matched elsewhere and rank higher.
func namedBookArt(sidecars []string, owners map[string]*dirOwners) []localArt {
	images := map[string][]string{}
	for _, p := range sidecars {
		switch strings.ToLower(filepath.Ext(p)) {
		case ".jpg", ".jpeg", ".png", ".webp":
			images[filepath.Dir(p)] = append(images[filepath.Dir(p)], p)
		}
	}
	var out []localArt
	for dir, list := range images {
		o := owners[dir]
		if o == nil || len(list) != 1 {
			continue
		}
		if book, ok := only(o.albums); ok {
			out = append(out, localArt{key: book.String(), kind: media.ImagePrimary, path: list[0]})
		}
	}
	return out
}
