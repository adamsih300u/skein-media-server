package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/appearance"
)

// GetAppearance is public so the sign-in page can wear the theme too.
func (s *Server) GetAppearance(ctx context.Context, _ apitypes.GetAppearanceRequestObject) (apitypes.GetAppearanceResponseObject, error) {
	body, err := s.appearanceBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetAppearance200JSONResponse(body), nil
}

// SetAppearance changes the theme and tile style for every client.
func (s *Server) SetAppearance(ctx context.Context, req apitypes.SetAppearanceRequestObject) (apitypes.SetAppearanceResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetAppearance403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Appearance.Set(ctx, appearance.Settings{
		Theme: req.Body.Theme, LibraryTiles: appearance.TileStyle(req.Body.LibraryTiles),
	})
	if errors.Is(err, appearance.ErrInvalid) {
		return apitypes.SetAppearance400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	body, err := s.appearanceBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SetAppearance200JSONResponse(body), nil
}

func (s *Server) appearanceBody(ctx context.Context) (apitypes.Appearance, error) {
	set, err := s.Appearance.Get(ctx)
	if err != nil {
		return apitypes.Appearance{}, err
	}
	all := appearance.Themes()
	themes := make([]apitypes.Theme, len(all))
	for i, t := range all {
		p := t.Palette
		themes[i] = apitypes.Theme{Id: t.ID, Name: t.Name, Palette: apitypes.Palette{
			Bg: p.Bg, Panel: p.Panel, Line: p.Line, Text: p.Text, Muted: p.Muted,
			Accent: p.Accent, AccentText: p.AccentText, Tiles: p.Tiles,
		}}
	}
	return apitypes.Appearance{
		Settings: apitypes.AppearanceSettings{Theme: set.Theme, LibraryTiles: apitypes.TileStyle(set.LibraryTiles)},
		Themes:   themes,
	}, nil
}
