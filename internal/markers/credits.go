package markers

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const (
	episodeMaxMs  = 75 * 60_000 // a longer file is a film
	episodeTailMs = 5 * 60_000
	filmTailMs    = 12 * 60_000
	minBlackMs    = 500
	minAfterMs    = 20_000 // black this close to the end is the fade out, not the credits
	nearSilenceMs = 2_000
)

var (
	blackRe      = regexp.MustCompile(`black_start:\s*([0-9.]+)\s+black_end:\s*([0-9.]+)`)
	silenceRe    = regexp.MustCompile(`silence_start:\s*(-?[0-9.]+)`)
	silenceEndRe = regexp.MustCompile(`silence_end:\s*([0-9.]+)`)
)

// CreditsWindow returns where to look for the credits: the last minutes of the
// file.
func CreditsWindow(durationMs int64) (fromMs int64) {
	tail := int64(episodeTailMs)
	if durationMs > episodeMaxMs {
		tail = filmTailMs
	}
	if tail > durationMs {
		return 0
	}
	return durationMs - tail
}

// Detected is what the FFmpeg filters reported, in milliseconds from the start
// of the file.
type Detected struct {
	Black   []Span
	Silence []int64 // where each silence starts or ends
}

// ParseDetected reads blackdetect and silencedetect lines from FFmpeg's log.
// offsetMs is where the scan began, since the filters count from there.
func ParseDetected(r io.Reader, offsetMs int64) Detected {
	var d Detected
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.Contains(line, "black_start"):
			if m := blackRe.FindStringSubmatch(line); m != nil {
				d.Black = append(d.Black, Span{offsetMs + secMs(m[1]), offsetMs + secMs(m[2])})
			}
		case strings.Contains(line, "silence_start"):
			if m := silenceRe.FindStringSubmatch(line); m != nil {
				d.Silence = append(d.Silence, offsetMs+secMs(m[1]))
			}
		case strings.Contains(line, "silence_end"):
			if m := silenceEndRe.FindStringSubmatch(line); m != nil {
				d.Silence = append(d.Silence, offsetMs+secMs(m[1]))
			}
		}
	}
	return d
}

func secMs(s string) int64 {
	f, _ := strconv.ParseFloat(s, 64)
	return int64(f * 1000)
}

// CreditsStart picks where the credits begin. A black stretch beside a
// silence is a scene change and counts first. Otherwise the first long black
// stretch counts. It returns false when the window holds neither: the server
// never guesses.
func CreditsStart(d Detected, durationMs int64) (int64, bool) {
	var plain int64 = -1
	for _, b := range d.Black {
		if b.EndMs-b.StartMs < minBlackMs || durationMs-b.StartMs < minAfterMs {
			continue
		}
		if nearAny(d.Silence, b.StartMs) || nearAny(d.Silence, b.EndMs) {
			return b.StartMs, true
		}
		if plain < 0 {
			plain = b.StartMs
		}
	}
	return plain, plain >= 0
}

func nearAny(points []int64, at int64) bool {
	for _, p := range points {
		if abs(p-at) <= nearSilenceMs {
			return true
		}
	}
	return false
}
