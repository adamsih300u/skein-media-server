package subtitles

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/adamsih300u/skein/internal/matroska"
)

var (
	// markup is what SubRip files carry that WebVTT has no use for.
	dropped = regexp.MustCompile(`(?i)</?font[^>]*>|\{\\[^}]*\}`)
	// kept are the tags both formats share, as they look after escaping.
	kept = regexp.MustCompile(`(?i)&lt;(/?[ibu])&gt;`)
	// blank lines would end a WebVTT cue early.
	blank  = regexp.MustCompile(`\n{2,}`)
	escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

// webVTT writes SubRip lines as a WebVTT file.
func webVTT(lines []matroska.Line) []byte {
	var out bytes.Buffer
	out.WriteString("WEBVTT\n")
	for _, l := range lines {
		text := strings.ReplaceAll(l.Text, "\r", "")
		text = escape.Replace(dropped.ReplaceAllString(text, ""))
		text = kept.ReplaceAllString(text, "<$1>")
		text = strings.TrimSpace(blank.ReplaceAllString(text, "\n"))
		if text != "" {
			fmt.Fprintf(&out, "\n%s --> %s\n%s\n", stamp(l.Start), stamp(l.End), text)
		}
	}
	return out.Bytes()
}

func stamp(seconds float64) string {
	ms := int64(math.Round(seconds * 1000))
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3_600_000, ms/60_000%60, ms/1000%60, ms%1000)
}
