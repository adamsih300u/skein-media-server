package jellyfin

// The calls sync tools such as WatchState make on top of what players use
// (ADR 0015). Skein is an ordinary Jellyfin server to them.

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// userDataPatch is Jellyfin's UpdateUserItemDataDto, the parts Skein keeps.
type userDataPatch struct {
	Played                *bool   `json:"Played"`
	PlaybackPositionTicks *looseInt64 `json:"PlaybackPositionTicks"`
	LastPlayedDate        *string `json:"LastPlayedDate"`
	IsFavorite            *bool   `json:"IsFavorite"`
}

// playedDate reads the date a title was watched. Jellyfin sends ISO 8601,
// Emby-style clients send yyyyMMddHHmmss in UTC. Anything else, or a date
// ahead of now, is ignored.
func playedDate(raw string) *time.Time {
	for _, layout := range []string{time.RFC3339Nano, "20060102150405"} {
		if t, err := time.Parse(layout, raw); err == nil && t.Before(time.Now().Add(time.Hour)) {
			return &t
		}
	}
	return nil
}

func (p userDataPatch) state() catalog.UserState {
	st := catalog.UserState{Played: p.Played, IsFavorite: p.IsFavorite}
	if p.PlaybackPositionTicks != nil {
		ms := max(int64(*p.PlaybackPositionTicks)/ticksPerMs, 0)
		st.PositionMs = &ms
	}
	if p.LastPlayedDate != nil {
		st.LastPlayedAt = playedDate(*p.LastPlayedDate)
	}
	return st
}

// updateUserData is POST /Users/{userId}/Items/{id}/UserData and the 10.9+
// /UserItems/{id}/UserData.
func (a *api) updateUserData(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	if !selfOnly(r, p) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	id, err := parseID(r.PathValue("itemId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var body userDataPatch
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	d, err := a.Catalog.SetUserState(r.Context(), id, body.state())
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, userDataDto(id, d))
}

type activeSession struct {
	ID             string `json:"Id"`
	UserID         string `json:"UserId"`
	UserName       string `json:"UserName"`
	Client         string `json:"Client"`
	DeviceID       string `json:"DeviceId"`
	DeviceName     string `json:"DeviceName"`
	LastActivity   string `json:"LastActivityDate"`
	NowPlayingItem struct {
		ID   string `json:"Id"`
		Name string `json:"Name"`
		Type string `json:"Type"`
	} `json:"NowPlayingItem"`
	PlayState struct {
		PositionTicks int64 `json:"PositionTicks"`
		IsPaused      bool  `json:"IsPaused"`
	} `json:"PlayState"`
}

// sessions is GET /Sessions: what is playing now, so a sync tool leaves a live
// position alone. A server key that names no user sees everyone's.
func (a *api) sessions(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	_, named := namedUser(r)
	rows, err := a.NowPlaying.Titles(r.Context(), p.UserID, p.KeyScope == auth.ServerKey && !named)
	if a.fail(w, r, err) {
		return
	}
	out := make([]activeSession, len(rows))
	for i, n := range rows {
		s := &out[i]
		s.ID = formatID(uuid.NewSHA1(n.UserID, []byte(n.Device)))
		s.UserID, s.UserName = formatID(n.UserID), n.UserName
		s.Client, s.DeviceID, s.DeviceName = n.Client, n.Device, n.DeviceName
		s.LastActivity = time.Now().UTC().Format(time.RFC3339Nano)
		s.NowPlayingItem.ID, s.NowPlayingItem.Name = formatID(n.MediaID), n.Name
		s.NowPlayingItem.Type = itemTypes[n.Kind]
		s.PlayState.PositionTicks, s.PlayState.IsPaused = n.PositionMs*ticksPerMs, n.Paused
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

// listingOnly are query keys that say how to answer, not what to list.
var listingOnly = []string{"userid", "fields", "enableuserdata", "enableimages", "api_key", "apikey"}

// asksForRoot reports a bare GET /Users/{id}/Items, which Jellyfin answers
// with the libraries themselves.
func asksForRoot(ps params) bool {
	for k := range ps {
		if !slices.Contains(listingOnly, k) {
			return false
		}
	}
	return true
}

// providerIDs maps Skein's external ids to Jellyfin's names.
func providerIDs(it catalog.Item) map[string]string {
	out := map[string]string{}
	for name, id := range map[string]string{"Tmdb": it.ProviderIds.TMDB, "Imdb": it.ProviderIds.IMDB, "Tvdb": it.ProviderIds.TVDB} {
		if id != "" {
			out[name] = id
		}
	}
	return out
}

// forSync adjusts items for sync tools. Paths are given when asked for, to
// admins and app or server keys only: they show how the server's disks are laid out.
//
// Those keys are also told the file's date as DateCreated, as Jellyfin does by
// default. Sync tools take it as the age of "not watched": told when Skein
// happened to scan the file, they would rank that above every older viewing.
func forSync(r *http.Request, p auth.Principal, items []catalog.Item, out []BaseItemDto) {
	app := p.KeyScope == auth.AppKey || p.KeyScope == auth.ServerKey
	paths := (app || p.IsAdmin) && (len(items) == 1 && r.PathValue("itemId") != "" ||
		slices.ContainsFunc(readParams(r).list("Fields"), func(f string) bool { return strings.EqualFold(f, "Path") }))
	for i, it := range items {
		if paths && it.Path != nil {
			out[i].Path = *it.Path
		}
		if app && it.Mtime != nil {
			out[i].DateCreated = it.Mtime.UTC().Format(time.RFC3339Nano)
		}
	}
}
