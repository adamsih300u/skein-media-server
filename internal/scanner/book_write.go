package scanner

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// bookWriter persists planned books with their authors, parts, series and chapters.
type bookWriter struct {
	q     *dbq.Queries
	pool  *pgxpool.Pool
	lib   uuid.UUID
	known map[string]existing
}

// write commits one chunk of books in a single transaction and returns the
// embedded covers its books may use.
func (w *bookWriter) write(ctx context.Context, books []plannedBook) ([]coverJob, error) {
	var covers []coverJob
	err := pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		covers = covers[:0]
		q := w.q.WithTx(tx)
		authors := map[string]uuid.UUID{}
		ids := make([]uuid.UUID, len(books))
		for i, b := range books {
			author, err := w.author(ctx, q, b.author, authors)
			if err != nil {
				return err
			}
			if ids[i], err = w.book(ctx, q, b, author); err != nil {
				return err
			}
		}
		// What a book says about itself is replaced wholesale on every scan.
		if err := q.DeleteBookChapters(ctx, ids); err != nil {
			return err
		}
		if err := q.DeleteBookSeriesLinks(ctx, ids); err != nil {
			return err
		}
		var media_ []dbq.UpsertMediaParams
		var chapters []dbq.InsertBookChapterParams
		var links []dbq.InsertBookSeriesLinkParams
		for i, b := range books {
			author := authors[authorKey(b.author)]
			partIDs := make([]uuid.UUID, len(b.parts))
			for n, p := range b.parts {
				partIDs[n] = w.partID(p.path)
				media_ = append(media_, partParams(w.lib, partIDs[n], ids[i], author, n, p))
			}
			if err := q.UpsertBookInfo(ctx, bookInfoParams(w.lib, ids[i], b)); err != nil {
				return err
			}
			for _, c := range b.chapters {
				chapters = append(chapters, dbq.InsertBookChapterParams{
					BookID: ids[i], Idx: int32(len(chapters)), LibraryID: w.lib, PartID: partIDs[c.part],
					Title: c.title, StartMs: c.startMs, EndMs: c.endMs, BookStartMs: c.bookStartMs,
				})
			}
			bl, err := w.seriesLinks(ctx, q, ids[i], b)
			if err != nil {
				return err
			}
			links = append(links, bl...)
			if job, ok := coverOf(ids[i], b); ok {
				covers = append(covers, job)
			}
		}
		fixChapterIndexes(chapters)
		if err := execBatch(q.UpsertMedia(ctx, media_).Exec); err != nil {
			return err
		}
		if err := execBatch(q.InsertBookChapter(ctx, chapters).Exec); err != nil {
			return err
		}
		return execBatch(q.InsertBookSeriesLink(ctx, links).Exec)
	})
	return covers, err
}

// fixChapterIndexes numbers chapters 0..n-1 within each book. They arrive
// numbered across the whole chunk.
func fixChapterIndexes(cs []dbq.InsertBookChapterParams) {
	var prev uuid.UUID
	var n int32
	for i := range cs {
		if cs[i].BookID != prev {
			prev, n = cs[i].BookID, 0
		}
		cs[i].Idx = n
		n++
	}
}

func (w *bookWriter) partID(path string) uuid.UUID {
	if old, ok := w.known[path]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

func (w *bookWriter) itemID(key string) uuid.UUID {
	if old, ok := w.known[key]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

func (w *bookWriter) author(ctx context.Context, q *dbq.Queries, name string, seen map[string]uuid.UUID) (uuid.UUID, error) {
	key := authorKey(name)
	if id, ok := seen[key]; ok {
		return id, nil
	}
	id, err := q.UpsertFolder(ctx, dbq.UpsertFolderParams{
		ID: w.itemID(key), LibraryID: w.lib, Kind: media.Author, Key: key, Name: name, SortName: sortName(name),
	})
	if err == nil {
		seen[key] = id
	}
	return id, err
}

func (w *bookWriter) book(ctx context.Context, q *dbq.Queries, b plannedBook, author uuid.UUID) (uuid.UUID, error) {
	key := bookKey(b.dir)
	dir := b.dir
	return q.UpsertFolder(ctx, dbq.UpsertFolderParams{
		ID: w.itemID(key), LibraryID: w.lib, ParentID: &author, SeriesID: &author, Kind: media.Book, Key: key,
		Path: &dir, Name: b.title, SortName: sortName(b.title), Year: b.year, IndexNumber: b.index,
	})
}

// seriesLinks resolves a book's series to ids, creating series as needed.
func (w *bookWriter) seriesLinks(ctx context.Context, q *dbq.Queries, book uuid.UUID, b plannedBook) ([]dbq.InsertBookSeriesLinkParams, error) {
	var out []dbq.InsertBookSeriesLinkParams
	for _, ref := range b.series {
		id, err := q.UpsertBookSeries(ctx, dbq.UpsertBookSeriesParams{
			ID: uuid.Must(uuid.NewV7()), LibraryID: w.lib, Name: ref.Name, SortName: sortName(ref.Name),
		})
		if err != nil {
			return nil, err
		}
		out = append(out, dbq.InsertBookSeriesLinkParams{
			BookID: book, SeriesID: id, LibraryID: w.lib, Sequence: ref.Sequence, SortSeq: ref.SortSeq(),
		})
	}
	return out, nil
}

func partParams(lib, id, book, author uuid.UUID, n int, p plannedPart) dbq.UpsertMediaParams {
	order := int32(n + 1)
	m := dbq.UpsertMediaParams{
		ID: id, LibraryID: lib, ParentID: &book, SeriesID: &author, Kind: media.Part,
		Key: p.path, Path: &p.path, Name: p.name, SortName: sortName(p.name), IndexNumber: &order,
		SizeBytes: &p.size, Mtime: &p.mtime, DurationMs: p.r.durationMs,
		Container: container(p.path), Streams: p.r.streams,
	}
	if m.Streams == nil {
		m.Streams = media.Streams{}
	}
	return m
}

func bookInfoParams(lib, id uuid.UUID, b plannedBook) dbq.UpsertBookInfoParams {
	d := b.info
	return dbq.UpsertBookInfoParams{
		ItemID: id, LibraryID: lib, Author: d.Author, Narrator: b.narrator, Subtitle: d.Subtitle,
		Publisher: d.Publisher, Description: d.Description, Language: d.Language,
		Isbn: d.ISBN, Asin: d.ASIN, Genres: nonNil(d.Genres),
	}
}

// coverOf is the first part with embedded art, which can stand in for the
// book's cover until folder art is found.
func coverOf(book uuid.UUID, b plannedBook) (coverJob, bool) {
	for _, p := range b.parts {
		if p.r.coverCodec != "" {
			return coverJob{album: book, path: p.path, codec: p.r.coverCodec}, true
		}
	}
	return coverJob{}, false
}
