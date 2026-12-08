package livetv

import (
	"strings"
	"unicode"
)

// Listing is a guide channel in one feed.
type Listing struct {
	Feed string
	GuideChannel
}

// Matcher finds the listings for a channel: by guide id, then by name, then
// by channel number.
type Matcher struct {
	byID, byName, byNumber map[string]Listing
}

// NewMatcher indexes every guide's channels; the first guide wins a tie.
func NewMatcher(listings []Listing) *Matcher {
	m := &Matcher{map[string]Listing{}, map[string]Listing{}, map[string]Listing{}}
	add := func(into map[string]Listing, key string, l Listing) {
		if _, ok := into[key]; !ok && key != "" {
			into[key] = l
		}
	}
	for _, l := range listings {
		add(m.byID, strings.ToLower(l.Key), l)
		for _, n := range l.Names {
			n = strings.TrimSpace(n)
			add(m.byName, plain(n), l)
			// Guides often name a channel "5.1 WHEC": index both halves.
			if first, rest, ok := strings.Cut(n, " "); ok && isNumber(first) {
				add(m.byNumber, first, l)
				add(m.byName, plain(rest), l)
			}
			if isNumber(n) {
				add(m.byNumber, n, l)
			}
		}
	}
	return m
}

// Match returns the listing for c, or false when none is sure enough.
func (m *Matcher) Match(c Channel) (Listing, bool) {
	if c.TvgID != "" {
		if l, ok := m.byID[strings.ToLower(c.TvgID)]; ok {
			return l, true
		}
	}
	if l, ok := m.byName[plain(c.Name)]; ok {
		return l, true
	}
	l, ok := m.byNumber[c.Number]
	return l, ok
}

// plain compares names without case, spacing, punctuation or an HD suffix.
func plain(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
	if len(s) > 4 {
		for _, suffix := range []string{"fhd", "hd", "dt"} {
			if t, ok := strings.CutSuffix(s, suffix); ok {
				return t
			}
		}
	}
	return s
}

func isNumber(s string) bool {
	if s == "" || s[0] == '.' {
		return false
	}
	return strings.Trim(s, "0123456789.-") == ""
}
