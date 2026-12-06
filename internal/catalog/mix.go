package catalog

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Smart mixes are built from what the caller plays and likes, and only from
// music they can see. Daily mixes hold still for a day; the rest are redrawn
// on each request.

const (
	mixSize      = 40
	dailyMixes   = 3
	freshGenres  = 6
	mixRediscov  = "rediscover"
	mixFreshName = "fresh"
	mixDailyPre  = "daily-"
)

// MixInfo names one mix.
type MixInfo struct {
	ID, Name, Description string
}

// MixView is a mix with its tracks.
type MixView struct {
	MixInfo
	Tracks   []Item
	UserData map[uuid.UUID]UserData
}

// tasteGenres is the caller's favourite genres, or the library's biggest when
// there is no history yet.
func tasteGenres(ctx context.Context, q *dbq.Queries, n int) ([]string, error) {
	rows, err := q.MixTasteGenres(ctx, int32(n))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rows {
		out = append(out, r.Name)
	}
	if len(out) > 0 {
		return out, nil
	}
	lib, err := q.MixLibraryGenres(ctx, int32(n))
	for _, r := range lib {
		out = append(out, r.Name)
	}
	return out, err
}

// Mixes lists the mixes the caller has today.
func (s *Store) Mixes(ctx context.Context) ([]MixInfo, error) {
	var out []MixInfo
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		genres, err := tasteGenres(ctx, q, dailyMixes)
		if err != nil {
			return err
		}
		for i, g := range genres {
			out = append(out, MixInfo{
				ID: mixDailyPre + strconv.Itoa(i+1), Name: fmt.Sprintf("Daily Mix %d: %s", i+1, g),
				Description: "Music you like in " + g + ", with a few you have not heard yet.",
			})
		}
		out = append(out,
			MixInfo{ID: mixRediscov, Name: "Rediscover", Description: "Favorites and old plays you have not heard for a while."},
			MixInfo{ID: mixFreshName, Name: "Fresh picks", Description: "New to you, in the genres you play."},
		)
		return nil
	})
	return out, err
}

// mixSeed makes the day's draw for one user and mix the same on every call.
func mixSeed(ctx context.Context, id string) float64 {
	user := ""
	if sc, ok := db.ScopeFrom(ctx); ok {
		user = sc.UserID.String()
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(user + "|" + time.Now().UTC().Format("2006-01-02") + "|" + id))
	return float64(h.Sum32())/float64(1<<31) - 1
}

// Mix draws one mix by id. An unknown id is ErrNotFound.
func (s *Store) Mix(ctx context.Context, id string) (MixView, error) {
	var v MixView
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		genres, err := tasteGenres(ctx, q, max(dailyMixes, freshGenres))
		if err != nil {
			return err
		}
		if strings.HasPrefix(id, mixDailyPre) {
			// Daily mixes keep their draw for the day.
			if err := q.SeedMix(ctx, mixSeed(ctx, id)); err != nil {
				return err
			}
		}
		if v.Tracks, v.MixInfo, err = drawMix(ctx, q, id, genres); err != nil {
			return err
		}
		v.UserData, err = userData(ctx, q, v.Tracks)
		return err
	})
	return v, err
}

func drawMix(ctx context.Context, q *dbq.Queries, id string, genres []string) ([]Item, MixInfo, error) {
	switch {
	case id == mixRediscov:
		items, err := q.MixRediscover(ctx, mixSize)
		return items, MixInfo{ID: id, Name: "Rediscover"}, err
	case id == mixFreshName:
		items, err := q.MixFresh(ctx, dbq.MixFreshParams{Genres: genres, MaxRows: mixSize})
		return items, MixInfo{ID: id, Name: "Fresh picks"}, err
	case strings.HasPrefix(id, mixDailyPre):
		n, err := strconv.Atoi(strings.TrimPrefix(id, mixDailyPre))
		if err != nil || n < 1 || n > dailyMixes || n > len(genres) {
			return nil, MixInfo{}, ErrNotFound
		}
		items, err := q.MixByGenre(ctx, dbq.MixByGenreParams{Genre: genres[n-1], MaxRows: mixSize})
		return items, MixInfo{ID: id, Name: fmt.Sprintf("Daily Mix %d: %s", n, genres[n-1])}, err
	}
	return nil, MixInfo{}, ErrNotFound
}

// Radio draws music like a track, album or artist the caller can see.
func (s *Store) Radio(ctx context.Context, seed uuid.UUID) (MixView, error) {
	v := MixView{MixInfo: MixInfo{ID: "radio-" + seed.String()}}
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		it, err := q.GetItem(ctx, seed)
		if err != nil {
			return err
		}
		v.Name = it.Name + " Radio"
		if v.Tracks, err = q.MixRadio(ctx, dbq.MixRadioParams{Seed: seed, MaxRows: mixSize}); err != nil {
			return err
		}
		v.UserData, err = userData(ctx, q, v.Tracks)
		return err
	})
	return v, notFound(err)
}
