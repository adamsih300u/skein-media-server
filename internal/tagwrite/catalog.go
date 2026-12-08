package tagwrite

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// catalog follows the written files: drops masking edits, keeps a renamed
// album's identity, and queues the scan that rereads the files.
func (w *Worker) catalog(ctx context.Context, item dbq.Item, e media.MusicEdit, written []dbq.TagTargetsRow, wholeAlbum bool, artist string) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		ids := []uuid.UUID{item.ID}
		for _, t := range written {
			ids = append(ids, t.ID)
		}
		if err := q.DropItemEdits(ctx, ids); err != nil {
			return err
		}
		if wholeAlbum {
			if err := renameAlbum(ctx, q, item, e, artist); err != nil {
				return err
			}
		}
		return q.EnqueueScan(ctx, dbq.EnqueueScanParams{LibraryID: item.LibraryID})
	})
}

// renameAlbum sets what a rescan only ever adds to: an album's year only
// moves earlier there, and its genres are a union.
func renameAlbum(ctx context.Context, q *dbq.Queries, item dbq.Item, e media.MusicEdit, artist string) error {
	info, err := q.GetMusicInfoRow(ctx, item.ID)
	if err != nil {
		return err
	}
	name, year, genres, comp := item.Name, item.Year, info.Genres, info.Compilation
	if e.Album != nil {
		name = *e.Album
	}
	if e.AlbumArtist != nil {
		artist = *e.AlbumArtist
	}
	if e.Year != nil {
		year = e.Year
	}
	if e.Genres != nil {
		genres = *e.Genres
	}
	if e.Compilation != nil {
		comp = *e.Compilation
	}
	if err := q.RenameAlbum(ctx, dbq.RenameAlbumParams{
		ID: item.ID, NewKey: media.AlbumKey(artist, name, info.MbidAlbum), Name: name, SortName: media.SortName(name), Year: year,
	}); err != nil {
		return err
	}
	return q.SetAlbumInfo(ctx, dbq.SetAlbumInfoParams{ItemID: item.ID, Album: name, Genres: genres, Compilation: comp})
}
