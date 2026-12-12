package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langcode"
)

// GetRecommendTargets lists who the caller may recommend an item to.
func (s *Server) GetRecommendTargets(ctx context.Context, req apitypes.GetRecommendTargetsRequestObject) (apitypes.GetRecommendTargetsResponseObject, error) {
	t, err := s.Catalog.RecommendTargets(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetRecommendTargets404JSONResponse(errBody("item not found")), nil
	}
	if err != nil {
		return nil, err
	}
	out := apitypes.RecommendTargets{
		Candidates: make([]apitypes.Recipient, len(t.Candidates)),
		Sent:       make([]apitypes.SentRecommendation, len(t.Sent)),
	}
	for i, c := range t.Candidates {
		out.Candidates[i] = recipientBody(c)
	}
	for i, r := range t.Sent {
		out.Sent[i] = apitypes.SentRecommendation{Id: r.ID, To: recipientBody(r.To), Note: r.Note, CreatedAt: r.CreatedAt}
	}
	return apitypes.GetRecommendTargets200JSONResponse(out), nil
}

// RecommendItem sends an item to another user.
func (s *Server) RecommendItem(ctx context.Context, req apitypes.RecommendItemRequestObject) (apitypes.RecommendItemResponseObject, error) {
	note := ""
	if req.Body.Note != nil {
		note = *req.Body.Note
	}
	err := s.Catalog.Recommend(ctx, req.Id, req.Body.ToUser, note)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.RecommendItem404JSONResponse(errBody("item or recipient not found")), nil
	case errors.Is(err, catalog.ErrNoteTooLong):
		return apitypes.RecommendItem400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, catalog.ErrRateLimited):
		return apitypes.RecommendItem429JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.RecommendItem204Response{}, nil
}

// ListRecommendations returns what others have recommended to the caller.
func (s *Server) ListRecommendations(ctx context.Context, req apitypes.ListRecommendationsRequestObject) (apitypes.ListRecommendationsResponseObject, error) {
	page, err := s.Catalog.Recommendations(ctx, val(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	items := make([]catalog.Item, len(page.Items))
	for i, r := range page.Items {
		items[i] = r.Item
	}
	tags, err := s.Art.Tags(ctx, items)
	if err != nil {
		return nil, err
	}
	bodies := make([]apitypes.Item, len(page.Items))
	for i, r := range page.Items {
		bodies[i] = itemBody(r.Item, tags[r.Item.ID], page.UserData[r.Item.ID])
	}
	if err := s.nameParents(ctx, items, bodies); err != nil {
		return nil, err
	}
	out := apitypes.ListRecommendations200JSONResponse{Items: make([]apitypes.Recommendation, len(page.Items))}
	for i, r := range page.Items {
		out.Items[i] = apitypes.Recommendation{Id: r.ID, From: r.From, Note: r.Note, CreatedAt: r.CreatedAt, Item: bodies[i], PartyId: partyRef(r.PartyID)}
	}
	return out, nil
}

// EndRecommendation dismisses a recommendation to the caller, or withdraws
// one they sent.
func (s *Server) EndRecommendation(ctx context.Context, req apitypes.EndRecommendationRequestObject) (apitypes.EndRecommendationResponseObject, error) {
	err := s.Catalog.Unrecommend(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.EndRecommendation404JSONResponse(errBody("recommendation not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.EndRecommendation204Response{}, nil
}

// GetPreferences returns the caller's settings.
func (s *Server) GetPreferences(ctx context.Context, _ apitypes.GetPreferencesRequestObject) (apitypes.GetPreferencesResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	pr, err := s.Auth.Preferences(ctx, p)
	if err != nil {
		return nil, err
	}
	return apitypes.GetPreferences200JSONResponse(preferencesBody(pr)), nil
}

// SetPreferences saves the caller's settings.
func (s *Server) SetPreferences(ctx context.Context, req apitypes.SetPreferencesRequestObject) (apitypes.SetPreferencesResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	next := auth.Preferences{AcceptRecommendations: req.Body.AcceptRecommendations, Wrapped: req.Body.Wrapped}
	if lang := req.Body.AudioLanguage; lang != nil && *lang != "" && langcode.Canon(*lang) != *lang {
		return apitypes.SetPreferences400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("unknown audio language: choose one from audioLanguageChoices"))}, nil
	}
	if d := req.Body.ContinueDays; d != nil && !catalog.ValidContinueDays(*d) {
		return apitypes.SetPreferences400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("unknown continueDays: choose one from continueDaysChoices"))}, nil
	}
	cur, err := s.Auth.Preferences(ctx, p) // a field the client leaves out keeps what is stored
	if err != nil {
		return nil, err
	}
	next.AudioLanguage, next.ContinueDays = cur.AudioLanguage, cur.ContinueDays
	if req.Body.AudioLanguage != nil {
		next.AudioLanguage = *req.Body.AudioLanguage
	}
	if req.Body.ContinueDays != nil {
		next.ContinueDays = *req.Body.ContinueDays
	}
	pr, err := s.Auth.SetPreferences(ctx, p, next)
	if err != nil {
		return nil, err
	}
	return apitypes.SetPreferences200JSONResponse(preferencesBody(pr)), nil
}

func preferencesBody(pr auth.Preferences) apitypes.Preferences {
	choices := make([]apitypes.AudioLanguageChoice, 0, len(langcode.Choices()))
	for _, l := range langcode.Choices() {
		choices = append(choices, apitypes.AudioLanguageChoice{Code: l.Code, Name: l.Name})
	}
	days := make([]apitypes.ContinueDaysChoice, 0, len(catalog.ContinueChoices()))
	for _, c := range catalog.ContinueChoices() {
		days = append(days, apitypes.ContinueDaysChoice{Days: c.Days, Name: c.Name})
	}
	return apitypes.Preferences{
		AcceptRecommendations: pr.AcceptRecommendations, Wrapped: pr.Wrapped,
		AudioLanguage: &pr.AudioLanguage, AudioLanguageChoices: &choices,
		ContinueDays: &pr.ContinueDays, ContinueDaysChoices: &days,
	}
}

func recipientBody(r catalog.Recipient) apitypes.Recipient {
	return apitypes.Recipient{Id: r.ID, Name: r.Name}
}

// partyRef is the invite's room, or nil for a plain recommendation.
func partyRef(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}
