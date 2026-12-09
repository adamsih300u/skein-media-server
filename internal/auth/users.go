package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/adamsih300u/skein/internal/budget"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrNameTaken     = errors.New("a user with that name already exists")
	ErrLastAdmin     = errors.New("Skein needs at least one enabled admin")
	ErrWrongPassword = errors.New("current password is wrong")
)

// adminLock serialises account changes that could remove the last admin,
// and first-admin setup.
const adminLock = 7302

// UserInfo is an account as admins see it. Libraries is empty when
// AllLibraries is set.
type UserInfo struct {
	ID           uuid.UUID
	Name         string
	IsAdmin      bool
	Disabled     bool
	AllLibraries bool
	Libraries    []uuid.UUID
	AllowTags    []string
	BlockTags    []string
	Podcasts     bool          // may follow podcasts
	LiveTV       bool          // may watch Live TV (admins always may)
	Filtered     bool          // hears the language filter
	Budget       *budget.Limit // nil: no viewing limit
	CreatedAt    time.Time
	LastSignInAt *time.Time // nil: none recorded
	LastActiveAt *time.Time
}

// NewUser is an admin's request to create an account.
type NewUser struct {
	Name, Password string
	IsAdmin        bool
	AllLibraries   bool
	Libraries      []uuid.UUID
}

// UserPatch changes only the fields that are set.
type UserPatch struct {
	Name         *string
	IsAdmin      *bool
	Disabled     *bool
	AllLibraries *bool
	Libraries    *[]uuid.UUID
	AllowTags    *[]string
	BlockTags    *[]string
	Podcasts     *bool
	LiveTV       *bool
	Filtered     *bool
}

// ListUsers returns every account with its library access.
func (s *Service) ListUsers(ctx context.Context) ([]UserInfo, error) {
	users, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	access, err := s.q.ListLibraryAccess(ctx)
	if err != nil {
		return nil, err
	}
	libs := map[uuid.UUID][]uuid.UUID{}
	for _, a := range access {
		libs[a.UserID] = append(libs[a.UserID], a.LibraryID)
	}
	limits, err := s.budgets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UserInfo, len(users))
	for i, u := range users {
		out[i] = info(u, libs[u.ID])
		out[i].Budget = limits[u.ID]
	}
	return out, nil
}

// User returns one account.
func (s *Service) User(ctx context.Context, id uuid.UUID) (UserInfo, error) {
	u, err := s.q.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserInfo{}, ErrUserNotFound
	}
	if err != nil {
		return UserInfo{}, err
	}
	libs, err := s.q.UserLibraries(ctx, id)
	if err != nil {
		return UserInfo{}, err
	}
	out := info(u, libs)
	out.Budget, err = s.userBudget(ctx, id)
	return out, err
}

// CreateUser adds an account.
func (s *Service) CreateUser(ctx context.Context, n NewUser) (UserInfo, error) {
	var out UserInfo
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		u, err := createUser(ctx, q, n.Name, n.Password, n.IsAdmin)
		if err != nil {
			return err
		}
		if !n.AllLibraries {
			if u, err = q.UpdateUser(ctx, dbq.UpdateUserParams{ID: u.ID, Name: u.Name, IsAdmin: u.IsAdmin, AllowTags: []string{}, BlockTags: []string{}}); err != nil {
				return err
			}
		}
		libs, err := setLibraries(ctx, q, u.ID, n.AllLibraries, n.Libraries)
		out = info(u, libs)
		return err
	})
	return out, mapUserErr(err)
}

