// Package insights turns a year of plays into short, fun statements about the
// listener. It is pure logic: each rule looks at the plays, and either says
// nothing or offers one insight with a strength. The strongest are shown.
// See docs/adr/0007.
package insights

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Play is one play with what the rules need to know about the item.
type Play struct {
	Kind          string // track, movie, episode or book
	ItemID        uuid.UUID
	Name          string
	ArtID         uuid.UUID
	RootID        uuid.UUID // artist or series; the item itself otherwise
	RootName      string
	At            time.Time // in the listener's time zone
	Released      int       // release year, 0 when unknown
	Genres        []string
	ContentRating string
	Score         float64 // community score 0-10, 0 when unknown
}

// Star is an actor and how many different watched titles credit them.
type Star struct {
	Name   string
	Titles int
}

// Insight is one card, already worded so every client says the same thing.
type Insight struct {
	ID       string
	Title    string
	Headline string
	Detail   string
	Strength float64 // 0 to 1
	ArtID    uuid.UUID
	group    string
}

// Input is everything the rules read.
type Input struct {
	Year  int
	Plays []Play
	Stars []Star // most titles first
}

const (
	maxShown    = 6
	maxPerGroup = 2
)

type rule func(Input) []Insight

// Build runs every rule and keeps the strongest, with no more than two from
// one group so a story does not say the same thing three ways.
func Build(in Input) []Insight {
	var all []Insight
	for _, r := range []rule{ages, eras, clock, loyalty, taste, stars} {
		all = append(all, r(in)...)
	}
	return pick(all)
}

func pick(all []Insight) []Insight {
	// Stable, so a tie goes to rule order and the ages lead.
	slices.SortStableFunc(all, func(a, b Insight) int { return cmp.Compare(b.Strength, a.Strength) })
	used := map[string]int{}
	out := []Insight{}
	for _, i := range all {
		if len(out) == maxShown {
			break
		}
		if used[i.group] < maxPerGroup {
			used[i.group]++
			out = append(out, i)
		}
	}
	return out
}
