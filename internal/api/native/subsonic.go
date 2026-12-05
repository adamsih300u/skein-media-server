package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
)

// GetSubsonicAccess shows the caller's app password for Subsonic clients.
func (s *Server) GetSubsonicAccess(ctx context.Context, _ apitypes.GetSubsonicAccessRequestObject) (apitypes.GetSubsonicAccessResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	secret, err := s.Auth.SubsonicSecret(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	return apitypes.GetSubsonicAccess200JSONResponse{Username: p.UserName, AppPassword: secret}, nil
}

// ResetSubsonicAccess replaces the caller's app password.
func (s *Server) ResetSubsonicAccess(ctx context.Context, _ apitypes.ResetSubsonicAccessRequestObject) (apitypes.ResetSubsonicAccessResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	secret, err := s.Auth.ResetSubsonicSecret(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	return apitypes.ResetSubsonicAccess200JSONResponse{Username: p.UserName, AppPassword: secret}, nil
}
