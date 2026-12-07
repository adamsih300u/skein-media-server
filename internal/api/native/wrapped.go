package native

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/insights"
)

func wrappedEntries(list []catalog.WrappedEntry) []apitypes.WrappedEntry {
	out := make([]apitypes.WrappedEntry, len(list))
	for i, e := range list {
		out[i] = apitypes.WrappedEntry{Id: e.ID, Name: e.Name, ArtId: e.ArtID, Detail: e.Detail, Plays: e.Plays}
	}
	return out
}

func wrappedInsightList(list []insights.Insight) []apitypes.WrappedInsight {
	out := make([]apitypes.WrappedInsight, len(list))
	for i, in := range list {
		out[i] = apitypes.WrappedInsight{Id: in.ID, Title: in.Title, Headline: in.Headline, Detail: in.Detail, Strength: in.Strength}
		if in.ArtID != uuid.Nil {
			out[i].ArtId = &in.ArtID
		}
	}
	return out
}

func wrappedBody(w catalog.Wrapped) apitypes.Wrapped {
	out := apitypes.Wrapped{
		Year: w.Year, Years: append([]int{}, w.Years...), Plays: w.Plays, Minutes: w.Minutes,
		ActiveDays: w.ActiveDays, LongestStreak: w.LongestStreak,
		Kinds:    make([]apitypes.WrappedKind, len(w.Kinds)),
		Tracks:   wrappedEntries(w.Tracks),
		Albums:   wrappedEntries(w.Albums),
		Artists:  wrappedEntries(w.Artists),
		Screen:   wrappedEntries(w.Screen),
		Books:    wrappedEntries(w.Books),
		Genres:   make([]apitypes.WrappedGenre, len(w.Genres)),
		Insights: wrappedInsightList(w.Insights),
	}
	for i, k := range w.Kinds {
		out.Kinds[i] = apitypes.WrappedKind{Kind: k.Kind, Plays: k.Plays, Items: k.Items, Minutes: k.TotalMs / 60000}
	}
	for i, g := range w.Genres {
		out.Genres[i] = apitypes.WrappedGenre{Name: g.Name, Plays: g.Plays}
	}
	if w.Busiest.Plays > 0 {
		out.BusiestDay = &apitypes.WrappedBusiestDay{Date: openapi_types.Date{Time: w.Busiest.Day}, Plays: w.Busiest.Plays}
	}
	return out
}

// GetWrapped sums up the caller's plays for a year.
func (s *Server) GetWrapped(ctx context.Context, req apitypes.GetWrappedRequestObject) (apitypes.GetWrappedResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	pr, err := s.Auth.Preferences(ctx, p)
	if err != nil {
		return nil, err
	}
	if !pr.Wrapped {
		return apitypes.GetWrapped403JSONResponse(errBody("Wrapped is turned off in your preferences")), nil
	}
	tz := val(req.Params.Tz)
	if tz == "" {
		tz = "UTC"
	}
	year := val(req.Params.Year)
	if year == 0 {
		year = time.Now().Year()
	}
	w, err := s.Catalog.Wrapped(ctx, year, tz)
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.GetWrapped400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetWrapped200JSONResponse(wrappedBody(w)), nil
}
