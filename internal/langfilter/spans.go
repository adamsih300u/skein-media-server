package langfilter

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Span is a stretch of audio to silence, on the source file's clock.
type Span struct{ Start, End time.Duration }

const (
	pad = 200 * time.Millisecond // covers a clipped first or last sound
	// A whole line's cue times are loose, and a crowd's last word often runs
	// past the cue, so the tail is wider than the lead.
	linePad     = 500 * time.Millisecond
	lineTailPad = 1000 * time.Millisecond
	gap     = 120 * time.Millisecond // closer spans join, to avoid a blip between them
	// perFilter bounds one ffmpeg expression; long films chain several.
	perFilter = 40
)

// Spans pads and joins the mutes that are not undone.
func Spans(mutes []Mute) []Span {
	sorted := slices.SortedFunc(slices.Values(mutes), func(a, b Mute) int { return cmp.Compare(a.StartMs, b.StartMs) })
	var out []Span
	for _, m := range sorted {
		if m.Unmuted {
			continue
		}
		lead, tail := pad, pad
		if m.WholeLine {
			lead, tail = linePad, lineTailPad
		}
		s := Span{Start: max(0, ms(m.StartMs)-lead), End: ms(m.EndMs) + tail}
		if n := len(out); n > 0 && s.Start-out[n-1].End <= gap {
			out[n-1].End = max(out[n-1].End, s.End)
			continue
		}
		out = append(out, s)
	}
	return out
}

// AudioFilter is the ffmpeg filter that silences the spans, or "" for none.
// Its times are the source's, so run ffmpeg with -copyts.
func AudioFilter(spans []Span) string {
	var filters []string
	for chunk := range slices.Chunk(spans, perFilter) {
		terms := make([]string, len(chunk))
		for i, s := range chunk {
			terms[i] = fmt.Sprintf("between(t,%.3f,%.3f)", s.Start.Seconds(), s.End.Seconds())
		}
		filters = append(filters, "volume=0:enable='"+strings.Join(terms, "+")+"'")
	}
	return strings.Join(filters, ",")
}
