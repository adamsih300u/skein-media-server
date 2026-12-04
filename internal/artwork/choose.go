// Package artwork is the one place that decides which image an item shows
// and serves it. The scanner records sidecars, the art worker fills gaps
// from providers, and native and Jellyfin endpoints both call Service, so
// every client sees the same image for the same item.
package artwork

import (
	"slices"
	"strings"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

// Rank orders kind's candidates best first: language fit, then the
// library's provider order, then the provider's own score.
func Rank(cands []providers.Candidate, kind media.ImageKind, order []media.ImageSource, lang string) []providers.Candidate {
	var out []providers.Candidate
	for _, c := range cands {
		if c.Kind == kind && slices.Contains(order, c.Source) {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b providers.Candidate) int {
		if d := langRank(kind, a.Lang, lang) - langRank(kind, b.Lang, lang); d != 0 {
			return d
		}
		if d := slices.Index(order, a.Source) - slices.Index(order, b.Source); d != 0 {
			return d
		}
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return 0
	})
	return out
}

// langRank: backdrops look best without text; everything else wants the
// library's language, then no text, then anything.
func langRank(kind media.ImageKind, have, want string) int {
	short, _, _ := strings.Cut(strings.ToLower(want), "-")
	have = strings.ToLower(have)
	match, none := have == short, have == ""
	if kind == media.ImageBackdrop {
		match, none = none, match
	}
	switch {
	case match:
		return 0
	case none:
		return 1
	}
	return 2
}

// needsFetch decides whether a slot should be filled from a provider.
// Locked images are never touched. Local sidecars are kept while the
// library prefers local art; a forced refresh replaces provider art.
func needsFetch(opts media.LibraryOptions, cur *dbq.ItemImage, force bool) bool {
	switch {
	case cur == nil:
		return true
	case cur.Locked:
		return false
	case cur.Source == media.SourceLocal:
		return force && !opts.PreferLocalArt
	}
	return force
}
