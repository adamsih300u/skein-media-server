package langfilter

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Line is one subtitle cue.
type Line struct {
	StartMs int64  `json:"s"`
	EndMs   int64  `json:"e"`
	Text    string `json:"t"`
}

var (
	cueTimes = regexp.MustCompile(`^((?:\d+:)?\d{2}:\d{2}[.,]\d{3}) --> ((?:\d+:)?\d{2}:\d{2}[.,]\d{3})`)
	markup   = regexp.MustCompile(`<[^>]*>|\{\\[^}]*\}`)
	entities = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&", "&nbsp;", " ")
)

// ParseWebVTT reads the cues of a WebVTT or SubRip file.
func ParseWebVTT(b []byte) []Line {
	var out []Line
	open := false
	for _, row := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		if m := cueTimes.FindStringSubmatch(row); m != nil {
			out = append(out, Line{StartMs: stampMs(m[1]), EndMs: stampMs(m[2])})
			open = true
			continue
		}
		text := strings.TrimSpace(entities.Replace(markup.ReplaceAllString(row, "")))
		if row == "" {
			open = false
		} else if open && text != "" {
			l := &out[len(out)-1]
			l.Text = strings.TrimSpace(l.Text + " " + text)
		}
	}
	return out
}

func stampMs(s string) int64 {
	var total float64
	for _, part := range strings.Split(strings.Replace(s, ",", ".", 1), ":") {
		n, _ := strconv.ParseFloat(part, 64) // the pattern allows digits only
		total = total*60 + n
	}
	return int64(total*1000 + 0.5)
}

func ms(n int64) time.Duration { return time.Duration(n) * time.Millisecond }

// split breaks text into the words the matcher knows; "god-damn" is two.
func split(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == '-' || r == '—' || r == '\n' })
}

// Shift returns lines moved later by d, or earlier when d is negative. A line
// never starts before zero.
func Shift(lines []Line, d time.Duration) []Line {
	if d == 0 {
		return lines
	}
	out := make([]Line, len(lines))
	for i, l := range lines {
		l.StartMs, l.EndMs = max(0, l.StartMs+d.Milliseconds()), max(0, l.EndMs+d.Milliseconds())
		out[i] = l
	}
	return out
}
