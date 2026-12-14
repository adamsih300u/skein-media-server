package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// ListItems lists items. With libraryId and no parent it returns the
// library's top level (movies, or series).
func (s *Server) ListItems(ctx context.Context, req apitypes.ListItemsRequestObject) (apitypes.ListItemsResponseObject, error) {
	p := req.Params
	q := catalog.Query{LibraryID: p.LibraryId, ParentID: p.ParentId, SeriesID: p.SeriesId, BookSeriesID: p.BookSeriesId, PersonID: p.PersonId}
	if p.Kinds != nil {
		for _, k := range *p.Kinds {
			q.Kinds = append(q.Kinds, media.ItemKind(k))
		}
	}
	q.TopLevel = p.LibraryId != nil && p.ParentId == nil && p.SeriesId == nil && p.BookSeriesId == nil && len(q.Kinds) == 0
	if p.Search != nil {
		q.Search = *p.Search
	}
	q.Played, q.Favorite = p.Played, p.Favorite
	if p.Sort != nil {
		q.Sort = catalog.SortField(*p.Sort)
	}
	q.Desc = p.Desc != nil && *p.Desc
	if p.Offset != nil {
		q.Offset = *p.Offset
	}
	q.Limit = 100
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	if p.Folder != nil && p.LibraryId != nil {
		dirs, err := s.Catalog.FolderDirs(ctx, *p.LibraryId, *p.Folder)
		if errors.Is(err, catalog.ErrNotFound) || errors.Is(err, catalog.ErrInvalid) {
			return apitypes.ListItems200JSONResponse{Items: []apitypes.Item{}}, nil
		}
		if err != nil {
			return nil, err
		}
		q.Dirs = dirs
	}
	page, err := s.Catalog.Items(ctx, q)
	if err != nil {
		return nil, err
	}
	tags, err := s.Art.Tags(ctx, page.Items)
	if err != nil {
		return nil, err
	}
	out := apitypes.ListItems200JSONResponse{Total: page.Total, Items: make([]apitypes.Item, len(page.Items))}
	for i, it := range page.Items {
		out.Items[i] = itemBody(it, tags[it.ID], page.UserData[it.ID])
		if n, ok := page.ChildCount[it.ID]; ok {
			out.Items[i].ChildCount = &n
		}
	}
	return out, s.nameParents(ctx, page.Items, out.Items)
}

// GetItem returns one item with its streams.
func (s *Server) GetItem(ctx context.Context, req apitypes.GetItemRequestObject) (apitypes.GetItemResponseObject, error) {
	it, err := s.Catalog.Item(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetItem404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	tags, err := s.Art.Tags(ctx, []catalog.Item{it})
	if err != nil {
		return nil, err
	}
	ud, err := s.Catalog.UserData(ctx, []catalog.Item{it})
	if err != nil {
		return nil, err
	}
	meta, err := s.Catalog.Metadata(ctx, []catalog.Item{it})
	if err != nil {
		return nil, err
	}
	music, err := s.Catalog.MusicInfo(ctx, []catalog.Item{it})
	if err != nil {
		return nil, err
	}
	d := detailBody(it, tags[it.ID], ud[it.ID], meta[it.ID], isAdmin(ctx))
	if err := s.linkCast(ctx, d.Metadata); err != nil {
		return nil, err
	}
	named := make([]apitypes.Item, 1)
	if err := s.nameParents(ctx, []catalog.Item{it}, named); err != nil {
		return nil, err
	}
	d.SeriesName, d.ArtistName = named[0].SeriesName, named[0].ArtistName
	if d.LanguageFilter, err = s.itemFilterMark(ctx, it); err != nil {
		return nil, err
	}
	if it.Kind == media.Movie || it.Kind == media.Episode {
		files, err := s.Catalog.Versions(ctx, it.ID)
		if err != nil {
			return nil, err
		}
		d.Versions = versionsBody(files, isAdmin(ctx))
	}
	mi, ok := music[it.ID]
	d.Music = musicBody(mi, ok)
	books, err := s.Catalog.BookDetails(ctx, []catalog.Item{it})
	if err != nil {
		return nil, err
	}
	if b, ok := books[it.ID]; ok {
		d.Book = bookBody(b)
	}
	return apitypes.GetItem200JSONResponse(d), nil
}
