package insights

import (
	"cmp"
	"slices"
)

// strength rates how pronounced a pattern is. value at floor is just worth
// saying (0.4), at ceil it is unmistakable (1). Below floor it is 0. Thin
// evidence (fewer than enough samples) scales the result down.
func strength(value, floor, ceil float64, samples, enough int) float64 {
	if value < floor {
		return 0
	}
	pronounced := min(1, (value-floor)/(ceil-floor))
	confidence := min(1, float64(samples)/float64(enough))
	return (0.4 + 0.6*pronounced) * confidence
}

// ofKind keeps the plays of the named kinds.
func ofKind(plays []Play, kinds ...string) []Play {
	var out []Play
	for _, p := range plays {
		if slices.Contains(kinds, p.Kind) {
			out = append(out, p)
		}
	}
	return out
}

func share(plays []Play, match func(Play) bool) float64 {
	if len(plays) == 0 {
		return 0
	}
	n := 0
	for _, p := range plays {
		if match(p) {
			n++
		}
	}
	return float64(n) / float64(len(plays))
}

// top finds the most common key, ties going to the smallest key so the answer
// does not change between calls. Empty keys are ignored.
func top[K cmp.Ordered](counts map[K]int) (best K, n int) {
	var zero K
	for k, c := range counts {
		if k != zero && (c > n || (c == n && k < best)) {
			best, n = k, c
		}
	}
	return best, n
}

// spaced drops plays within a minute of the one before. Marking a season
// watched logs every episode at once, which says nothing about habits.
func spaced(plays []Play) []Play {
	sorted := slices.Clone(plays)
	slices.SortFunc(sorted, func(a, b Play) int { return a.At.Compare(b.At) })
	var out []Play
	for i, p := range sorted {
		if i == 0 || p.At.Sub(sorted[i-1].At) >= minuteGap {
			out = append(out, p)
		}
	}
	return out
}
