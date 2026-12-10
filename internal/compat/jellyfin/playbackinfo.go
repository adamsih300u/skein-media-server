package jellyfin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/trackstream"
	"github.com/adamsih300u/skein/internal/transcode"
)

// maxProfileBody bounds a PlaybackInfo request; real device profiles are a
// few tens of KB.
const maxProfileBody = 1 << 20

// playbackInfo is /Items/{id}/PlaybackInfo: the same playback.Decide the
// native API uses, answered in Jellyfin's shape. Direct play points the
// client at /Videos/{id}/stream; anything else starts an HLS session and
// hands back its URL.
func (a *api) playbackInfo(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, err := parseID(r.PathValue("itemId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var req PlaybackInfoRequest
	if r.Method == http.MethodPost {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProfileBody)).Decode(&req); err != nil && !errors.Is(err, io.EOF) { // an empty body means no profile
			http.Error(w, "bad request body", http.StatusBadRequest)
			return
		}
	}
	if req.AudioStreamIndex == nil {
		if n := readParams(r).int("AudioStreamIndex", 0); n > 0 {
			req.AudioStreamIndex = &n
		}
	}
	if req.StartTimeTicks == 0 {
		req.StartTimeTicks = int64(readParams(r).int("StartTimeTicks", 0))
	}
	f, err := a.Catalog.File(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	limit, err := a.Network.Limit(r.Context(), r)
	if a.fail(w, r, err) {
		return
	}
	if f.Kind.IsAudio() {
		a.trackPlaybackInfo(w, r, f, f.Source(limit), req)
		return
	}
	if st, err := a.Catalog.Budget(r.Context(), p.IsAdmin); a.fail(w, r, err) {
		return
	} else if st.Exhausted() { // Jellyfin's way to say a client may not play this
		httpserver.WriteJSON(w, http.StatusOK, PlaybackInfoResponse{MediaSources: []MediaSourceInfo{}, ErrorCode: "NotAllowed"})
		return
	}
	src := f.Source(limit)
	if req.AudioStreamIndex != nil {
		src.AudioPick = *req.AudioStreamIndex
	}
	heard, err := a.filtering(r.Context(), p, f)
	if a.fail(w, r, err) {
		return
	}
	src.AudioFilter = heard.AudioFilter
	plan := playback.Decide(src, req.DeviceProfile.capsFor(f.Streams, f.Container))

	session, hls, where := uuid.NewString(), "", playback.Placement{}
	if plan.Mode != playback.Direct && a.Sessions != nil && plan.Video != playback.None {
		file := transcode.Source{Path: f.Path, Streams: f.Streams, DurationMs: f.DurationMs}
		sid, err := a.Sessions.Begin(r.Context(), transcode.Owner{User: p.UserID.String(), Item: f.ID.String()}, file, plan, req.startSec())
		if a.fail(w, r, err) {
			return
		}
		session, hls = sid, hlsPath(f.ID, sid, readClientAuth(r).Token, reasonsParam(plan))
		where = transcode.PlaceOf(a.Sessions, sid, a.encoder())
	}
	a.delivering(r.Context(), p, f.ID, plan, where)
	httpserver.WriteJSON(w, http.StatusOK, PlaybackInfoResponse{
		PlaySessionID: session,
		MediaSources:  []MediaSourceInfo{sourceInfo(source{id: f.ID, container: f.Container, streams: f.Streams, durationMs: f.DurationMs}, &plan, hls)},
	})
}

// hlsPath is the playlist URL a client prefixes with the server address. The
// token rides in the query because players fetch the playlist (and some
// their segments) without the app's auth headers.
func hlsPath(item uuid.UUID, session, token, reasons string) string {
	q := url.Values{"api_key": {token}}
	if reasons != "" {
		q.Set("TranscodeReasons", reasons)
	}
	return "/videos/" + formatID(item) + "/hls/" + session + "/" + transcode.Playlist + "?" + q.Encode()
}

// hlsFile serves one file of an HLS session started by playbackInfo.
func (a *api) hlsFile(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id, err := parseID(r.PathValue("itemId"))
	if err != nil || a.Sessions == nil {
		http.NotFound(w, r)
		return
	}
	if _, err := a.Catalog.File(r.Context(), id); errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if a.fail(w, r, err) {
		return
	}
	name := strings.ToLower(r.PathValue("name"))
	a.Sessions.Serve(w, r, transcode.Owner{User: p.UserID.String(), Item: id.String()}, r.PathValue("session"), name)
}

// videoStream is /Videos/{id}/stream[.ext]: the file as it is, for direct
// play. Item access is checked under row-level security by the catalog.
func (a *api) videoStream(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	file := r.PathValue("file")
	id, err := parseID(r.PathValue("itemId"))
	if err != nil || (file != "stream" && !strings.HasPrefix(file, "stream.")) {
		http.NotFound(w, r)
		return
	}
	f, err := a.Catalog.File(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	limit, err := a.Network.Limit(r.Context(), r)
	if a.fail(w, r, err) {
		return
	}
	heard, err := a.filtering(r.Context(), p, f)
	if a.fail(w, r, err) {
		return
	}
	a.delivering(r.Context(), p, f.ID, playback.Plan{Mode: playback.Direct, Video: playback.Copy, Audio: playback.Copy}, playback.Placement{})
	trackstream.ServeAsIs(w, r, a.Transcode, f, limit, heard.Mark == langjobs.Filtered)
}

// filtering is what the language filter does with f for p. Extras and music
// are never filtered.
func (a *api) filtering(ctx context.Context, p auth.Principal, f catalog.File) (langjobs.Playback, error) {
	if f.Extra || f.Kind.IsAudio() {
		return langjobs.Playback{}, nil
	}
	return a.Language.ForPlayback(ctx, p.UserID, f.ID)
}

// delivering records how the caller is being sent id, and where, for Now Playing.
func (a *api) delivering(ctx context.Context, p auth.Principal, id uuid.UUID, plan playback.Plan, where playback.Placement) {
	a.NowPlaying.Delivering(ctx, p, id, plan, where)
}

// encoder is the video encoder this process converts with, if it converts.
func (a *api) encoder() string {
	if a.Transcode == nil {
		return ""
	}
	return a.Transcode.Encoder()
}
