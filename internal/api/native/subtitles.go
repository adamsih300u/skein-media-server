package native

import (
	"bytes"
	"context"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/subtitles"
)

// addTracks lists what the viewer can switch between: every audio track,
// and the text subtitles, inside the file or beside it (bitmap ones need
// burning in, which isn't offered).
func addTracks(b *apitypes.PlaybackPlan, streams media.Streams, path string) {
	if v, ok := streams.First(media.Video); ok {
		vs := streamsBody(media.Streams{v})[0]
		b.VideoStream = &vs
	}
	audio, subs := streamsBody(streams.Of(media.Audio)), streamsBody(subtitles.Tracks(streams, path))
	b.AudioTracks, b.SubtitleTracks = &audio, &subs
}

// GetSubtitle returns one text subtitle track. The catalog read
// applies row-level security, so a hidden item is a 404 here too.
func (s *Server) GetSubtitle(ctx context.Context, req apitypes.GetSubtitleRequestObject) (apitypes.GetSubtitleResponseObject, error) {
	missing := apitypes.GetSubtitle404JSONResponse(errBody("no such subtitle"))
	f, err := s.Catalog.File(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return missing, nil
	}
	if err != nil {
		return nil, err
	}
	vtt, err := subtitles.Fetch(ctx, s.Transcode, f.Streams, f.Path, req.Index)
	if errors.Is(err, subtitles.ErrNoTrack) {
		return missing, nil
	}
	if err != nil {
		return nil, err
	}
	delay, err := s.Language.Delay(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	vtt = subtitles.Shift(vtt, delay)
	private := delay != 0
	if who, ok := auth.FromContext(ctx); ok {
		blanked, filtered, err := s.Language.BlankSubtitles(ctx, who.UserID, vtt)
		if err != nil {
			return nil, err
		}
		vtt, private = blanked, private || filtered
	}
	if p := req.Params.Format; p != nil && *p == apitypes.Srt {
		return subtitleFile{body: subtitles.SRT(vtt), srt: true, filtered: private}, nil
	}
	return subtitleFile{body: vtt, filtered: private}, nil
}

// subtitleFile is a track the browser may cache: it doesn't change while its
// file doesn't. A filtered or delayed track also changes with the word list or
// the delay, so the browser asks again each time.
type subtitleFile struct {
	body     []byte
	srt      bool
	filtered bool
}

func (v subtitleFile) VisitGetSubtitleResponse(w http.ResponseWriter) error {
	body, size := bytes.NewReader(v.body), int64(len(v.body))
	if v.srt {
		return apitypes.GetSubtitle200ApplicationxSubripResponse{Body: body, ContentLength: size}.
			VisitGetSubtitleResponse(cachedWriter{w, v.filtered})
	}
	return apitypes.GetSubtitle200TextvttResponse{Body: body, ContentLength: size}.
		VisitGetSubtitleResponse(cachedWriter{w, v.filtered})
}

// cachedWriter adds the cache header just before the status line is sent.
type cachedWriter struct {
	http.ResponseWriter
	filtered bool
}

func (c cachedWriter) WriteHeader(code int) {
	if c.filtered {
		c.Header().Set("Cache-Control", "private, no-cache")
	} else {
		c.Header().Set("Cache-Control", "private, max-age=3600")
	}
	c.ResponseWriter.WriteHeader(code)
}
