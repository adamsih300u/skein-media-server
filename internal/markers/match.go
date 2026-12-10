package markers

import (
	"encoding/binary"
	"math/bits"
	"sort"
)

// A Chromaprint item covers 1365 samples at 11025 Hz.
const itemMs = 1365.0 * 1000 / 11025

const (
	maxBitDiff  = 6 // items match when at most this many of 32 bits differ
	maxGap      = 3 // a run survives this many bad items in a row
	minIntroMs  = 15_000
	maxIntroMs  = 180_000
	agreeMs     = 10_000 // runs that start this close together agree
	compareWith = 5      // other episodes to compare one episode with
	minDistinct = 0.5    // a run of mostly one repeated item is silence, not music
	MinEpisodes = 3      // fingerprinted episodes a season needs
)

// Span is a stretch of a file, in milliseconds.
type Span struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
}

// Decode turns the bytes of a fingerprint into items.
func Decode(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(b[i*4:])
	}
	return out
}

// run is a stretch of items in the first fingerprint that matches the second.
type run struct{ start, length int }

// bestRun finds the longest matching run between two fingerprints, at any
// offset between them.
func bestRun(a, b []uint32) run {
	var best run
	for shift := -(len(a) - 1); shift < len(b); shift++ {
		lo, hi := 0, len(a)
		if shift < 0 {
			lo = -shift
		}
		if len(b)-shift < hi {
			hi = len(b) - shift
		}
		if hi-lo <= best.length {
			continue
		}
		if r := scan(a, b, shift, lo, hi); r.length > best.length {
			best = r
		}
	}
	return best
}

func scan(a, b []uint32, shift, lo, hi int) run {
	var best run
	start, last, bad := -1, -1, 0
	flush := func() {
		if start >= 0 && last-start+1 > best.length && distinct(a[start:last+1]) {
			best = run{start, last - start + 1}
		}
		start, bad = -1, 0
	}
	for i := lo; i < hi; i++ {
		if bits.OnesCount32(a[i]^b[i+shift]) <= maxBitDiff {
			if start < 0 {
				start = i
			}
			last, bad = i, 0
			continue
		}
		if start >= 0 {
			if bad++; bad > maxGap {
				flush()
			}
		}
	}
	flush()
	return best
}

// distinct reports whether a run has enough different items to be music or
// speech. Silence repeats one item and matches every episode.
func distinct(items []uint32) bool {
	seen := make(map[uint32]struct{}, len(items))
	for _, v := range items {
		seen[v] = struct{}{}
	}
	return float64(len(seen)) >= minDistinct*float64(len(items))
}

// Intro finds the intro of target by comparing it with other episodes of its
// season. It returns false when too few episodes are known or the comparisons
// disagree. Callers pass the nearest episodes first.
func Intro(target []uint32, others [][]uint32) (Span, bool) {
	if len(others) < MinEpisodes-1 {
		return Span{}, false
	}
	if len(others) > compareWith {
		others = others[:compareWith]
	}
	var spans []Span
	for _, o := range others {
		r := bestRun(target, o)
		s := Span{int64(float64(r.start) * itemMs), int64(float64(r.start+r.length) * itemMs)}
		if d := s.EndMs - s.StartMs; d >= minIntroMs && d <= maxIntroMs {
			spans = append(spans, s)
		}
	}
	return agreed(spans)
}

// agreed takes the spans that start together with the longest one and
// returns their median. At least two must agree.
func agreed(spans []Span) (Span, bool) {
	if len(spans) < 2 {
		return Span{}, false
	}
	sort.Slice(spans, func(i, j int) bool {
		return spans[i].EndMs-spans[i].StartMs > spans[j].EndMs-spans[j].StartMs
	})
	var group []Span
	for _, s := range spans {
		if abs(s.StartMs-spans[0].StartMs) <= agreeMs {
			group = append(group, s)
		}
	}
	if len(group) < 2 {
		return Span{}, false
	}
	return Span{median(group, func(s Span) int64 { return s.StartMs }), median(group, func(s Span) int64 { return s.EndMs })}, true
}

func median(g []Span, f func(Span) int64) int64 {
	v := make([]int64, len(g))
	for i, s := range g {
		v[i] = f(s)
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v[len(v)/2]
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
