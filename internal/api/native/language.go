package native

import (
	"context"
	"errors"
	"fmt"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/langfilter"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/media"
)

// GetLanguageFilter is the admin's view of the filter.
func (s *Server) GetLanguageFilter(ctx context.Context, _ apitypes.GetLanguageFilterRequestObject) (apitypes.GetLanguageFilterResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetLanguageFilter403JSONResponse(errBody(adminOnly)), nil
	}
	set, err := s.Language.Settings(ctx)
	if err != nil {
		return nil, err
	}
	jobs, err := s.Language.Jobs(ctx)
	if err != nil {
		return nil, err
	}
	out := apitypes.GetLanguageFilter200JSONResponse{
		Settings: languageSettings(set), SpeechReady: s.Language.SpeechReady(ctx),
		SpeechConnected: s.Language.SpeechConnected(ctx),
		Titles: make([]apitypes.LanguageTitle, len(jobs)),
	}
	for i, j := range jobs {
		out.Titles[i] = apitypes.LanguageTitle{ItemId: j.ItemID, Name: languageName(j), State: languageState(j),
			Progress: int(j.Progress), Error: j.Error, NoSubtitles: j.NoSubtitles, Node: j.Node}
	}
	return out, nil
}

func languageName(j dbq.ListLanguageJobsRow) string {
	if j.Kind != media.Episode {
		return j.Name
	}
	code := ""
	if j.ParentIndexNumber != nil && j.IndexNumber != nil {
		code = fmt.Sprintf(" S%02dE%02d", *j.ParentIndexNumber, *j.IndexNumber)
	}
	return j.SeriesName + code + " · " + j.Name
}

func languageState(j dbq.ListLanguageJobsRow) apitypes.LanguageState {
	if j.Stale { // the file was replaced; it is analysed again
		return apitypes.LanguageState("queued")
	}
	return apitypes.LanguageState(j.State)
}

func languageSettings(v langjobs.Settings) apitypes.LanguageSettings {
	out := apitypes.LanguageSettings{Always: v.Always, Never: v.Never, Paused: v.Paused,
		Categories: make([]apitypes.LanguageCategory, len(v.Categories))}
	for i, c := range v.Categories {
		out.Categories[i] = apitypes.LanguageCategory(c)
	}
	return out
}

// SaveLanguageSettings stores the word list and the queue's pause.
func (s *Server) SaveLanguageSettings(ctx context.Context, req apitypes.SaveLanguageSettingsRequestObject) (apitypes.SaveLanguageSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SaveLanguageSettings403JSONResponse(errBody(adminOnly)), nil
	}
	v := langjobs.Settings{Always: req.Body.Always, Never: req.Body.Never, Paused: req.Body.Paused,
		Categories: []langfilter.Category{}}
	for _, c := range req.Body.Categories {
		v.Categories = append(v.Categories, langfilter.Category(c))
	}
	saved, err := s.Language.SaveSettings(ctx, v)
	if errors.Is(err, langjobs.ErrBadSettings) {
		return apitypes.SaveLanguageSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SaveLanguageSettings200JSONResponse(languageSettings(saved)), nil
}

// ChangeLanguageTitle queues, reorders or restarts a title.
func (s *Server) ChangeLanguageTitle(ctx context.Context, req apitypes.ChangeLanguageTitleRequestObject) (apitypes.ChangeLanguageTitleResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ChangeLanguageTitle403JSONResponse(errBody(adminOnly)), nil
	}
	var queued int64
	var err error
	switch string(req.Body.Action) {
	case "add":
		queued, err = s.Language.Queue(ctx, req.Id)
	case "first":
		err = s.Language.MoveFirst(ctx, req.Id)
	case "again":
		err = s.Language.Restart(ctx, req.Id)
	default:
		err = langjobs.ErrNotFound
	}
	if errors.Is(err, langjobs.ErrNotFound) {
		return apitypes.ChangeLanguageTitle404JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.ChangeLanguageTitle200JSONResponse{Queued: int(queued)}, nil
}

// RemoveLanguageTitle drops a title from the filter.
func (s *Server) RemoveLanguageTitle(ctx context.Context, req apitypes.RemoveLanguageTitleRequestObject) (apitypes.RemoveLanguageTitleResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.RemoveLanguageTitle403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Language.Remove(ctx, req.Id)
	if errors.Is(err, langjobs.ErrNotFound) {
		return apitypes.RemoveLanguageTitle404JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.RemoveLanguageTitle204Response{}, nil
}

// GetLanguageMutes is one title's review list.
func (s *Server) GetLanguageMutes(ctx context.Context, req apitypes.GetLanguageMutesRequestObject) (apitypes.GetLanguageMutesResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetLanguageMutes403JSONResponse(errBody(adminOnly)), nil
	}
	a, err := s.Language.Mutes(ctx, req.Id)
	if errors.Is(err, langjobs.ErrNotFound) {
		return apitypes.GetLanguageMutes404JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	out := apitypes.GetLanguageMutes200JSONResponse{
		Mutes: make([]apitypes.LanguageMute, len(a.Mutes)), Lines: make([]apitypes.LanguageLine, len(a.Lines)),
		SubtitleDelayMs: int32(a.Delay.Milliseconds()),
	}
	for i, m := range a.Mutes {
		out.Mutes[i] = apitypes.LanguageMute{StartMs: m.StartMs, EndMs: m.EndMs, Word: m.Word, Line: m.Line,
			WholeLine: m.WholeLine, Review: m.Review, Manual: m.Manual, Unmuted: m.Unmuted}
	}
	for i, l := range a.Lines {
		out.Lines[i] = apitypes.LanguageLine{StartMs: l.StartMs, Text: l.Text}
	}
	return out, nil
}

// SetLanguageMute records one review action.
func (s *Server) SetLanguageMute(ctx context.Context, req apitypes.SetLanguageMuteRequestObject) (apitypes.SetLanguageMuteResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetLanguageMute403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Language.Apply(ctx, req.Id, langjobs.Change{StartMs: req.Body.StartMs, Muted: req.Body.Muted, Line: deref(req.Body.Line)})
	if errors.Is(err, langjobs.ErrNotFound) {
		return apitypes.SetLanguageMute404JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.SetLanguageMute204Response{}, nil
}
