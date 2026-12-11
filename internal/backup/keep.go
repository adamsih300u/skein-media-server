package backup

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// The admin's keep number: its default and range (ADR 0060).
const (
	DefaultKeep = 7
	MinKeep     = 1
	MaxKeep     = 60
	keepName    = "backup_keep"
)

// ErrKeep marks a keep number out of range.
var ErrKeep = fmt.Errorf("keep must be between %d and %d", MinKeep, MaxKeep)

// KeepSetting stores how many backups the server keeps.
type KeepSetting interface {
	Keep(ctx context.Context) (int, error)
	SetKeep(ctx context.Context, n int) error
}

type keepStore struct{ q *dbq.Queries }

// NewKeepSetting keeps the number in server_values, shared by every pod.
func NewKeepSetting(pool *pgxpool.Pool) KeepSetting { return keepStore{dbq.New(pool)} }

func (k keepStore) Keep(ctx context.Context) (int, error) {
	raw, err := k.q.GetServerValue(ctx, keepName)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultKeep, nil
	}
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < MinKeep || n > MaxKeep {
		return DefaultKeep, nil
	}
	return n, nil
}

func (k keepStore) SetKeep(ctx context.Context, n int) error {
	if n < MinKeep || n > MaxKeep {
		return ErrKeep
	}
	return k.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: keepName, Value: strconv.Itoa(n)})
}
