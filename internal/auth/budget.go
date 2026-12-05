package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/budget"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// ErrBadBudget is returned for a limit outside budget's bounds.
var ErrBadBudget = errors.New("budget needs 1 to 10080 minutes per 1 to 168 hours")

// SetBudget limits an account's viewing time (admin). Sessions are left
// alone: the limit is read from the database on each playback start.
func (s *Service) SetBudget(ctx context.Context, id uuid.UUID, l budget.Limit) error {
	if !l.Valid() {
		return ErrBadBudget
	}
	if _, err := s.q.GetUser(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return err
	}
	return s.q.SetBudget(ctx, dbq.SetBudgetParams{UserID: id, MaxMinutes: int32(l.Minutes), WindowHours: int32(l.Hours)})
}

// ClearBudget removes an account's viewing limit.
func (s *Service) ClearBudget(ctx context.Context, id uuid.UUID) error {
	if _, err := s.q.GetUser(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return err
	}
	return s.q.ClearBudget(ctx, id)
}

// budgets returns every account's limit by user id.
func (s *Service) budgets(ctx context.Context) (map[uuid.UUID]*budget.Limit, error) {
	rows, err := s.q.ListBudgets(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]*budget.Limit, len(rows))
	for _, r := range rows {
		out[r.UserID] = &budget.Limit{Minutes: int(r.MaxMinutes), Hours: int(r.WindowHours)}
	}
	return out, nil
}

// userBudget returns one account's limit, nil when it has none.
func (s *Service) userBudget(ctx context.Context, id uuid.UUID) (*budget.Limit, error) {
	r, err := s.q.UserBudget(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &budget.Limit{Minutes: int(r.MaxMinutes), Hours: int(r.WindowHours)}, err
}
