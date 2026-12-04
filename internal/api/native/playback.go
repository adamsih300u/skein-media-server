package native

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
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
	plan := playback.Decide(playback.Source{Container: f.Container, Streams: f.Streams}, capsFrom(req.Body.Capabilities))
	return apitypes.PlanPlayback200JSONResponse(planBody(f, plan)), nil
}

func planBody(f catalog.File, plan playback.Plan) apitypes.PlaybackPlan {
	b := apitypes.PlaybackPlan{
		Mode: apitypes.PlaybackMode(plan.Mode), Container: plan.Container,
		Reasons: make([]apitypes.PlaybackReason, len(plan.Reasons)),
	}
	for i, r := range plan.Reasons {
		b.Reasons[i] = apitypes.PlaybackReason{Part: apitypes.PlaybackReasonPart(r.Part), Value: r.Value}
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
	var out playback.Caps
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
