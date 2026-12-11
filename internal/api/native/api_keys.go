package native

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
)

// ListApiKeys lists the caller's keys.
func (s *Server) ListApiKeys(ctx context.Context, _ apitypes.ListApiKeysRequestObject) (apitypes.ListApiKeysResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	rows, err := s.Auth.Keys(ctx, p)
	if err != nil {
		return nil, err
	}
	online, err := s.onlineWorkers(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListApiKeys200JSONResponse, len(rows))
	for i, k := range rows {
		out[i] = apitypes.ApiKey{
			Id: k.ID, Name: k.Name, Scope: apitypes.ApiKeyScope(k.Scope), UserName: k.UserName,
			CreatedAt: k.CreatedAt, LastUsedAt: k.LastUsedAt, Copyable: k.Copyable,
			Workers: int(k.Workers), WorkersOnline: online[k.ID],
		}
	}
	return out, nil
}

// onlineWorkers counts the connected workers behind each worker key.
func (s *Server) onlineWorkers(ctx context.Context) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if s.Workers == nil {
		return out, nil
	}
	list, err := s.Workers.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range list {
		if w.Online {
			out[w.KeyID]++
		}
	}
	return out, nil
}

// CreateApiKey makes a key.
func (s *Server) CreateApiKey(ctx context.Context, req apitypes.CreateApiKeyRequestObject) (apitypes.CreateApiKeyResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	key, row, err := s.Auth.CreateKey(ctx, p, req.Body.Name, auth.KeyScope(req.Body.Scope))
	switch {
	case errors.Is(err, auth.ErrKeyInput):
		return apitypes.CreateApiKey400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, auth.ErrKeyAdmin):
		return apitypes.CreateApiKey403JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.CreateApiKey201JSONResponse{Id: row.ID, Key: key}, nil
}

// GetApiKeySecret returns a key again, for copying.
func (s *Server) GetApiKeySecret(ctx context.Context, req apitypes.GetApiKeySecretRequestObject) (apitypes.GetApiKeySecretResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	key, err := s.Auth.KeySecret(ctx, p, req.Id)
	if errors.Is(err, auth.ErrKeyNotFound) {
		return apitypes.GetApiKeySecret404JSONResponse(errBody("this key cannot be copied")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetApiKeySecret200JSONResponse{Key: key}, nil
}

// DeleteApiKey revokes one.
func (s *Server) DeleteApiKey(ctx context.Context, req apitypes.DeleteApiKeyRequestObject) (apitypes.DeleteApiKeyResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	err := s.Auth.DeleteKey(ctx, p, req.Id)
	if errors.Is(err, auth.ErrKeyNotFound) {
		return apitypes.DeleteApiKey404JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.DeleteApiKey204Response{}, nil
}
