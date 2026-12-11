package backup

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	majorName   = "postgres_major"
	upgradeName = "postgres_upgrade"
	// noticeDays is how long the upgrade notice shows.
	noticeDays = 30
)

// Probe reads the database's major version and remembers rises (ADR 0061).
type Probe struct {
	pool *pgxpool.Pool
	q    *dbq.Queries
	now  func() time.Time
}

// NewProbe builds a probe over the server's pool.
func NewProbe(pool *pgxpool.Pool) *Probe { return &Probe{pool: pool, q: dbq.New(pool), now: time.Now} }

// ServerMajor returns the running database's major version.
func (p *Probe) ServerMajor(ctx context.Context) (int, error) {
	var num int
	if err := p.pool.QueryRow(ctx, "SELECT current_setting('server_version_num')::int").Scan(&num); err != nil {
		return 0, err
	}
	return num / 10000, nil
}

// Track stores the major version. When it rose since the last start, Track
// records the change. It returns the notice to show, or "".
func (p *Probe) Track(ctx context.Context, major int) (string, error) {
	raw, err := p.q.GetServerValue(ctx, majorName)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", p.store(ctx, majorName, strconv.Itoa(major))
	case err != nil:
		return "", err
	}
	if before, _ := strconv.Atoi(raw); before != major {
		if before > 0 && before < major {
			note := fmt.Sprintf("%d %d %s", before, major, p.now().UTC().Format("2006-01-02"))
			if err := p.store(ctx, upgradeName, note); err != nil {
				return "", err
			}
		}
		if err := p.store(ctx, majorName, strconv.Itoa(major)); err != nil {
			return "", err
		}
	}
	return p.notice(ctx)
}

func (p *Probe) store(ctx context.Context, name, value string) error {
	return p.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: name, Value: value})
}

func (p *Probe) notice(ctx context.Context) (string, error) {
	raw, err := p.q.GetServerValue(ctx, upgradeName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return noticeText(raw, p.now()), nil
}

// noticeText formats "16 18 2026-12-11", or returns "" after noticeDays.
func noticeText(raw string, now time.Time) string {
	f := strings.Fields(raw)
	if len(f) != 3 {
		return ""
	}
	at, err := time.Parse("2006-01-02", f[2])
	if err != nil || now.Sub(at) > noticeDays*24*time.Hour {
		return ""
	}
	return fmt.Sprintf("The database upgraded from version %s to version %s on %s.", f[0], f[1], f[2])
}
