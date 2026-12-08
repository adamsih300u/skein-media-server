package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// GetItemEdit returns an item's editable values.
func (s *Server) GetItemEdit(ctx context.Context, req apitypes.GetItemEditRequestObject) (apitypes.GetItemEditResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetItemEdit403JSONResponse(errBody(adminOnly)), nil
	}
	ed, err := s.Catalog.Editor(manage(ctx), req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetItemEdit404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetItemEdit200JSONResponse(editorBody(ed)), nil
}

// SetItemEdit replaces an item's edits.
func (s *Server) SetItemEdit(ctx context.Context, req apitypes.SetItemEditRequestObject) (apitypes.SetItemEditResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetItemEdit403JSONResponse(errBody(adminOnly)), nil
	}
	ed, err := s.Catalog.SetEdit(manage(ctx), req.Id, editFrom(*req.Body))
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.SetItemEdit404JSONResponse(errBody("item not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.SetItemEdit400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetItemEdit200JSONResponse(editorBody(ed)), nil
}

func editFrom(b apitypes.ItemEdit) media.ItemEdit {
	e := media.ItemEdit{Name: b.Name, SortName: b.SortName, MetadataEdit: media.MetadataEdit{
		Overview: b.Overview, Tagline: b.Tagline, Genres: b.Genres, Studio: b.Studio,
		Rating: b.Rating, ContentRating: b.ContentRating, Premiered: b.Premiered,
	}}
	if b.Year != nil {
		y := int32(*b.Year)
		e.Year = &y
	}
	return e
}

func editBody(e media.ItemEdit) apitypes.ItemEdit {
	return apitypes.ItemEdit{
		Name: e.Name, SortName: e.SortName, Year: intp(e.Year), Overview: e.Overview, Tagline: e.Tagline,
		Genres: e.Genres, Studio: e.Studio, Rating: e.Rating, ContentRating: e.ContentRating, Premiered: e.Premiered,
	}
}

func editorBody(ed catalog.ItemEditor) apitypes.ItemEditor {
	files := make([]apitypes.ItemEditorFromFiles, len(ed.FromFiles)) // never null
	for i, f := range ed.FromFiles {
		files[i] = apitypes.ItemEditorFromFiles(f)
	}
	return apitypes.ItemEditor{Current: editBody(ed.Current), Edited: editBody(ed.Edited), FromFiles: files, NfoWarning: optional(ed.NFOWarning)}
}
