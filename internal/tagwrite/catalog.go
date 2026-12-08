package tagwrite

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// catalog follows the written files: drops the edits that would mask them and
// keeps a renamed album's identity.
func (w *Worker) catalog(ctx context.Context, item dbq.Item, e media.MusicEdit, written []dbq.TagTargetsRow, wholeAlbum bool, artist string) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		// Read before the edits are dropped: items shows edited values.
		current, err := FileValues(ctx, q, item)
		if err != nil {
			return err
		}
		if err := dropMasked(ctx, q, item, e, written); err != nil {
			return err
		}
		if !wholeAlbum {
			return nil
		}
		return renameAlbum(ctx, q, item, e, current, artist)
	})
}

// renameAlbum sets what a rescan only ever adds to: an album's year only
// moves earlier there, and its genres are a union.
func renameAlbum(ctx context.Context, q *dbq.Queries, item dbq.Item, e media.MusicEdit, current Values, artist string) error {
	info, err := q.GetMusicInfoRow(ctx, item.ID)
	if err != nil {
		return err
	}
	name, year, genres, comp := info.Album, current.Year, info.Genres, info.Compilation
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
		ID: item.ID, NewKey: media.AlbumKey(artist, name, info.MbidAlbum), Name: name, SortName: media.SortName(name), Year: year, // the rescan applies a sort tag
	}); err != nil {
		return err
	}
	return q.SetAlbumInfo(ctx, dbq.SetAlbumInfoParams{ItemID: item.ID, Album: name, Genres: genres, Compilation: comp})
}
