package subsonic

import (
	"net/url"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/nowplaying"
)

// authParams are the credentials a client sent. They go back into the relay
// address, because Subsonic clients play a station from the address alone.
var authParams = []string{"u", "p", "t", "s", "apiKey", "v", "c"}

func (a *api) radioRoutes(t map[string]handler) {
	t["getinternetradiostations"] = a.stations
	t["createinternetradiostation"] = a.createStation
	t["updateinternetradiostation"] = a.updateStation
	t["deleteinternetradiostation"] = a.deleteStation
}

// relayURL is where a client plays a station: this server's stream call, so
// the address guard and stream limits apply and the station never sees the
// listener. It carries the caller's own credentials, as any Subsonic URL does.
func (c *call) relayURL(id uuid.UUID) string {
	q := url.Values{"id": {id.String()}}
	for _, k := range authParams {
		if v := c.v.Get(k); v != "" {
			q.Set(k, v)
		}
	}
	scheme := "http"
	if c.r.TLS != nil || c.r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + c.r.Host + "/rest/stream?" + q.Encode()
}

func (c *call) stationOf(s catalog.Station) RadioStation {
	return RadioStation{ID: s.ID.String(), Name: s.Name, StreamURL: c.relayURL(s.ID), HomepageURL: s.Homepage}
}

// relayStation plays a station through the proxy when id names one the
// caller may use, and reports whether it did.
func (c *call) relayStation(id uuid.UUID) bool {
	st, err := c.Catalog.Station(c.r.Context(), id)
	if err != nil || c.Radio == nil {
		return false
	}
	done := c.NowPlaying.WhileOpen(c.p, c.r, nowplaying.State{Media: id, Kind: nowplaying.Station})
	defer done()
	c.Radio.Serve(c.r.Context(), c.w, c.r, st.StreamUrl)
	return true
}

func (a *api) stations(c *call) {
	list, err := a.Catalog.Stations(c.r.Context())
	if c.check(err) {
		return
	}
	out := &RadioStations{Station: make([]RadioStation, len(list))}
	for i, s := range list {
		out.Station[i] = c.stationOf(s)
	}
	c.wrap(func(r *Response) { r.InternetRadioStations = out })
}

func (c *call) stationInput() catalog.StationInput {
	return catalog.StationInput{Name: c.str("name"), StreamURL: c.str("streamUrl"), Homepage: c.str("homepageUrl")}
}

// createStation adds a personal station; shared ones are made in the web UI.
func (a *api) createStation(c *call) {
	if _, err := a.Catalog.CreateStation(c.r.Context(), c.stationInput()); !c.check(err) {
		okEmpty(c)
	}
}

func (a *api) updateStation(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	if _, err := a.Catalog.UpdateStation(c.r.Context(), id, c.stationInput()); !c.check(err) {
		okEmpty(c)
	}
}

func (a *api) deleteStation(c *call) {
	id, ok := c.id("id")
	if !ok {
		return
	}
	if !c.check(a.Catalog.DeleteStation(c.r.Context(), id)) {
		okEmpty(c)
	}
}
