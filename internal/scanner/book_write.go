package scanner

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// bookWriter saves books with their authors, parts, chapters and series.
type bookWriter struct {
	st    scanstore.Store
	lib   uuid.UUID
	known map[string]existing
}

// write saves books in one batch and returns the covers still to extract.
func (w *bookWriter) write(ctx context.Context, books []plannedBook) ([]coverJob, error) {
	b := newBatch()
	authors := map[string]bool{}
	for _, bk := range books {
		author, book := authorKey(bk.author), bookKey(bk.dir)
		if !authors[author] {
			authors[author] = true
			b.Folders = append(b.Folders, apitypes.ScannerFolder{
				Id: w.itemID(author), Key: author, Kind: apitypes.ItemKind(media.Author), Name: bk.author, SortName: sortName(bk.author),
			})
		}
		dir, parent := bk.dir, author
		b.Folders = append(b.Folders, apitypes.ScannerFolder{
			Id: w.itemID(book), Key: book, ParentKey: &parent, Kind: apitypes.ItemKind(media.Book), Path: &dir,
			Name: bk.title, SortName: sortName(bk.title), Year: bk.year, IndexNumber: bk.index,
		})
		for n, p := range bk.parts {
			b.Items = append(b.Items, partItem(w.itemID(p.path), book, author, n, p))
		}
		b.Books = append(b.Books, bookDetail(book, bk))
	}
	folders, err := w.st.WriteBatch(ctx, w.lib, b)
	if err != nil {
		return nil, err
	}
	var covers []coverJob
	for _, bk := range books {
		if job, ok := coverOf(folders[bookKey(bk.dir)], bk); ok {
			covers = append(covers, job)
		}
	}
	return covers, nil
}

func (w *bookWriter) itemID(key string) uuid.UUID {
	if old, ok := w.known[key]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

func partItem(id uuid.UUID, bookKey, authorKey string, n int, p plannedPart) apitypes.ScannerMedia {
	order := int32(n + 1)
	m := apitypes.ScannerMedia{
		Id: id, Kind: apitypes.ItemKind(media.Part), Key: p.path, ParentKey: &bookKey, SeriesKey: &authorKey, Path: &p.path,
		Name: p.name, SortName: sortName(p.name), IndexNumber: &order,
		SizeBytes: &p.size, Mtime: &p.mtime, DurationMs: p.r.durationMs,
		Container: container(p.path), Streams: p.r.streams,
	}
	if m.Streams == nil {
		m.Streams = media.Streams{}
	}
	return m
}

func bookDetail(folderKey string, b plannedBook) apitypes.ScannerBook {
	d := b.info
	out := apitypes.ScannerBook{
		FolderKey: folderKey, Author: d.Author, Narrator: b.narrator, Subtitle: d.Subtitle,
		Publisher: d.Publisher, Description: d.Description, Language: d.Language,
		Isbn: d.ISBN, Asin: d.ASIN, Genres: nonNil(d.Genres),
		Chapters: []apitypes.ScannerChapter{}, Series: []apitypes.ScannerSeriesRef{},
	}
	for _, c := range b.chapters {
		out.Chapters = append(out.Chapters, apitypes.ScannerChapter{
			PartKey: b.parts[c.part].path, Title: c.title, StartMs: c.startMs, EndMs: c.endMs, BookStartMs: c.bookStartMs,
		})
	}
	for _, ref := range b.series {
		out.Series = append(out.Series, apitypes.ScannerSeriesRef{Name: ref.Name, Sequence: ref.Sequence, SortSeq: ref.SortSeq()})
	}
	return out
}

func coverOf(book uuid.UUID, b plannedBook) (coverJob, bool) {
	for _, p := range b.parts {
		if p.r.coverCodec != "" {
			return coverJob{album: book, path: p.path, codec: p.r.coverCodec}, true
		}
	}
	return coverJob{}, false
}
