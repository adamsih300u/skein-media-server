package subsonic

import (
	"github.com/adamsih300u/skein/internal/catalog"
)

func (a *api) radioRoutes(t map[string]handler) {
	t["getinternetradiostations"] = a.stations
	t["createinternetradiostation"] = a.createStation
	t["updateinternetradiostation"] = a.updateStation
	t["deleteinternetradiostation"] = a.deleteStation
}

// stationOf hands clients the station's own address: Subsonic clients play
// radio from it directly. Only stations the caller may use are listed.
func stationOf(s catalog.Station) RadioStation {
	return RadioStation{ID: s.ID.String(), Name: s.Name, StreamURL: s.StreamUrl, HomepageURL: s.Homepage}
}

func (a *api) stations(c *call) {
	list, err := a.Catalog.Stations(c.r.Context())
	if c.check(err) {
		return
	}
	out := &RadioStations{Station: make([]RadioStation, len(list))}
	for i, s := range list {
		out.Station[i] = stationOf(s)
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
