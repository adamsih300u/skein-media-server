package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/version"
)

// GetSystemInfo reports server identity.
func (s *Server) GetSystemInfo(context.Context, apitypes.GetSystemInfoRequestObject) (apitypes.GetSystemInfoResponseObject, error) {
	roles := make([]apitypes.Role, 0, len(s.Info.Roles.Strings()))
	for _, r := range s.Info.Roles.Strings() {
		roles = append(roles, apitypes.Role(r))
	}
	providers := make([]apitypes.ProviderStatus, len(s.Info.Providers))
	for i, p := range s.Info.Providers {
		providers[i] = apitypes.ProviderStatus{
			Name: apitypes.ArtProvider(p.Name), Enabled: p.Enabled,
			KeySource: apitypes.ProviderStatusKeySource(p.KeySource), PersonalKey: p.PersonalKey,
		}
	}
	return apitypes.GetSystemInfo200JSONResponse{
		Id: string(s.Info.ID), Name: s.Info.Name, Product: version.ProductName,
		Version: version.Version, JellyfinCompat: version.JellyfinCompat, Roles: roles, Providers: providers,
	}, nil
}

// GetSetupState reports whether the first admin still needs creating.
func (s *Server) GetSetupState(ctx context.Context, _ apitypes.GetSetupStateRequestObject) (apitypes.GetSetupStateResponseObject, error) {
	needs, err := s.Auth.NeedsSetup(ctx)
	return apitypes.GetSetupState200JSONResponse{NeedsSetup: needs}, err
}

// CompleteSetup creates the first admin and signs them in.
func (s *Server) CompleteSetup(ctx context.Context, req apitypes.CompleteSetupRequestObject) (apitypes.CompleteSetupResponseObject, error) {
	_, err := s.Auth.CreateFirstAdmin(ctx, req.Body.Username, req.Body.Password)
	switch {
	case errors.Is(err, auth.ErrSetupDone):
		return apitypes.CompleteSetup409JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrWeakInput):
		return apitypes.CompleteSetup400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	p, err := s.Auth.Login(ctx, req.Body.Username, req.Body.Password, device(*req.Body))
	if err != nil {
		return nil, err
	}
	return apitypes.CompleteSetup200JSONResponse{SessionJSONResponse: sessionBody(p)}, nil
}

// Login opens a session.
func (s *Server) Login(ctx context.Context, req apitypes.LoginRequestObject) (apitypes.LoginResponseObject, error) {
	p, err := s.Auth.Login(ctx, req.Body.Username, req.Body.Password, device(*req.Body))
	if errors.Is(err, auth.ErrInvalidCredentials) {
		return apitypes.Login401JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.Login200JSONResponse{SessionJSONResponse: sessionBody(p)}, nil
}

// Logout ends the caller's session.
func (s *Server) Logout(ctx context.Context, _ apitypes.LogoutRequestObject) (apitypes.LogoutResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	return apitypes.Logout204Response{}, s.Auth.Logout(ctx, p.Token)
}

// GetMe returns the caller.
func (s *Server) GetMe(ctx context.Context, _ apitypes.GetMeRequestObject) (apitypes.GetMeResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	return apitypes.GetMe200JSONResponse(userBody(p)), nil
}

func device(c apitypes.Credentials) auth.Device {
	d := auth.Device{Client: "Skein Web", Version: version.Version}
	if c.DeviceId != nil {
		d.ID = *c.DeviceId
	}
	if c.DeviceName != nil {
		d.Name = *c.DeviceName
	}
	return d
}

func userBody(p auth.Principal) apitypes.User {
	return apitypes.User{Id: p.UserID, Name: p.UserName, IsAdmin: p.IsAdmin}
}

func sessionBody(p auth.Principal) apitypes.SessionJSONResponse {
	return apitypes.SessionJSONResponse{Token: p.Token, User: userBody(p)}
}
