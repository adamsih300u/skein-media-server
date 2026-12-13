package native

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/playback"
)

// Bounds on what a client may claim, so a request can't make the server
// compare against thousands of entries.
const (
	maxProfiles = 16
	maxCodecs   = 32
)

// PlanPlayback tells the client how to play an item or extra: the file
// as it is, or why that isn't possible.
func (s *Server) PlanPlayback(ctx context.Context, req apitypes.PlanPlaybackRequestObject) (apitypes.PlanPlaybackResponseObject, error) {
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.PlanPlayback404JSONResponse(errBody("nothing to play")), nil
	}
	if err != nil {
		return nil, err
	}
	limit, err := s.Network.Limit(ctx, requestFrom(ctx))
	if err != nil {
		return nil, err
	}
	if f.Kind.IsAudio() {
		plan := playback.DecideAudio(f.Source(limit), capsFrom(req.Body.Capabilities))
		s.delivering(ctx, f.ID, plan, playback.Placement{})
		return apitypes.PlanPlayback200JSONResponse(trackPlanBody(f, plan)), nil
	}
	if st, err := s.refuseIfSpent(ctx); err != nil {
		return nil, err
	} else if st != nil {
		return apitypes.PlanPlayback403JSONResponse(statusBody(*st)), nil
	}
	src := f.Source(limit)
	src.AudioPick = s.audioPick(ctx, req.Body.AudioIndex, src.Streams)
	heard, err := s.filtering(ctx, f, req.Body.LanguageFilter)
	if err != nil {
		return nil, err
	}
	src.AudioFilter = heard.AudioFilter
	plan := playback.Decide(src, capsFrom(req.Body.Capabilities))
	var (
		hls   string
		where playback.Placement
	)
	if plan.Mode != playback.Direct && s.Sessions != nil && plan.Video != playback.None {
		if hls, where, err = s.startHLS(ctx, f, plan); err != nil {
			return nil, err
		}
	}
	s.delivering(ctx, f.ID, plan, where)
	body := planBody(f, plan, hls)
	if body.StreamUrl != nil && req.Body.LanguageFilter != nil && !*req.Body.LanguageFilter {
		// The stream endpoint filters by the account setting unless told otherwise.
		url := *body.StreamUrl + "?languageFilter=false"
		body.StreamUrl = &url
	}
	if heard.Mark != langjobs.Off {
		mark := apitypes.LanguageMark(heard.Mark)
		body.LanguageFilter = &mark
	}
	if err := s.startCaptions(ctx, &body); err != nil {
		return nil, err
	}
	return apitypes.PlanPlayback200JSONResponse(body), nil
}

// filtering is what the language filter does with f for the caller. Extras are
// never filtered and carry no mark. want is the caller's choice for this
// playback; nil follows the account setting.
func (s *Server) filtering(ctx context.Context, f catalog.File, want *bool) (langjobs.Playback, error) {
	p, ok := auth.FromContext(ctx)
	if !ok || f.Extra || f.Kind.IsAudio() {
		return langjobs.Playback{}, nil
	}
	return s.Language.ForPlaybackAs(ctx, p.UserID, f.ID, want)
}

func planBody(f catalog.File, plan playback.Plan, hls string) apitypes.PlaybackPlan {
	video, audio := apitypes.StreamAction(plan.Video), apitypes.StreamAction(plan.Audio)
	b := apitypes.PlaybackPlan{
		Mode: apitypes.PlaybackMode(plan.Mode), Summary: plan.Summary(), Container: plan.Container,
		Video: &video, Audio: &audio,
		Reasons: make([]apitypes.PlaybackReason, len(plan.Reasons)),
	}
	if hls != "" {
		b.HlsUrl = &hls
	}
	for i, r := range plan.Reasons {
		b.Reasons[i] = apitypes.PlaybackReason{Part: apitypes.PlaybackReasonPart(r.Part), Value: r.Value, Text: r.Text()}
	}
	if f.DurationMs > 0 {
		b.DurationMs = &f.DurationMs
	}
	if f.ResumeMs > 0 {
		b.ResumeMs = &f.ResumeMs
	}
	if plan.AudioIdx >= 0 {
		b.AudioIndex = &plan.AudioIdx
	}
	addTracks(&b, f.Streams, f.Path)
	if plan.Mode == playback.Direct {
		mime, url := playback.MIME(plan.Container), streamURL(f.ID)
		b.MimeType, b.StreamUrl = &mime, &url
	}
	return b
}

func streamURL(id uuid.UUID) string { return Prefix + "/items/" + id.String() + "/stream" }

// capsFrom turns the wire form into the decider's, lower-casing names so a
// client's "H264" or ".MKV" still matches ffprobe's spelling.
func capsFrom(c apitypes.PlaybackCaps) playback.Caps {
	out := playback.Caps{}
	if c.HlsSegments != nil {
		out.Segments = playback.Segments(*c.HlsSegments)
	}
	for _, p := range c.Profiles[:min(len(c.Profiles), maxProfiles)] {
		out.Profiles = append(out.Profiles, playback.Profile{
			Container: playback.Family(p.Container), Video: lowerAll(p.Video), Audio: lowerAll(p.Audio),
		})
	}
	if c.Limits != nil {
		for _, l := range (*c.Limits)[:min(len(*c.Limits), maxCodecs)] {
			out.Limits = append(out.Limits, playback.Limit{
				Codec: strings.ToLower(l.Codec), MaxBitDepth: val(l.MaxBitDepth), MaxHeight: val(l.MaxHeight),
			})
		}
	}
	return out
}

func lowerAll(in []string) []string {
	out := make([]string, 0, min(len(in), maxCodecs))
	for _, s := range in[:min(len(in), maxCodecs)] {
		out = append(out, strings.ToLower(s))
	}
	return out
}
