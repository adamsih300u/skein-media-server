package native

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/appearance"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/userlook"
)

// GetUserAppearance returns the caller's theme, chooser and layout.
func (s *Server) GetUserAppearance(ctx context.Context, _ apitypes.GetUserAppearanceRequestObject) (apitypes.GetUserAppearanceResponseObject, error) {
	body, err := s.userAppearanceBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetUserAppearance200JSONResponse(body), nil
}

// SetUserAppearance saves the caller's theme, chooser and layout.
func (s *Server) SetUserAppearance(ctx context.Context, req apitypes.SetUserAppearanceRequestObject) (apitypes.SetUserAppearanceResponseObject, error) {
	b := req.Body
	look := userlook.Look{Theme: b.Theme, Chooser: userlook.Chooser(b.LibraryChooser), RecentlyAddedAll: b.RecentlyAddedAll}
	for _, e := range b.Libraries {
		row := e.HomeRow
		look.Libraries = append(look.Libraries, userlook.Entry{LibraryID: e.LibraryId, Hidden: e.Hidden, HomeRow: &row})
	}
	look.Captions = &userlook.Captions{
		Position: b.Captions.Position, Size: string(b.Captions.Size),
		Background: string(b.Captions.Background), Color: string(b.Captions.Color),
	}
	p, _ := auth.FromContext(ctx)
	if raw, err := s.Auth.Look(ctx, p); err == nil {
		look.CaptionsOn = userlook.Parse(raw).CaptionsOn
	}
	themeOK := func(id string) bool { _, ok := appearance.ThemeByID(id); return ok }
	if err := look.Validate(themeOK); err != nil {
		return apitypes.SetUserAppearance400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	raw, err := look.JSON()
	if err != nil {
		return nil, err
	}
	if err := s.Auth.SetLook(ctx, p, raw); err != nil {
		return nil, err
	}
	body, err := s.userAppearanceBody(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SetUserAppearance200JSONResponse(body), nil
}

func (s *Server) userAppearanceBody(ctx context.Context) (apitypes.UserAppearance, error) {
	libs, err := s.ownLibraries(ctx)
	if err != nil {
		return apitypes.UserAppearance{}, err
	}
	look, slots, err := userlook.Arrange(ctx, s.Auth, libs)
	if err != nil {
		return apitypes.UserAppearance{}, err
	}
	set, err := s.Appearance.Get(ctx)
	if err != nil {
		return apitypes.UserAppearance{}, err
	}
	effective := set.Theme
	if _, ok := appearance.ThemeByID(look.Theme); ok && look.Theme != "" {
		effective = look.Theme
	}
	names := map[uuid.UUID]string{}
	for _, l := range libs {
		names[l.ID] = l.Name
	}
	out := apitypes.UserAppearance{
		Theme: look.Theme, EffectiveTheme: effective, LibraryChooser: apitypes.LibraryChooser(look.Chooser),
		RecentlyAddedAll: look.RecentlyAddedAll, Libraries: make([]apitypes.LibraryLayout, len(slots)),
	}
	c := look.CaptionStyle()
	out.Captions = apitypes.CaptionStyle{
		Position: c.Position, Size: apitypes.CaptionStyleSize(c.Size),
		Background: apitypes.CaptionStyleBackground(c.Background), Color: apitypes.CaptionStyleColor(c.Color),
	}
	for i, sl := range slots {
		name := names[sl.LibraryID]
		out.Libraries[i] = apitypes.LibraryLayout{LibraryId: sl.LibraryID, Name: &name, Hidden: sl.Hidden, HomeRow: sl.HomeRow}
		if sl.LibraryID == catalog.CollectionsLibraryID {
			none := true
			out.Libraries[i].HomeRow, out.Libraries[i].NoHomeRow = false, &none
		}
	}
	return out, nil
}
