package scanstore

import (
	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

func kindOf(k apitypes.ItemKind) media.ItemKind { return media.ItemKind(k) }

// id returns the ID the batch saved or looked up for key.
func (w *batch) id(key string) (uuid.UUID, error) {
	p, err := w.ref(&key)
	if err != nil {
		return uuid.Nil, err
	}
	return *p, nil
}

// details saves track and group tags. They name items and folders by key.
func (w *batch) details(b apitypes.ScannerBatch) error {
	for _, g := range b.GroupInfos {
		id, err := w.id(g.FolderKey)
		if err != nil {
			return err
		}
		err = w.q.UpsertGroupInfo(w.ctx, dbq.UpsertGroupInfoParams{
			ItemID: id, LibraryID: w.lib, Artist: g.Artist, AlbumArtist: g.AlbumArtist, Album: g.Album,
			Genres: nonNil(g.Genres), Compilation: g.Compilation, MbidAlbum: g.MbidAlbum, MbidArtist: g.MbidArtist,
			RgAlbumGain: g.RgAlbumGain, RgAlbumPeak: g.RgAlbumPeak,
		})
		if err != nil {
			return err
		}
	}
	infos := make([]dbq.UpsertTrackInfoParams, 0, len(b.TrackInfos))
	for _, t := range b.TrackInfos {
		id, err := w.id(t.ItemKey)
		if err != nil {
			return err
		}
		infos = append(infos, dbq.UpsertTrackInfoParams{
			ItemID: id, LibraryID: w.lib, Artist: t.Artist, AlbumArtist: t.AlbumArtist, Album: t.Album,
			Genres: nonNil(t.Genres), Compilation: t.Compilation, DiscTotal: t.DiscTotal, TrackTotal: t.TrackTotal,
			Mbid: t.Mbid, MbidAlbum: t.MbidAlbum, MbidArtist: t.MbidArtist,
			RgTrackGain: t.RgTrackGain, RgTrackPeak: t.RgTrackPeak, RgAlbumGain: t.RgAlbumGain, RgAlbumPeak: t.RgAlbumPeak,
		})
	}
	return execBatch(w.q.UpsertTrackInfo(w.ctx, infos).Exec)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// bookIDs resolves the books of a batch, so their old chapters and series links can go.
func (w *batch) bookIDs(books []apitypes.ScannerBook) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(books))
	for _, b := range books {
		id, err := w.id(b.FolderKey)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// books saves book details, chapters and series links. Chapters are numbered
// in the order sent, per book.
func (w *batch) books(books []apitypes.ScannerBook) error {
	var chapters []dbq.InsertBookChapterParams
	var links []dbq.InsertBookSeriesLinkParams
	for _, b := range books {
		book, err := w.id(b.FolderKey)
		if err != nil {
			return err
		}
		err = w.q.UpsertBookInfo(w.ctx, dbq.UpsertBookInfoParams{
			ItemID: book, LibraryID: w.lib, Author: b.Author, Narrator: b.Narrator, Subtitle: b.Subtitle,
			Publisher: b.Publisher, Description: b.Description, Language: b.Language,
			Isbn: b.Isbn, Asin: b.Asin, Genres: nonNil(b.Genres),
		})
		if err != nil {
			return err
		}
		for n, c := range b.Chapters {
			part, err := w.id(c.PartKey)
			if err != nil {
				return err
			}
			chapters = append(chapters, dbq.InsertBookChapterParams{
				BookID: book, Idx: int32(n), LibraryID: w.lib, PartID: part,
				Title: c.Title, StartMs: c.StartMs, EndMs: c.EndMs, BookStartMs: c.BookStartMs,
			})
		}
		for _, ref := range b.Series {
			series, err := w.q.UpsertBookSeries(w.ctx, dbq.UpsertBookSeriesParams{
				ID: uuid.Must(uuid.NewV7()), LibraryID: w.lib, Name: ref.Name, SortName: media.SortName(ref.Name),
			})
			if err != nil {
				return err
			}
			links = append(links, dbq.InsertBookSeriesLinkParams{
				BookID: book, SeriesID: series, LibraryID: w.lib, Sequence: ref.Sequence, SortSeq: ref.SortSeq,
			})
		}
	}
	if err := execBatch(w.q.InsertBookChapter(w.ctx, chapters).Exec); err != nil {
		return err
	}
	return execBatch(w.q.InsertBookSeriesLink(w.ctx, links).Exec)
}
