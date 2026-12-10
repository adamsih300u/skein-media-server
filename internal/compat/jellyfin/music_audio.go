package jellyfin

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/trackstream"
)

// audioCaps turns a device profile's audio entries into Caps. With no
// profile, or none for audio, the client takes what the file has.
func (d *DeviceProfile) audioCaps(streams media.Streams, container string) playback.Caps {
	var caps playback.Caps
	if d != nil {
		for _, p := range d.DirectPlayProfiles {
			if !strings.EqualFold(p.Type, "Audio") {
				continue
			}
			auds := audioCodecs(streams, p.AudioCodec)
			for _, c := range splitList(p.Container, container) {
				caps.Profiles = mergeProfile(caps.Profiles, playback.Family(c), nil, auds)
			}
		}
	}
	if len(caps.Profiles) == 0 {
		caps.Profiles = []playback.Profile{{Container: playback.Family(container), Audio: audioCodecs(streams, "")}}
	}
	return caps
}

// universalCaps reads /Audio/{id}/universal's Container list, whose entries
// are a container, or container|codec ("m4a|aac").
func universalCaps(list []string, f catalog.File) playback.Caps {
	var caps playback.Caps
	for _, e := range list {
		c, codec, _ := strings.Cut(e, "|")
		auds := audioCodecs(f.Streams, codec)
		if codec == "" {
			auds = containerCodecs(c, auds)
		}
		caps.Profiles = mergeProfile(caps.Profiles, playback.Family(c), nil, auds)
	}
	return caps
}

// audioPath is the URL of a converted stream, for a MediaSource's TranscodingUrl.
func audioPath(item uuid.UUID, target, token string, kbps int) string {
	q := url.Values{"api_key": {token}, "TranscodingTarget": {target}}
	if kbps > 0 {
		q.Set("AudioBitRate", strconv.Itoa(kbps*1000))
	}
	return "/audio/" + formatID(item) + "/universal?" + q.Encode()
}

// trackPlaybackInfo answers PlaybackInfo for a music track: the file as it is
// when the client plays it, else a converted stream. Music has no viewing budget.
func (a *api) trackPlaybackInfo(w http.ResponseWriter, r *http.Request, f catalog.File, src playback.Source, req PlaybackInfoRequest) {
	plan := playback.DecideAudio(src, req.DeviceProfile.audioCaps(f.Streams, f.Container))
	m := sourceInfo(source{id: f.ID, container: f.Container, streams: f.Streams, durationMs: f.DurationMs}, &plan, "")
	if plan.Mode != playback.Direct {
		m.SupportsTranscoding = true
		m.TranscodingURL = audioPath(f.ID, plan.Target, readClientAuth(r).Token, 0)
		m.TranscodingSubProtocol, m.TranscodingContainer = "http", plan.Target
	}
	httpserver.WriteJSON(w, http.StatusOK, PlaybackInfoResponse{PlaySessionID: uuid.NewString(), MediaSources: []MediaSourceInfo{m}})
}

// audioStream is /Audio/{id}/stream[.ext] and /Audio/{id}/universal.
func (a *api) audioStream(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	file := r.PathValue("file")
	id, err := parseID(r.PathValue("itemId"))
	if err != nil || (file != "universal" && file != "stream" && !strings.HasPrefix(file, "stream.")) {
		http.NotFound(w, r)
		return
	}
	f, err := a.Catalog.File(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) || (err == nil && !f.Kind.IsAudio()) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	ps := readParams(r)
	limit, err := a.Network.Limit(r.Context(), r)
	if a.fail(w, r, err) {
		return
	}
	src := f.Source(limit)
	plan := playback.CapAudio(src, a.trackRoute(file == "universal", ps, f, src))
	a.delivering(r.Context(), p, f.ID, plan, playback.Placement{})
	trackstream.Serve(w, r, a.Transcode, f, plan, trackstream.Options{
		StartMs: int64(ps.int("StartTimeTicks", 0)) / ticksPerMs, Kbps: ps.int("AudioBitRate", 0) / 1000,
	})
}

