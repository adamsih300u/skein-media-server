package langfilter

import (
	"cmp"
	"slices"
	"time"
)

// Heard is one word from the speech engine.
type Heard struct {
	StartMs int64   `json:"s"`
	EndMs   int64   `json:"e"`
	Text    string  `json:"w"`
	Prob    float64 `json:"p"`
}

// Mute is one stretch the filter silences, and why.
type Mute struct {
	StartMs  int64
	EndMs    int64
	Word     string
	Line     string // the subtitle line it was said in, if any
	Category Category
	// WholeLine mutes the subtitle line because the engine was no help.
	WholeLine bool
	Review    bool // a judgement call worth a listen
	Manual    bool // muted by the admin
	Unmuted   bool // undone by the admin
}

const (
	// near is how far from its line a heard word may be and still be that word.
	near = 1500 * time.Millisecond
	// unsure is the probability below which the engine's timing is not trusted,
	// which is common under loud noise. The whole line is muted as well.
	unsure = 0.5
	// repeat is how close two lines with the same word are to be one repeated cry.
	repeat = 4 * time.Second
)

// Review is the admin's changes to one title, by mute start time.
type Review struct {
	Unmuted    []int64
	MutedLines []int64
}

// Mutes works out what to silence from what was heard and what the subtitles
// say. A listed word the engine missed, or heard unsurely, mutes its line.
func Mutes(m *Matcher, heard []Heard, lines []Line, r Review) []Mute {
	var spoken, written []Word
	for _, h := range heard {
		for _, w := range split(h.Text) {
			spoken = append(spoken, Word{Text: w, Start: ms(h.StartMs), End: ms(h.EndMs), Prob: h.Prob})
		}
	}
	for _, l := range lines {
		for _, w := range split(l.Text) {
			written = append(written, Word{Text: w, Start: ms(l.StartMs), End: ms(l.EndMs)})
		}
	}
	got := m.Find(spoken)
	var out []Mute
	for _, h := range got {
		out = append(out, Mute{StartMs: h.Start.Milliseconds(), EndMs: h.End.Milliseconds(),
			Word: normalize(h.Text), Line: lineAt(lines, h.Start), Category: h.Category, Review: h.Review})
	}
	used := make([]bool, len(got))
	whole := map[int64]bool{}
	wholeLine := func(want Hit) {
		if start := want.Start.Milliseconds(); !whole[start] {
			whole[start] = true
			out = append(out, Mute{StartMs: start, EndMs: want.End.Milliseconds(), Word: normalize(want.Text),
				Line: lineAt(lines, want.Start), Category: want.Category, WholeLine: true, Review: true})
		}
	}
	var matched, missed []Hit
	for _, want := range m.Find(written) {
		i := unusedNear(got, used, want)
		if i < 0 || got[i].Prob < unsure {
			missed = append(missed, want)
		} else {
			matched = append(matched, want)
		}
		if i >= 0 {
			used[i] = true
		}
	}
	for _, want := range missed {
		wholeLine(want)
	}
	// The engine heard fewer of a word than the subtitles list, as when a crowd
	// repeats it. It cannot say which line it heard, so every nearby line mutes.
	for _, want := range matched {
		if slices.ContainsFunc(missed, func(x Hit) bool { return sameWordNear(x, want) }) {
			wholeLine(want)
		}
	}
	for _, l := range lines {
		if slices.Contains(r.MutedLines, l.StartMs) && !whole[l.StartMs] {
			out = append(out, Mute{StartMs: l.StartMs, EndMs: l.EndMs, Line: l.Text, Category: Custom, WholeLine: true, Manual: true})
		}
	}
	for i := range out {
		out[i].Unmuted = slices.Contains(r.Unmuted, out[i].StartMs)
	}
	slices.SortStableFunc(out, func(a, b Mute) int { return cmp.Compare(a.StartMs, b.StartMs) })
	return out
}

// unusedNear is the first unclaimed heard word that is want, or -1.
func unusedNear(got []Hit, used []bool, want Hit) int {
	for i, g := range got {
		if !used[i] && normalize(g.Text) == normalize(want.Text) && g.Start >= want.Start-near && g.Start <= want.End+near {
			return i
		}
	}
	return -1
}

// lineAt is the text of the cue on screen at t, or "".
func lineAt(lines []Line, t time.Duration) string {
	for _, l := range lines {
		if t >= ms(l.StartMs) && t <= ms(l.EndMs) {
			return l.Text
		}
	}
	return ""
}

// sameWordNear is whether two written hits are the same word, close together.
func sameWordNear(a, b Hit) bool {
	d := a.Start - b.Start
	return normalize(a.Text) == normalize(b.Text) && d > -repeat && d < repeat
}
