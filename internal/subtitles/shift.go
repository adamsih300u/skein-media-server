package subtitles

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var stamps = regexp.MustCompile(`(?m)^((?:\d+:)?\d{2}:\d{2}[.,]\d{3}) --> ((?:\d+:)?\d{2}:\d{2}[.,]\d{3})`)

// Shift moves every cue of a WebVTT track by d. A positive d shows the cues
// later. A cue is never moved before the start of the file.
func Shift(vtt []byte, d time.Duration) []byte {
	if d == 0 {
		return vtt
	}
	out := stamps.ReplaceAllStringFunc(string(vtt), func(row string) string {
		m := stamps.FindStringSubmatch(row)
		return moved(m[1], d) + " --> " + moved(m[2], d)
	})
	return []byte(out)
}

func moved(stampText string, d time.Duration) string {
	total := 0.0
	for _, part := range strings.Split(strings.Replace(stampText, ",", ".", 1), ":") {
		n, _ := strconv.ParseFloat(part, 64) // the pattern allows digits only
		total = total*60 + n
	}
	return stamp(math.Max(0, total+d.Seconds()))
}
