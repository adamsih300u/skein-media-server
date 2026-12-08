package livetv

import (
	"bufio"
	"errors"
	"io"
	"regexp"
	"strings"
)

// maxChannels bounds one feed; provider playlists run to tens of thousands.
const maxChannels = 5000

var m3uAttr = regexp.MustCompile(`([A-Za-z0-9_-]+)="([^"]*)"`)

// ParseM3U reads an extended M3U channel list. Entries whose address is not
// a network stream are skipped: a playlist must never name a local file.
func ParseM3U(r io.Reader) ([]Channel, error) {
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, 64<<10), 1<<20)
	var out []Channel
	var next *Channel
	group := ""
	seen := map[string]int{}
	for lines.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(lines.Text(), "\ufeff"))
		switch {
		case strings.HasPrefix(line, "#EXTINF:"):
			next = extinf(line)
		case strings.HasPrefix(line, "#EXTGRP:"):
			group = strings.TrimSpace(line[len("#EXTGRP:"):])
		case line == "" || strings.HasPrefix(line, "#"):
		default:
			c := next
			next = nil
			if c == nil || !streamAllowed(line) {
				continue
			}
			c.URL = line
			if c.Group == "" {
				c.Group = group
			}
			c.Key = uniqueKey(seen, firstOf(c.TvgID, c.Name))
			if out = append(out, *c); len(out) > maxChannels {
				return nil, errors.New("the playlist has more than 5000 channels; trim it first")
			}
		}
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("no channels found: is this an M3U channel list?")
	}
	return out, nil
}

// extinf reads `#EXTINF:-1 tvg-id="x" group-title="y",Name`.
func extinf(line string) *Channel {
	attrs := map[string]string{}
	for _, m := range m3uAttr.FindAllStringSubmatch(line, -1) {
		attrs[strings.ToLower(m[1])] = strings.TrimSpace(m[2])
	}
	// The name follows the first comma outside quotes.
	name := ""
	quoted := false
	for i, r := range line {
		if r == '"' {
			quoted = !quoted
		} else if r == ',' && !quoted {
			name = strings.TrimSpace(line[i+1:])
			break
		}
	}
	return &Channel{
		Name:   firstOf(name, attrs["tvg-name"], attrs["tvg-id"], "Channel"),
		TvgID:  attrs["tvg-id"],
		Logo:   attrs["tvg-logo"],
		Group:  attrs["group-title"],
		Number: firstOf(attrs["tvg-chno"], attrs["channel-number"]),
	}
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
