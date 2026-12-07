package native

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// trackPlanBody plans a music track: the file as it is, or a converted
// stream. Music is not subject to the viewing-time budget.
func trackPlanBody(f catalog.File, src playback.Source, caps playback.Caps) apitypes.PlaybackPlan {
	plan := playback.DecideAudio(src, caps)
	b := planBody(f, plan, "")
	if plan.Mode == playback.Transcode && plan.Target != "" {
		url, mime := audioURL(f.ID, plan.Target), playback.AudioMIME(plan.Target)
		b.StreamUrl, b.MimeType = &url, &mime
	}
	return b
}

func audioURL(id uuid.UUID, target string) string {
	return Prefix + "/items/" + id.String() + "/audio?codec=" + target
}

// GetTrackAudio converts a track to FLAC or AAC and streams it.
func (s *Server) GetTrackAudio(ctx context.Context, req apitypes.GetTrackAudioRequestObject) (apitypes.GetTrackAudioResponseObject, error) {
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) || (err == nil && !f.Kind.IsAudio()) {
		return apitypes.GetTrackAudio404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	if s.Transcode == nil {
		return apitypes.GetTrackAudio503Response{}, nil
	}
	limit, err := s.Network.Limit(ctx, requestFrom(ctx))
	if err != nil {
		return nil, err
	}
	target := string(req.Params.Codec)
	if target == playback.TargetFLAC && f.Source(limit).OverLimit() {
		target = playback.TargetAAC
	}
	audio, _ := f.Streams.PrimaryAudio()
	job := transcode.AudioJob{
		Path: f.Path, AudioIdx: audio.Index, Codec: audio.Codec, Target: target,
		StartMs: val(req.Params.Start), Kbps: val(req.Params.Bitrate),
	}
	return audioResponse{r: requestFrom(ctx), srv: s.Transcode.Audio, job: job}, nil
}

// audioResponse hands the conversion to the shared audio server.
type audioResponse struct {
	r   *http.Request
	srv *transcode.AudioServer
	job transcode.AudioJob
}

func (v audioResponse) VisitGetTrackAudioResponse(w http.ResponseWriter) error {
	v.srv.Serve(v.r.Context(), w, v.r.Method == http.MethodHead, v.job)
	return nil
}

// ScrobbleTrack counts one play of a track.
func (s *Server) ScrobbleTrack(ctx context.Context, req apitypes.ScrobbleTrackRequestObject) (apitypes.ScrobbleTrackResponseObject, error) {
	d, ok, err := change(ctx, req.Id, s.Catalog.Scrobble)
	if !ok || err != nil {
		return apitypes.ScrobbleTrack404JSONResponse(errBody("track not found")), err
	}
	return apitypes.ScrobbleTrack200JSONResponse{UserDataJSONResponse: apitypes.UserDataJSONResponse(*d)}, nil
}
