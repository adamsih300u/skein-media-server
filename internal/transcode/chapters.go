package transcode

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Chapter is one mark in a file's chapter list.
type Chapter struct {
	StartMs int64
	Title   string
}

// chaptersTimeout bounds one header read; a hung mount must not hold a request.
const chaptersTimeout = 30 * time.Second

// ChaptersArgs dumps the container metadata, chapters included, as ffmetadata
// on stdout. No stream is decoded, so it only reads the file's header.
func ChaptersArgs(input string) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-i", input, "-f", "ffmetadata", "pipe:1"}
}

// Chapters returns the chapter marks of input, empty when it has none.
func (m *Manager) Chapters(ctx context.Context, input string) ([]Chapter, error) {
	ctx, cancel := context.WithTimeout(ctx, chaptersTimeout)
	defer cancel()
	out, err := m.Command(ctx, ChaptersArgs(input)).Output()
	if err != nil {
		return nil, fmt.Errorf("transcode: chapters: %w", err)
	}
	return ParseChapters(out), nil
}

// ParseChapters reads the [CHAPTER] blocks of ffmetadata text. Each block
// carries its own TIMEBASE (num/den seconds per tick); START is in ticks.
func ParseChapters(meta []byte) []Chapter {
	var out []Chapter
	var cur *Chapter
	var tbN, tbD int64 = 1, 1000
	sc := bufio.NewScanner(bytes.NewReader(meta))
	flush := func() {
		if cur != nil {
			out = append(out, *cur)
			cur = nil
		}
	}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "[CHAPTER]":
			flush()
			cur, tbN, tbD = &Chapter{}, 1, 1000
		case strings.HasPrefix(line, "["):
			flush()
		case cur == nil:
		default:
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			switch strings.ToLower(k) {
			case "timebase":
				n, d, _ := strings.Cut(v, "/")
				if a, b := atoi(n), atoi(d); a > 0 && b > 0 {
					tbN, tbD = a, b
				}
			case "start":
				cur.StartMs = atoi(v) * tbN * 1000 / tbD
			case "title":
				cur.Title = unescape(v)
			}
		}
	}
	flush()
	return out
}

func atoi(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

// unescape undoes ffmetadata's backslash escapes (\= \; \# \\).
func unescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
