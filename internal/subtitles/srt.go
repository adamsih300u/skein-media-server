package subtitles

import (
	"bytes"
	"fmt"
	"html"
	"strings"
)

// SRT rewrites a WebVTT track as SubRip, for players that load nothing else
// from a separate file (Roku). Cue names, settings and notes are dropped.
func SRT(vtt []byte) []byte {
	var out bytes.Buffer
	n := 0
	text := strings.ReplaceAll(string(vtt), "\r", "")
	for _, block := range strings.Split(text, "\n\n") {
		lines := strings.Split(strings.Trim(block, "\n"), "\n")
		for i, line := range lines {
			start, rest, ok := strings.Cut(line, " --> ")
			if !ok {
				continue
			}
			end, _, _ := strings.Cut(rest, " ")
			if body := lines[i+1:]; len(body) > 0 {
				n++
				fmt.Fprintf(&out, "%d\n%s --> %s\n%s\n\n", n, srtStamp(start), srtStamp(end),
					html.UnescapeString(strings.Join(body, "\n")))
			}
			break
		}
	}
	return out.Bytes()
}

// srtStamp writes a WebVTT time (the hours are optional) as SubRip does.
func srtStamp(t string) string {
	if strings.Count(t, ":") == 1 {
		t = "00:" + t
	}
	return strings.Replace(t, ".", ",", 1)
}
