package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Limits on recommending. The cap is per sender per rolling day.
const (
	MaxNoteLen          = 280
	DailyRecommendLimit = 20
)

var (
	ErrNoteTooLong = errors.New("note is too long")
	ErrRateLimited = errors.New("too many recommendations today")
)

// pgInsufficientPrivilege is what a failed row-level-security check raises.
const pgInsufficientPrivilege = "42501"

// Recipient is a user as the recommend picker shows them: id and name only.
type Recipient struct {
	ID   uuid.UUID
	Name string
}

// SentRecommendation is one the caller already sent for an item.
type SentRecommendation struct {
	ID        uuid.UUID
	To        Recipient
	Note      string
	CreatedAt time.Time
}

// RecommendTargets is who an item can be sent to, and who already has it.
type RecommendTargets struct {
	Candidates []Recipient
	Sent       []SentRecommendation
}

// Recommendation is an open suggestion to the caller.
type Recommendation struct {
	ID        uuid.UUID
	From      string
	Note      string
	CreatedAt time.Time
	Item      Item
	PartyID   string // set for an invite to a watch-together room
}

// RecommendationPage is the caller's inbox with each item's user data.
type RecommendationPage struct {
	Items    []Recommendation
	UserData map[uuid.UUID]UserData
}

// RecommendTargets lists the users the caller may send item id to (those who
// can see it and accept recommendations) and the caller's earlier sends.
// An item the caller can't see is ErrNotFound.
func (s *Store) RecommendTargets(ctx context.Context, id uuid.UUID) (RecommendTargets, error) {
	var out RecommendTargets
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if _, err := q.GetItem(ctx, id); err != nil {
			return err
		}
		users, err := q.RecommendableUsers(ctx, id)
		if err != nil {
			return err
		}
		sent, err := q.SentRecommendations(ctx, id)
		if err != nil {
			return err
		}
		out.Candidates = make([]Recipient, len(users))
		for i, u := range users {
			out.Candidates[i] = Recipient{ID: u.ID, Name: u.Name}
		}
		out.Sent = make([]SentRecommendation, len(sent))
		for i, r := range sent {
			out.Sent[i] = SentRecommendation{ID: r.ID, To: Recipient{ID: r.ToUser, Name: r.ToName}, Note: r.Note, CreatedAt: r.CreatedAt}
		}
		return nil
	})
	return out, notFound(err)
}

// Recommend sends item id to another user. A recipient who can't see the
// item, doesn't accept recommendations or doesn't exist is ErrNotFound, the
// same answer as for a hidden item, so no one learns who has access to what.
func (s *Store) Recommend(ctx context.Context, id, to uuid.UUID, note string) error {
	return s.send(ctx, id, to, note, nil)
}

// Invite sends item id to another user as an invite to watch-together room
// party (ADR 0065). The rules are those of Recommend.
func (s *Store) Invite(ctx context.Context, id, to uuid.UUID, note, party string) error {
	return s.send(ctx, id, to, note, &party)
}

func (s *Store) send(ctx context.Context, id, to uuid.UUID, note string, party *string) error {
	if len([]rune(note)) > MaxNoteLen {
		return ErrNoteTooLong
	}
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if _, err := q.GetItem(ctx, id); err != nil {
			return err
		}
		n, err := q.CountRecentRecommendations(ctx)
		if err != nil {
			return err
		}
		if n >= DailyRecommendLimit {
			return ErrRateLimited
		}
		// No row back means the recipient dismissed an earlier send: a quiet no-op.
		_, err = q.SendRecommendation(ctx, dbq.SendRecommendationParams{ItemID: id, ToUser: to, Note: note, PartyID: party})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == pgInsufficientPrivilege {
		return ErrNotFound
	}
	return notFound(err)
}

// Recommendations lists the caller's open recommendations, newest first.
func (s *Store) Recommendations(ctx context.Context, limit int) (RecommendationPage, error) {
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLatest
	}
	var page RecommendationPage
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.ReceivedRecommendations(ctx, int32(limit))
		if err != nil {
			return err
		}
		items := make([]Item, len(rows))
		page.Items = make([]Recommendation, len(rows))
		for i, r := range rows {
			items[i] = r.Item
			page.Items[i] = Recommendation{ID: r.RecommendationID, From: r.FromName, Note: r.Note, CreatedAt: r.RecommendedAt, Item: r.Item, PartyID: deref(r.PartyID)}
		}
		page.UserData, err = userData(ctx, q, items)
		return err
	})
	return page, err
}

// Unrecommend ends a recommendation the caller is part of: a recipient
// dismisses it, a sender withdraws it. Anyone else gets ErrNotFound.
func (s *Store) Unrecommend(ctx context.Context, id uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		n, err := q.DismissRecommendation(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			if n, err = q.WithdrawRecommendation(ctx, id); err != nil {
				return err
			}
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// notFound maps a missing row to ErrNotFound and passes other errors on.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
