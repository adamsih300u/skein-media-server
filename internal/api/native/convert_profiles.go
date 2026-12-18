package native

import (
	"context"
	"errors"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/google/uuid"
)

func profileIn(b apitypes.ConvertProfileInput) convert.Profile {
	p := convert.Profile{Name: b.Name, Mode: convert.VideoMode(b.Mode), Output: convert.Output(b.Output),
		SoftwareOnly: deref(b.SoftwareOnly), CRF: deref(b.Crf), VMAF: float64(deref(b.Vmaf)),
		Languages: deref(b.Languages), SourceCodecs: sourceIn(b.SourceCodecs),
		MaxHeight: int(deref(b.MaxHeight)), MinSavingPercent: deref(b.MinSavingPercent), Audio: audioIn(b.Audio), Schedule: scheduleIn(b.Schedule)}
	if b.Codec != nil {
		p.Codec = convert.Codec(*b.Codec)
	}
	if b.Source != nil {
		p.Source = convert.SourceType(*b.Source)
	}
	p.HDR = deref(b.Hdr)
	return p
}

func sourceIn(in *[]apitypes.ConvertProfileInputSourceCodecs) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(*in))
	for i, c := range *in {
		out[i] = string(c)
	}
	return out
}

func sourceOut(in []string) []apitypes.ConvertProfileSourceCodecs {
	out := make([]apitypes.ConvertProfileSourceCodecs, len(in))
	for i, c := range in {
		out[i] = apitypes.ConvertProfileSourceCodecs(c)
	}
	return out
}

func profileOut(p convert.Profile) apitypes.ConvertProfile {
	id, _ := uuid.Parse(p.ID)
	langs, crf, vmaf, soft := p.Languages, p.CRF, float32(p.VMAF), p.SoftwareOnly
	if langs == nil {
		langs = []string{}
	}
	out := apitypes.ConvertProfile{Id: id, Name: p.Name, Mode: apitypes.ConvertProfileMode(p.Mode),
		Output: apitypes.ConvertProfileOutput(p.Output), Crf: &crf, Vmaf: &vmaf, Languages: &langs,
		SoftwareOnly: &soft}
	height := apitypes.ConvertProfileMaxHeight(p.MaxHeight)
	saving := p.MinSavingPercent
	out.MaxHeight, out.MinSavingPercent, out.Audio = &height, &saving, audioOut(p.Audio)
	zone := time.Local.String()
	out.Zone, out.Schedule = &zone, scheduleOut(p.Schedule)
	sc := sourceOut(p.SourceCodecs)
	out.SourceCodecs = &sc
	src, hdr := apitypes.ConvertProfileSource(p.Source), p.HDR
	if src == "" {
		src = apitypes.ConvertProfileSource(convert.Standard)
	}
	out.Source, out.Hdr = &src, &hdr
	if p.Codec != "" {
		codec := apitypes.ConvertProfileCodec(p.Codec)
		out.Codec = &codec
	}
	return out
}

// fixable reports whether err is the admin's to fix, with the words to show.
func fixable(err error) (string, bool) {
	var bad convertjobs.Invalid
	switch {
	case errors.As(err, &bad):
		return bad.Msg, true
	case errors.Is(err, convertjobs.ErrDuplicate):
		return "A profile with this name exists. Choose another name.", true
	}
	return "", false
}

// ListConvertProfiles lists the conversion profiles.
func (s *Server) ListConvertProfiles(ctx context.Context, _ apitypes.ListConvertProfilesRequestObject) (apitypes.ListConvertProfilesResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListConvertProfiles403JSONResponse(errBody(adminOnly)), nil
	}
	ps, err := s.Convert.Profiles(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListConvertProfiles200JSONResponse, len(ps))
	for i, p := range ps {
		out[i] = profileOut(p)
	}
	return out, nil
}

// CreateConvertProfile stores a new profile.
func (s *Server) CreateConvertProfile(ctx context.Context, req apitypes.CreateConvertProfileRequestObject) (apitypes.CreateConvertProfileResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.CreateConvertProfile403JSONResponse(errBody(adminOnly)), nil
	}
	p, err := s.Convert.Create(ctx, profileIn(*req.Body))
	if msg, ok := fixable(err); ok {
		return apitypes.CreateConvertProfile400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateConvertProfile201JSONResponse(profileOut(p)), nil
}

// UpdateConvertProfile replaces a profile.
func (s *Server) UpdateConvertProfile(ctx context.Context, req apitypes.UpdateConvertProfileRequestObject) (apitypes.UpdateConvertProfileResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.UpdateConvertProfile403JSONResponse(errBody(adminOnly)), nil
	}
	p, err := s.Convert.Update(ctx, req.Id, profileIn(*req.Body))
	if msg, ok := fixable(err); ok {
		return apitypes.UpdateConvertProfile400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}, nil
	}
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.UpdateConvertProfile404JSONResponse(errBody("This profile no longer exists. Reload the list.")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.UpdateConvertProfile200JSONResponse(profileOut(p)), nil
}

// DeleteConvertProfile removes a profile and its jobs.
func (s *Server) DeleteConvertProfile(ctx context.Context, req apitypes.DeleteConvertProfileRequestObject) (apitypes.DeleteConvertProfileResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.DeleteConvertProfile403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Convert.Delete(ctx, req.Id)
	if errors.Is(err, convertjobs.ErrNotFound) {
		return apitypes.DeleteConvertProfile404JSONResponse(errBody("This profile no longer exists. Reload the list.")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.DeleteConvertProfile204Response{}, nil
}
