package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/subtitles"
	"github.com/adamsih300u/skein/internal/userlook"
)

// SetCaptionsPreference keeps the caller's captions on or off from title to title (ADR 0041).
func (s *Server) SetCaptionsPreference(ctx context.Context, req apitypes.SetCaptionsPreferenceRequestObject) (apitypes.SetCaptionsPreferenceResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	raw, err := s.Auth.Look(ctx, p)
	if err != nil {
		return nil, err
	}
	look := userlook.Parse(raw)
	look.CaptionsOn = req.Body.On
	out, err := look.JSON()
	if err != nil {
		return nil, err
	}
	if err := s.Auth.SetLook(ctx, p, out); err != nil {
		return nil, err
	}
	return apitypes.SetCaptionsPreference204Response{}, nil
}

// startCaptions names the subtitle track a person who keeps captions on starts with.
func (s *Server) startCaptions(ctx context.Context, b *apitypes.PlaybackPlan) error {
	p, ok := auth.FromContext(ctx)
	if !ok || b.SubtitleTracks == nil || len(*b.SubtitleTracks) == 0 {
		return nil
	}
	raw, err := s.Auth.Look(ctx, p)
	if err != nil || !userlook.Parse(raw).CaptionsOn {
		return nil
	}
	tracks := make(media.Streams, 0, len(*b.SubtitleTracks))
	for _, t := range *b.SubtitleTracks {
		st := media.Stream{Index: t.Index}
		if t.Language != nil {
			st.Language = *t.Language
		}
		st.Default, st.Forced = val(t.Default), val(t.Forced)
		tracks = append(tracks, st)
	}
	if i, ok := subtitles.Pick(tracks); ok {
		b.SubtitleIndex = &i
	}
	return nil
}
