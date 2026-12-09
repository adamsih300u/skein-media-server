package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
)

// ListUsers lists accounts (admin).
func (s *Server) ListUsers(ctx context.Context, _ apitypes.ListUsersRequestObject) (apitypes.ListUsersResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ListUsers403JSONResponse(errBody(adminOnly)), nil
	}
	users, err := s.Auth.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListUsers200JSONResponse, len(users))
	for i, u := range users {
		out[i] = accountBody(u)
	}
	return out, nil
}

// CreateUser adds an account (admin).
func (s *Server) CreateUser(ctx context.Context, req apitypes.CreateUserRequestObject) (apitypes.CreateUserResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.CreateUser403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	n := auth.NewUser{Name: b.Name, Password: b.Password, IsAdmin: deref(b.IsAdmin), AllLibraries: true}
	if b.AllLibraries != nil {
		n.AllLibraries = *b.AllLibraries
	}
	if b.Libraries != nil {
		n.Libraries = *b.Libraries
	}
	u, err := s.Auth.CreateUser(ctx, n)
	switch {
	case errors.Is(err, auth.ErrWeakInput):
		return apitypes.CreateUser400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, auth.ErrNameTaken):
		return apitypes.CreateUser409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.CreateUser201JSONResponse(accountBody(u)), nil
}

// UpdateUser changes an account (admin).
func (s *Server) UpdateUser(ctx context.Context, req apitypes.UpdateUserRequestObject) (apitypes.UpdateUserResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.UpdateUser403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	u, err := s.Auth.UpdateUser(ctx, req.Id, auth.UserPatch{
		Name: b.Name, IsAdmin: b.IsAdmin, Disabled: b.Disabled, AllLibraries: b.AllLibraries, Libraries: b.Libraries,
		AllowTags: b.AllowTags, BlockTags: b.BlockTags, Podcasts: b.Podcasts, LiveTV: b.LiveTv, Filtered: b.LanguageFilter,
	})
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		return apitypes.UpdateUser404JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrWeakInput):
		return apitypes.UpdateUser400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, auth.ErrLastAdmin), errors.Is(err, auth.ErrNameTaken):
		return apitypes.UpdateUser409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdateUser200JSONResponse(accountBody(u)), nil
}

// DeleteUser removes an account (admin).
func (s *Server) DeleteUser(ctx context.Context, req apitypes.DeleteUserRequestObject) (apitypes.DeleteUserResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.DeleteUser403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Auth.DeleteUser(ctx, req.Id)
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		return apitypes.DeleteUser404JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrLastAdmin):
		return apitypes.DeleteUser409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.DeleteUser204Response{}, nil
}

// ResetPassword sets another account's password (admin).
func (s *Server) ResetPassword(ctx context.Context, req apitypes.ResetPasswordRequestObject) (apitypes.ResetPasswordResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ResetPassword403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Auth.ResetPassword(ctx, req.Id, req.Body.Password)
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		return apitypes.ResetPassword404JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrWeakInput):
		return apitypes.ResetPassword400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.ResetPassword204Response{}, nil
}

// ChangePassword changes the caller's own password.
func (s *Server) ChangePassword(ctx context.Context, req apitypes.ChangePasswordRequestObject) (apitypes.ChangePasswordResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	err := s.Auth.ChangePassword(ctx, p, req.Body.CurrentPassword, req.Body.NewPassword)
	switch {
	case errors.Is(err, auth.ErrWrongPassword):
		return apitypes.ChangePassword403JSONResponse(errBody(err.Error())), nil
	case errors.Is(err, auth.ErrWeakInput):
		return apitypes.ChangePassword400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.ChangePassword204Response{}, nil
}

func accountBody(u auth.UserInfo) apitypes.Account {
	return apitypes.Account{
		Id: u.ID, Name: u.Name, IsAdmin: u.IsAdmin, Disabled: u.Disabled,
		AllLibraries: u.AllLibraries, Libraries: u.Libraries, AllowTags: u.AllowTags, BlockTags: u.BlockTags,
		Podcasts: u.Podcasts, LiveTv: u.LiveTV, LanguageFilter: u.Filtered, Budget: budgetBody(u.Budget), CreatedAt: u.CreatedAt,
		LastSignInAt: u.LastSignInAt, LastActiveAt: u.LastActiveAt,
	}
}

// deref is an optional body field, or its zero value when left out.
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