// trackRoute decides how a stream request is answered. A Skein-issued
// TranscodingTarget is taken as given; otherwise the request's own limits
// (Static, Container, AudioCodec, MaxStreamingBitrate) go through the shared
// audio decision.
func (a *api) trackRoute(universal bool, ps params, f catalog.File, src playback.Source) playback.Plan {
	switch target := ps.str("TranscodingTarget"); {
	case target == playback.TargetFLAC || target == playback.TargetAAC:
		return playback.Plan{Mode: playback.Transcode, Audio: playback.Encode, Target: target}
	case ps.bool("Static"):
		return playback.Plan{Mode: playback.Direct}
	}
	var plan playback.Plan
	if universal {
		list := ps.list("Container")
		if len(list) == 0 {
			return playback.Plan{Mode: playback.Direct}
		}
		plan = playback.DecideAudio(src, universalCaps(list, f))
	} else {
		plan = playback.ForRequest(src, streamWant(ps), 0)
	}
	if max := ps.int("MaxStreamingBitrate", ps.int("AudioBitRate", 0)); max > 0 && totalBitrate(f.Streams) > int64(max) {
		plan = playback.Plan{Mode: playback.Transcode, Audio: playback.Encode, Target: playback.TargetAAC}
	}
	return plan
}

// streamWant is what a plain /Audio/{id}/stream request asks for: the codec
// or container it names. Naming none is direct play.
func streamWant(ps params) string {
	if c := ps.str("AudioCodec"); c != "" {
		return c
	}
	return ps.str("Container")
}

// instantMix is /Items|Albums|Artists|Playlists/{id}/InstantMix: a shuffled
// set of tracks from the artist, album, playlist, or around a track.
func (a *api) instantMix(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err := parseID(r.PathValue("itemId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	limit := readParams(r).int("Limit", 100)
	if v, err := a.Catalog.PlaylistByID(r.Context(), id); err == nil {
		items := make([]catalog.Item, len(v.Tracks))
		for i, t := range v.Tracks {
			items[i] = t.Item
		}
		rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
		a.writeItems(w, r, catalog.Page{Items: items[:min(limit, len(items))], Total: len(items), UserData: v.UserData}, nil)
		return
	}
	it, err := a.Catalog.Item(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) || (err == nil && !it.Kind.IsMusic()) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	q := catalog.Query{Kinds: []media.ItemKind{media.Track}, Sort: catalog.SortRandom, Limit: limit}
	switch it.Kind {
	case media.Artist:
		q.SeriesID = &it.ID
	case media.Album:
		q.ParentID = &it.ID
	default:
		q.SeriesID = it.SeriesID
	}
	page, err := a.Catalog.Items(r.Context(), q)
	if err == nil && it.Kind == media.Track {
		page.Items = append([]catalog.Item{it}, withoutItem(page.Items, it.ID)...)
	}
	a.writeItems(w, r, page, err)
}

func withoutItem(items []catalog.Item, id uuid.UUID) []catalog.Item {
	out := make([]catalog.Item, 0, len(items))
	for _, it := range items {
		if it.ID != id {
			out = append(out, it)
		}
	}
	return out
}

// scrobbleIfPlayed counts a play when a listener stops a track far enough in.
func (a *api) scrobbleIfPlayed(ctx context.Context, id uuid.UUID, posMs int64) error {
	f, err := a.Catalog.File(ctx, id)
	if err != nil || f.Kind != media.Track || !media.ScrobbleDue(posMs, f.DurationMs) {
		return err
	}
	_, err = a.Catalog.Scrobble(ctx, id)
	return err
}

// containerCodecs is what a bare container name in a universal Container list
// carries ("mp3" means MP3 audio). A container with no fixed codec keeps the
// fallback, the file's own.
func containerCodecs(container string, fallback []string) []string {
	switch strings.ToLower(container) {
	case "mp3":
		return []string{"mp3"}
	case "flac":
		return []string{"flac"}
	case "aac":
		return []string{"aac"}
	case "opus":
		return []string{"opus"}
	case "m4a", "m4b":
		return []string{"aac", "alac"}
	case "ogg", "oga", "webma", "webm":
		return []string{"vorbis", "opus", "flac"}
	case "wav":
		return []string{"pcm_s16le", "pcm_s24le", "pcm_s32le", "pcm_f32le"}
	}
	return fallback
}
