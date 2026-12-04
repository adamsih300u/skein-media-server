package native

import (
	"bytes"
	"context"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// addTracks lists what the viewer can switch between: every audio track,
// and the text subtitles (bitmap ones need burning in, which isn't offered).
func addTracks(b *apitypes.PlaybackPlan, streams media.Streams) {
	if v, ok := streams.First(media.Video); ok {
		vs := streamsBody(media.Streams{v})[0]
		b.VideoStream = &vs
	}
	audio, subs := streamsBody(streams.Of(media.Audio)), streamsBody(streams.Text())
	b.AudioTracks, b.SubtitleTracks = &audio, &subs
}

// GetSubtitle returns one text subtitle track as WebVTT. The catalog read
// applies row-level security, so a hidden item is a 404 here too.
func (s *Server) GetSubtitle(ctx context.Context, req apitypes.GetSubtitleRequestObject) (apitypes.GetSubtitleResponseObject, error) {
	missing := apitypes.GetSubtitle404JSONResponse(errBody("no such subtitle"))
	if s.Transcode == nil {
		return missing, nil
	}
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return missing, nil
	}
	if err != nil {
		return nil, err
	}
	if st, ok := f.Streams.ByIndex(req.Index, media.Subtitle); !ok || !st.IsText() {
		return missing, nil
	}
	vtt, err := s.Transcode.Subtitle(ctx, f.Path, req.Index)
	if err != nil {
		return nil, err
	}
	return subtitleFile{body: vtt}, nil
}

// subtitleFile is a WebVTT response that the browser may cache: a track
// doesn't change while its file doesn't.
type subtitleFile struct{ body []byte }

func (v subtitleFile) VisitGetSubtitleResponse(w http.ResponseWriter) error {
	return apitypes.GetSubtitle200TextvttResponse{
		Body: bytes.NewReader(v.body), ContentLength: int64(len(v.body)),
	}.VisitGetSubtitleResponse(cachedWriter{w})
}

// cachedWriter adds the cache header just before the status line is sent.
type cachedWriter struct{ http.ResponseWriter }

func (c cachedWriter) WriteHeader(code int) {
	c.Header().Set("Cache-Control", "private, max-age=3600")
	c.ResponseWriter.WriteHeader(code)
}
