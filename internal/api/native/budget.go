package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/budget"
)

// GetBudget reports how much of the caller's viewing allowance is left.
func (s *Server) GetBudget(ctx context.Context, _ apitypes.GetBudgetRequestObject) (apitypes.GetBudgetResponseObject, error) {
	st, err := s.Catalog.Budget(ctx, isAdmin(ctx))
	if err != nil {
		return nil, err
	}
	return apitypes.GetBudget200JSONResponse(statusBody(st)), nil
}

// SetBudget limits an account's viewing time (admin).
func (s *Server) SetBudget(ctx context.Context, req apitypes.SetBudgetRequestObject) (apitypes.SetBudgetResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetBudget403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	err := s.Auth.SetBudget(ctx, req.Id, budget.Limit{Minutes: b.MaxMinutes, Hours: b.WindowHours})
	switch {
	case errors.Is(err, auth.ErrBadBudget):
		return apitypes.SetBudget400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, auth.ErrUserNotFound):
		return apitypes.SetBudget404JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetBudget200JSONResponse(*b), nil
}

// ClearBudget removes an account's viewing limit (admin).
func (s *Server) ClearBudget(ctx context.Context, req apitypes.ClearBudgetRequestObject) (apitypes.ClearBudgetResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.ClearBudget403JSONResponse(errBody(adminOnly)), nil
	}
	switch err := s.Auth.ClearBudget(ctx, req.Id); {
	case errors.Is(err, auth.ErrUserNotFound):
		return apitypes.ClearBudget404JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.ClearBudget204Response{}, nil
}

// refuseIfSpent is the check every playback start makes: nil when the
// caller may start something new, otherwise the status to show them.
func (s *Server) refuseIfSpent(ctx context.Context) (*budget.Status, error) {
	st, err := s.Catalog.Budget(ctx, isAdmin(ctx))
	if err != nil || !st.Exhausted() {
		return nil, err
	}
	return &st, nil
}

// statusBody is the wire form of a budget status; minutes round up so a
// few seconds used still shows as used.
func statusBody(st budget.Status) apitypes.BudgetStatus {
	if st.Limit == nil {
		return apitypes.BudgetStatus{}
	}
	used, left := (st.UsedSeconds+59)/60, st.LeftSeconds()/60
	return apitypes.BudgetStatus{
		Limited: true, MaxMinutes: &st.Limit.Minutes, WindowHours: &st.Limit.Hours,
		UsedMinutes: &used, LeftMinutes: &left, NextAt: st.NextAt,
	}
}

func budgetBody(l *budget.Limit) *apitypes.BudgetLimit {
	if l == nil {
		return nil
	}
	return &apitypes.BudgetLimit{MaxMinutes: l.Minutes, WindowHours: l.Hours}
}
