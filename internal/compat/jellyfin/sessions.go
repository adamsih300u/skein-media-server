package jellyfin

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/nowplaying"
)

// maxReportBody bounds a playback report, which is a few hundred bytes.
const maxReportBody = 64 << 10

// PlaybackReport is the part of Jellyfin's PlaybackStart/Progress/StopInfo
// that Skein uses.
type PlaybackReport struct {
	ItemID        string `json:"ItemId"`
	PositionTicks int64  `json:"PositionTicks"`
	IsPaused      bool   `json:"IsPaused"`
}

// reportPlayback records where the caller is. Jellyfin sends a start, then
// progress ticks, then a stop; all three carry the position, and the
// catalog's one settle rule (watched past 90%, resume past 30 s) applies to
// each. The start report only announces the session, so it saves no position.
// All three feed Now Playing.
func (a *api) reportPlayback(record, stopped bool) authed {
	return func(w http.ResponseWriter, r *http.Request, p auth.Principal) {
		var rep PlaybackReport
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReportBody)).Decode(&rep); err != nil {
			http.Error(w, "bad request body", http.StatusBadRequest)
			return
		}
		id, err := parseID(rep.ItemID)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		posMs := rep.PositionTicks / ticksPerMs
		if _, err := a.Catalog.File(r.Context(), id); errors.Is(err, catalog.ErrNotFound) {
			http.NotFound(w, r)
			return
		} else if a.fail(w, r, err) {
			return
		}
		if stopped {
			a.NowPlaying.Stopped(r.Context(), p, id)
		} else {
			a.NowPlaying.Playing(r.Context(), p, r, nowplaying.State{
				Media: id, Kind: nowplaying.Item, PositionMs: posMs, Paused: rep.IsPaused,
			})
		}
		if !record {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, err = a.Catalog.ReportProgress(r.Context(), id, posMs)
		if err == nil && stopped {
			err = a.scrobbleIfPlayed(r.Context(), id, posMs)
		}
		if errors.Is(err, catalog.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if a.fail(w, r, err) {
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// resume lists the caller's unfinished movies, episodes and audiobooks, each
// book as the part it is in.
func (a *api) resume(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	page, err := a.Catalog.ResumePlayable(r.Context(), readParams(r).int("Limit", 0))
	a.writeItems(w, r, page, err)
}

// nextUp is GET /Shows/NextUp: the next unwatched episode of each show the
// caller is following, optionally for one SeriesId.
func (a *api) nextUp(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	ps := readParams(r)
	page, err := a.Catalog.NextUp(r.Context(), ps.id("SeriesId"), ps.int("Limit", 0))
	a.writeItems(w, r, page, err)
}

// writeItems sends a playable-item page with metadata and media sources.
func (a *api) writeItems(w http.ResponseWriter, r *http.Request, page catalog.Page, err error) {
	if a.fail(w, r, err) {
		return
	}
	dtos, err := a.dtos(r.Context(), page.Items, nil, page.UserData)
	if a.fail(w, r, err) || a.fail(w, r, a.withMetadata(r.Context(), page.Items, dtos)) {
		return
	}
	withSources(page.Items, dtos)
	httpserver.WriteJSON(w, http.StatusOK, QueryResult[BaseItemDto]{Items: dtos, TotalRecordCount: page.Total})
}

// withSources adds each playable item's media sources, offered for direct
// play; PlaybackInfo is what decides the real route.
func withSources(items []catalog.Item, dtos []BaseItemDto) {
	for i, it := range items {
		if !it.Kind.Playable() {
			continue
		}
		s := source{id: it.ID, streams: it.Streams}
		if it.Container != nil {
			s.container = *it.Container
		}
		if it.DurationMs != nil {
			s.durationMs = *it.DurationMs
		}
		dtos[i].MediaSources = []MediaSourceInfo{sourceInfo(s, nil, "")}
	}
}

// registerPlayback mounts everything a client needs to play an item.
func (a *api) registerPlayback(mux *http.ServeMux) {
	info := a.requireUser(a.playbackInfo)
	mux.HandleFunc("GET /items/{itemId}/playbackinfo", info)
	mux.HandleFunc("POST /items/{itemId}/playbackinfo", info)
	mux.HandleFunc("GET /videos/{itemId}/{file}", a.requireUser(a.videoStream))
	mux.HandleFunc("GET /videos/{itemId}/hls/{session}/{name}", a.requireUser(a.hlsFile))

	mux.HandleFunc("POST /sessions/playing", a.requireUser(a.reportPlayback(false, false)))
	mux.HandleFunc("POST /sessions/playing/progress", a.requireUser(a.reportPlayback(true, false)))
	mux.HandleFunc("POST /sessions/playing/stopped", a.requireUser(a.reportPlayback(true, true)))
	mux.HandleFunc("POST /sessions/playing/ping", a.requireUser(noContent))

	mux.HandleFunc("GET /shows/nextup", a.requireUser(a.nextUp))

	resume := a.requireUser(a.resume)
	mux.HandleFunc("GET /useritems/resume", resume)
	mux.HandleFunc("GET /users/{userId}/items/resume", resume)

	suggestions := a.requireUser(a.suggestions)
	mux.HandleFunc("GET /items/suggestions", suggestions)
	mux.HandleFunc("GET /users/{userId}/suggestions", suggestions)
}

// suggestions is GET /Items/Suggestions: what other users recommended to the
// caller, through the same catalog call as the web "Recommended for you" row.
func (a *api) suggestions(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	recs, err := a.Catalog.Recommendations(r.Context(), readParams(r).int("Limit", 0))
	if err != nil {
		a.writeItems(w, r, catalog.Page{}, err)
		return
	}
	page := catalog.Page{UserData: recs.UserData, Total: len(recs.Items)}
	for _, rec := range recs.Items {
		page.Items = append(page.Items, rec.Item)
	}
	a.writeItems(w, r, page, nil)
}
