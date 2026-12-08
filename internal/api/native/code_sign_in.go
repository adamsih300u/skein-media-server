package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/httpserver"
)

// linkPath is the web page where a code is typed.
const linkPath = "/web/link"

// StartCodeSignIn hands a device a code to show.
func (s *Server) StartCodeSignIn(ctx context.Context, req apitypes.StartCodeSignInRequestObject) (apitypes.StartCodeSignInResponseObject, error) {
	b := req.Body
	dev := auth.Device{ID: b.DeviceId, Name: deref(b.DeviceName), Client: deref(b.Client), Version: deref(b.ClientVersion)}
	r := requestFrom(ctx)
	t, err := s.Auth.StartCode(ctx, dev, s.Proxies.ClientIP(r))
	switch {
	case errors.Is(err, auth.ErrNeedsDevice):
		return apitypes.StartCodeSignIn400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, auth.ErrTooManyCodes):
		return apitypes.StartCodeSignIn429JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.StartCodeSignIn200JSONResponse{
		Code: t.Code, Secret: t.Secret, LinkUrl: httpserver.BaseURL(r) + linkPath,
		ExpiresInSeconds: int(auth.CodeTTL.Seconds()), PollSeconds: int(auth.CodePoll.Seconds()),
	}, nil
}

// ClaimCodeSignIn opens the device's session once approved.
func (s *Server) ClaimCodeSignIn(ctx context.Context, req apitypes.ClaimCodeSignInRequestObject) (apitypes.ClaimCodeSignInResponseObject, error) {
	p, err := s.Auth.ClaimCode(ctx, req.Body.Secret)
	switch {
	case errors.Is(err, auth.ErrCodePending):
		return apitypes.ClaimCodeSignIn202Response{}, nil
	case errors.Is(err, auth.ErrCodeUnknown):
		return apitypes.ClaimCodeSignIn404JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrDisabled):
		return apitypes.ClaimCodeSignIn403JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.ClaimCodeSignIn200JSONResponse{SessionJSONResponse: sessionBody(p)}, nil
}

// GetCodeRequest shows the signed-in person which device is asking.
func (s *Server) GetCodeRequest(ctx context.Context, req apitypes.GetCodeRequestRequestObject) (apitypes.GetCodeRequestResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	c, err := s.Auth.LookupCode(ctx, p, req.Code)
	if _, ok := auth.AsThrottled(err); ok {
		return apitypes.GetCodeRequest429JSONResponse(errBody(err.Error())), nil
	}
	switch {
	case errors.Is(err, auth.ErrCodeUnknown):
		return apitypes.GetCodeRequest404JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.GetCodeRequest200JSONResponse{
		DeviceName: c.Device.Name, Client: c.Device.Client, Address: c.ClientIP, RequestedAt: c.RequestedAt,
	}, nil
}

// ApproveCodeSignIn signs the waiting device in as the caller.
func (s *Server) ApproveCodeSignIn(ctx context.Context, req apitypes.ApproveCodeSignInRequestObject) (apitypes.ApproveCodeSignInResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	err := s.Auth.ApproveCode(ctx, p, req.Code)
	if _, ok := auth.AsThrottled(err); ok {
		return apitypes.ApproveCodeSignIn429JSONResponse(errBody(err.Error())), nil
	}
	switch {
	case errors.Is(err, auth.ErrCodeUnknown):
		return apitypes.ApproveCodeSignIn404JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.ApproveCodeSignIn204Response{}, nil
}
