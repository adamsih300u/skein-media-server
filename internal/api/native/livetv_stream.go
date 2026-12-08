package native

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/livetv"
)

// PlayLiveChannel tunes a channel for the caller. The channel's own address
// never leaves the server.
func (s *Server) PlayLiveChannel(ctx context.Context, req apitypes.PlayLiveChannelRequestObject) (apitypes.PlayLiveChannelResponseObject, error) {
	p, ok, err := s.mayWatch(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return apitypes.PlayLiveChannel403JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(noLiveTV))}, nil
	}
	if s.Live == nil {
		return apitypes.PlayLiveChannel503JSONResponse(errBody("this server cannot convert video")), nil
	}
	if st, err := s.refuseIfSpent(ctx); err != nil {
		return nil, err
	} else if st != nil {
		return apitypes.PlayLiveChannel403JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody("your viewing time is used up"))}, nil
	}
	c, err := s.LiveTV.Channel(ctx, req.Id)
	if err == nil && c.Hidden {
		err = livetv.ErrNotFound
	}
	if err != nil {
		return liveError(err)
	}
	limit, err := s.Network.Limit(ctx, requestFrom(ctx))
	if err != nil {
		return nil, err
	}
	id, err := s.Live.Watch(ctx, livetv.Tune{
		Channel: c.ID, Feed: c.FeedID, User: p.UserID, URL: c.StreamUrl, Tuners: int(c.Tuners),
		VideoCodec: s.LiveTV.LearnCodec(ctx, s.FFprobe, c), MaxBitRate: limit,
		Until: s.LiveTV.ProgramEnd(ctx, c.ID),
	})
	if err != nil {
		return liveError(err)
	}
	return apitypes.PlayLiveChannel200JSONResponse{SessionId: id, HlsUrl: Prefix + "/livetv/sessions/" + id + "/index.m3u8"}, nil
}

// StopLiveSession lets go of the channel.
func (s *Server) StopLiveSession(ctx context.Context, req apitypes.StopLiveSessionRequestObject) (apitypes.StopLiveSessionResponseObject, error) {
	if p, ok := auth.FromContext(ctx); ok && s.Live != nil {
		s.Live.Stop(req.Session, p.UserID)
	}
	return apitypes.StopLiveSession204Response{}, nil
}

// GetLiveFile serves a live playlist or segment to the viewer who tuned it,
// counting the time toward their budget. Once the budget is spent, the
// programme they started finishes and no more is sent.
func (s *Server) GetLiveFile(ctx context.Context, req apitypes.GetLiveFileRequestObject) (apitypes.GetLiveFileResponseObject, error) {
	// Checked on every file, so switching an account off stops it at once.
	p, ok, err := s.mayWatch(ctx)
	if err != nil {
		return nil, err
	}
	if !ok || s.Live == nil {
		return apitypes.GetLiveFile404Response{}, nil
	}
	path, v, count, ok := s.Live.File(req.Session, p.UserID, req.Name)
	if !ok {
		return apitypes.GetLiveFile404Response{}, nil
	}
	if count {
		if err := s.Catalog.RecordLiveWatch(ctx, v.Channel); err != nil {
			return nil, err
		}
	}
	if time.Now().After(v.Until) {
		if st, err := s.refuseIfSpent(ctx); err != nil {
			return nil, err
		} else if st != nil {
			s.Live.Stop(v.ID, p.UserID)
			return apitypes.GetLiveFile403Response{}, nil
		}
	}
	return liveFileResponse{r: requestFrom(ctx), path: path}, nil
}

type liveFileResponse struct {
	r    *http.Request
	path string
}

func (v liveFileResponse) VisitGetLiveFileResponse(w http.ResponseWriter) error {
	f, err := os.Open(v.path)
	if err != nil {
		http.NotFound(w, v.r) // the segment slid out of the window
		return nil
	}
	defer f.Close()
	kind := "video/mp2t"
	if strings.HasSuffix(v.path, ".m3u8") {
		kind = "application/vnd.apple.mpegurl"
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, v.r, "", time.Time{}, f)
	return nil
}
