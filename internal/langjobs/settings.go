// Package langjobs runs the language filter (ADR 0026): the queue of titles to
// analyse, the admin's word list, and the mutes playback applies.
package langjobs

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/langfilter"
)

const settingsName = "language_filter"

// maxWords bounds each of the admin's own word lists.
const maxWords = 500

// Settings is the server-wide word list and whether the queue is paused.
type Settings struct {
	Categories []langfilter.Category `json:"categories"`
	Always     []string              `json:"always"`
	Never      []string              `json:"never"`
	Paused     bool                  `json:"paused"`
}

// ErrBadSettings means a category is unknown or a word list is too long.
var ErrBadSettings = errors.New("unknown category, or more than 500 words in a list")

// Settings returns the saved settings, or every category on.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	out := Settings{Categories: slices.Clone(langfilter.Categories), Always: []string{}, Never: []string{}}
	raw, err := s.q.GetServerValue(ctx, settingsName)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return Settings{}, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

// SaveSettings stores v. It applies to the next playback.
func (s *Service) SaveSettings(ctx context.Context, v Settings) (Settings, error) {
	for _, c := range v.Categories {
		if !slices.Contains(langfilter.Categories, c) {
			return Settings{}, ErrBadSettings
		}
	}
	v.Always, v.Never = clean(v.Always), clean(v.Never)
	if len(v.Always) > maxWords || len(v.Never) > maxWords {
		return Settings{}, ErrBadSettings
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return Settings{}, err
	}
	return v, s.q.SetServerValue(ctx, dbq.SetServerValueParams{Name: settingsName, Value: string(raw)})
}

func (s Settings) matcher() *langfilter.Matcher {
	return langfilter.New(langfilter.Options{Categories: s.Categories, Always: s.Always, Never: s.Never})
}

// clean lower-cases, trims and de-duplicates words.
func clean(words []string) []string {
	out := []string{}
	for _, w := range words {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}
