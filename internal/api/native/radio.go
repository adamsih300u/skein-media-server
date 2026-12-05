package native

import (
	"context"
	"errors"
	"net/http"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/radio"
)

const msgNoStation = "station not found"

func stationBody(st catalog.Station) apitypes.Station {
	return apitypes.Station{
		Id: st.ID, Name: st.Name, StreamUrl: st.StreamUrl, Homepage: st.Homepage,
		Shared: st.Shared, Tags: append([]string{}, st.Tags...),
	}
}

func stationInput(in apitypes.StationInput) catalog.StationInput {
	return catalog.StationInput{Name: in.Name, StreamURL: in.StreamUrl, Homepage: val(in.Homepage), Tags: val(in.Tags)}
}

// ListStations lists the caller's stations and the shared ones they may use.
func (s *Server) ListStations(ctx context.Context, _ apitypes.ListStationsRequestObject) (apitypes.ListStationsResponseObject, error) {
	list, err := s.Catalog.Stations(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListStations200JSONResponse, len(list))
	for i, st := range list {
		out[i] = stationBody(st)
	}
	return out, nil
}

// CreateStation adds a personal station, or a shared one for an admin.
func (s *Server) CreateStation(ctx context.Context, req apitypes.CreateStationRequestObject) (apitypes.CreateStationResponseObject, error) {
	in := stationInput(*req.Body)
	var st catalog.Station
	var err error
	if val(req.Body.Shared) {
		if !isAdmin(ctx) {
			return apitypes.CreateStation403JSONResponse(errBody(adminOnly)), nil
		}
		id, cerr := s.Catalog.CreateSharedStation(ctx, in)
		if err = cerr; err == nil {
			st, err = s.Catalog.Station(ctx, id)
		}
	} else {
		st, err = s.Catalog.CreateStation(ctx, in)
	}
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.CreateStation400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateStation201JSONResponse(stationBody(st)), nil
}

// UpdateStation edits a station: the caller's own, or a shared one for an admin.
func (s *Server) UpdateStation(ctx context.Context, req apitypes.UpdateStationRequestObject) (apitypes.UpdateStationResponseObject, error) {
	in := stationInput(*req.Body)
	st, err := s.Catalog.Station(ctx, req.Id)
	if err == nil && st.Shared {
		if !isAdmin(ctx) {
			return apitypes.UpdateStation403JSONResponse(errBody(adminOnly)), nil
		}
		if err = s.Catalog.UpdateSharedStation(ctx, req.Id, in); err == nil {
			st, err = s.Catalog.Station(ctx, req.Id)
		}
	} else if err == nil {
		st, err = s.Catalog.UpdateStation(ctx, req.Id, in)
	}
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.UpdateStation404JSONResponse(errBody(msgNoStation)), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.UpdateStation400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdateStation200JSONResponse(stationBody(st)), nil
}

// DeleteStation removes a station: the caller's own, or a shared one for an admin.
func (s *Server) DeleteStation(ctx context.Context, req apitypes.DeleteStationRequestObject) (apitypes.DeleteStationResponseObject, error) {
	st, err := s.Catalog.Station(ctx, req.Id)
	if err == nil && st.Shared {
		if !isAdmin(ctx) {
			return apitypes.DeleteStation403JSONResponse(errBody(adminOnly)), nil
		}
		err = s.Catalog.DeleteSharedStation(ctx, req.Id)
	} else if err == nil {
		err = s.Catalog.DeleteStation(ctx, req.Id)
	}
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.DeleteStation404JSONResponse(errBody(msgNoStation)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.DeleteStation204Response{}, nil
}

// GetStationStream relays a station's audio. The station must be one the
// caller may use; the address check happens when the connection is made.
func (s *Server) GetStationStream(ctx context.Context, req apitypes.GetStationStreamRequestObject) (apitypes.GetStationStreamResponseObject, error) {
	st, err := s.Catalog.Station(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetStationStream404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	if s.Radio == nil {
		return apitypes.GetStationStream503Response{}, nil
	}
	return radioResponse{r: requestFrom(ctx), proxy: s.Radio, url: st.StreamUrl}, nil
}

type radioResponse struct {
	r     *http.Request
	proxy *radio.Proxy
	url   string
}

func (v radioResponse) VisitGetStationStreamResponse(w http.ResponseWriter) error {
	v.proxy.Serve(v.r.Context(), w, v.r, v.url)
	return nil
}
