package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/netpolicy"
)

// GetNetworkSettings returns the local networks and remote limit (admin).
func (s *Server) GetNetworkSettings(ctx context.Context, _ apitypes.GetNetworkSettingsRequestObject) (apitypes.GetNetworkSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetNetworkSettings403JSONResponse(errBody(adminOnly)), nil
	}
	view, err := s.networkView(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetNetworkSettings200JSONResponse(view), nil
}

// SetNetworkSettings saves them (admin).
func (s *Server) SetNetworkSettings(ctx context.Context, req apitypes.SetNetworkSettingsRequestObject) (apitypes.SetNetworkSettingsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetNetworkSettings403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Network.Set(ctx, netpolicy.Settings{LocalNetworks: req.Body.LocalNetworks, RemoteMaxKbps: req.Body.RemoteMaxKbps})
	if errors.Is(err, netpolicy.ErrInvalid) {
		return apitypes.SetNetworkSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	view, err := s.networkView(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SetNetworkSettings200JSONResponse(view), nil
}

func (s *Server) networkView(ctx context.Context) (apitypes.NetworkSettingsView, error) {
	set, err := s.Network.Get(ctx)
	if err != nil {
		return apitypes.NetworkSettingsView{}, err
	}
	seen := s.Network.See(requestFrom(ctx), set)
	return apitypes.NetworkSettingsView{
		Settings:    apitypes.NetworkSettings{LocalNetworks: set.LocalNetworks, RemoteMaxKbps: set.RemoteMaxKbps},
		YourAddress: seen.Address, YourAddressIsLocal: seen.Local, UntrustedProxy: seen.UntrustedProxy,
	}, nil
}