// UpdateUser applies a patch. It refuses (ErrLastAdmin) to leave no enabled
// admin, and ends the user's sessions when they are disabled.
func (s *Service) UpdateUser(ctx context.Context, id uuid.UUID, p UserPatch) (UserInfo, error) {
	var out UserInfo
	err := s.adminTx(ctx, func(q *dbq.Queries) error {
		u, err := q.GetUser(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		arg := dbq.UpdateUserParams{ID: id, Name: u.Name, IsAdmin: u.IsAdmin, Disabled: u.Disabled, AllLibraries: u.AllLibraries,
			AllowTags: u.AllowTags, BlockTags: u.BlockTags, PodcastsEnabled: u.PodcastsEnabled, LiveTvEnabled: u.LiveTvEnabled, LanguageFilter: u.LanguageFilter}
		if p.Name != nil {
			if arg.Name = strings.TrimSpace(*p.Name); arg.Name == "" {
				return ErrWeakInput
			}
		}
		setIf(&arg.IsAdmin, p.IsAdmin)
		setIf(&arg.Disabled, p.Disabled)
		setIf(&arg.AllLibraries, p.AllLibraries)
		setIf(&arg.PodcastsEnabled, p.Podcasts)
		setIf(&arg.LiveTvEnabled, p.LiveTV)
		setIf(&arg.LanguageFilter, p.Filtered)
		if p.AllowTags != nil {
			arg.AllowTags = NormalizeTags(*p.AllowTags)
		}
		if p.BlockTags != nil {
			arg.BlockTags = NormalizeTags(*p.BlockTags)
		}
		if u, err = q.UpdateUser(ctx, arg); err != nil {
			return err
		}
		libs, err := q.UserLibraries(ctx, id)
		if err != nil {
			return err
		}
		if p.Libraries != nil || p.AllLibraries != nil {
			if p.Libraries != nil {
				libs = *p.Libraries
			}
			if libs, err = setLibraries(ctx, q, id, u.AllLibraries, libs); err != nil {
				return err
			}
		}
		if u.Disabled {
			if err := s.endSessions(ctx, q, id, uuid.Nil); err != nil {
				return err
			}
		}
		out = info(u, libs)
		return nil
	})
	s.forget(id, uuid.Nil) // access or admin rights may have changed
	if err == nil {
		out.Budget, err = s.userBudget(ctx, id)
	}
	return out, mapUserErr(err)
}

// DeleteUser removes an account, its sessions and its per-user data.
func (s *Service) DeleteUser(ctx context.Context, id uuid.UUID) error {
	err := s.adminTx(ctx, func(q *dbq.Queries) error {
		n, err := q.DeleteUser(ctx, id)
		if err == nil && n == 0 {
			return ErrUserNotFound
		}
		return err
	})
	s.forget(id, uuid.Nil)
	return err
}

// ResetPassword sets a user's password (admin action) and ends all their sessions.
func (s *Service) ResetPassword(ctx context.Context, id uuid.UUID, password string) error {
	return s.setPassword(ctx, id, password, uuid.Nil)
}

// ChangePassword lets the caller change their own password after proving
// the current one. Their other sessions end; this one stays.
func (s *Service) ChangePassword(ctx context.Context, p Principal, current, next string) error {
	u, err := s.q.GetUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	if ok, err := VerifyPassword(current, u.PasswordHash); err != nil || !ok {
		return ErrWrongPassword
	}
	return s.setPassword(ctx, p.UserID, next, p.SessionID)
}

func (s *Service) setPassword(ctx context.Context, id uuid.UUID, password string, keep uuid.UUID) error {
	if len(password) < 8 {
		return ErrWeakInput
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		n, err := q.SetPassword(ctx, dbq.SetPasswordParams{ID: id, PasswordHash: hash})
		if err == nil && n == 0 {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		return s.endSessions(ctx, q, id, keep)
	})
}

// adminTx runs fn under the admin lock and rolls back if no enabled admin
// would remain.
func (s *Service) adminTx(ctx context.Context, fn func(q *dbq.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", adminLock); err != nil {
			return err
		}
		q := s.q.WithTx(tx)
		if err := fn(q); err != nil {
			return err
		}
		n, err := q.CountActiveAdmins(ctx)
		if err == nil && n == 0 {
			return ErrLastAdmin
		}
		return err
	})
}

func setLibraries(ctx context.Context, q *dbq.Queries, id uuid.UUID, all bool, libs []uuid.UUID) ([]uuid.UUID, error) {
	if err := q.ClearLibraryAccess(ctx, id); err != nil || all {
		return []uuid.UUID{}, err
	}
	if err := q.AddLibraryAccess(ctx, dbq.AddLibraryAccessParams{UserID: id, LibraryIds: libs}); err != nil {
		return nil, err
	}
	return q.UserLibraries(ctx, id) // only ids that name real libraries
}

func info(u dbq.User, libs []uuid.UUID) UserInfo {
	if libs == nil || u.AllLibraries {
		libs = []uuid.UUID{}
	}
	return UserInfo{ID: u.ID, Name: u.Name, IsAdmin: u.IsAdmin, Disabled: u.Disabled,
		AllLibraries: u.AllLibraries, Libraries: libs, AllowTags: nonNil(u.AllowTags), BlockTags: nonNil(u.BlockTags),
		Podcasts: u.PodcastsEnabled, LiveTV: u.LiveTvEnabled, Filtered: u.LanguageFilter, CreatedAt: u.CreatedAt,
		LastSignInAt: u.LastSignInAt, LastActiveAt: u.LastActiveAt}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func setIf(dst *bool, v *bool) {
	if v != nil {
		*dst = *v
	}
}

func mapUserErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrNameTaken
	}
	return err
}
