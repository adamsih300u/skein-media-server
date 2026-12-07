package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/tcconfig"
)

// GetTranscodeSettings returns how this server converts video (admin).
func (s *Server) GetTranscodeSettings(ctx context.Context, _ apitypes.GetTranscodeSettingsRequestObject) (apitypes.GetTranscodeSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetTranscodeSettings403JSONResponse(errBody(adminOnly)), nil
	}
	view, err := s.transcodeView(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetTranscodeSettings200JSONResponse(view), nil
}

// SetTranscodeSettings saves and applies the settings (admin).
func (s *Server) SetTranscodeSettings(ctx context.Context, req apitypes.SetTranscodeSettingsRequestObject) (apitypes.SetTranscodeSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetTranscodeSettings403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	err := s.TranscodeSettings.Store.Set(ctx, tcconfig.Settings{
		AheadSeconds: b.AheadSeconds, BehindSeconds: b.BehindSeconds,
		StreamLimitMB: b.StreamLimitMb, ScratchLimitMB: b.ScratchLimitMb, Encoder: b.Encoder,
	})
	if errors.Is(err, tcconfig.ErrInvalid) {
		return apitypes.SetTranscodeSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	s.TranscodeSettings.Refresh(ctx)
	view, err := s.transcodeView(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SetTranscodeSettings200JSONResponse(view), nil
}

func (s *Server) transcodeView(ctx context.Context) (apitypes.TranscodeSettingsView, error) {
	set, err := s.TranscodeSettings.Store.Get(ctx)
	if err != nil {
		return apitypes.TranscodeSettingsView{}, err
	}
	view := apitypes.TranscodeSettingsView{
		Settings: apitypes.TranscodeSettings{
			AheadSeconds: set.AheadSeconds, BehindSeconds: set.BehindSeconds,
			StreamLimitMb: set.StreamLimitMB, ScratchLimitMb: set.ScratchLimitMB, Encoder: set.Encoder,
		},
		EncoderChoices: s.TranscodeSettings.Choices(ctx, set.Encoder),
	}
	if m := s.TranscodeSettings.Manager; m != nil {
		enc := m.Encoder()
		view.ActiveEncoder = &enc
		if size, shared := m.Scratch(); size > 0 {
			view.Scratch = &apitypes.TranscodeScratch{SizeMb: int(size >> 20), SharedMb: int(shared >> 20)}
		}
	}
	return view, nil
}
