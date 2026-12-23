package transcode

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Reading embedded subtitles means reading the whole file (the tracks are
// interleaved with the video), so reads are limited in number and in time.
const (
	subtitleSlots = 2
	// subtitleBase is the time any read gets, whatever its size.
	subtitleBase = 90 * time.Second
	// subtitleRate is the slowest read that may still finish, in bytes per
	// second. A busy server reads network storage at about 5 MB/s, so only a
	// stuck read falls below this.
	subtitleRate = 2 << 20
)

// SubtitleOut is one embedded track and the WebVTT file it goes to.
type SubtitleOut struct {
	Index int
	Path  string
}

// SubtitleArgs extracts every track in outs as WebVTT in one read of input.
func SubtitleArgs(input string, outs []SubtitleOut) []string {
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", input}
	for _, o := range outs {
		args = append(args, "-map", "0:"+strconv.Itoa(o.Index), "-f", "webvtt", o.Path)
	}
	return args
}

// SubtitleFileArgs converts a subtitle file to WebVTT on stdout.
func SubtitleFileArgs(input string) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-i", input, "-f", "webvtt", "pipe:1"}
}

// Subtitles writes embedded tracks of input as WebVTT files. The work belongs
// to the server, not to a request: it ends early only when the server stops.
func (m *Manager) Subtitles(input string, outs []SubtitleOut) error {
	_, err := m.extractSubtitle(m.ctx, input, SubtitleArgs(input, outs), "embedded subtitles")
	return err
}

// SubtitleFile returns a subtitle file (SRT, ASS, SSA or VTT) as WebVTT.
func (m *Manager) SubtitleFile(ctx context.Context, input string) ([]byte, error) {
	return m.extractSubtitle(ctx, input, SubtitleFileArgs(input), "subtitle file")
}

// subtitleLimit is how long reading size bytes may take.
func subtitleLimit(size int64) time.Duration {
	return subtitleBase + time.Duration(size/subtitleRate)*time.Second
}

func (m *Manager) extractSubtitle(ctx context.Context, input string, args []string, what string) ([]byte, error) {
	st, err := os.Stat(input)
	if err != nil {
		return nil, fmt.Errorf("transcode: %s: %w", what, err)
	}
	select {
	case m.subSlots <- struct{}{}:
		defer func() { <-m.subSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	limit := subtitleLimit(st.Size())
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	out, err := m.Command(ctx, args).Output()
	if ctx.Err() != nil { // say why ffmpeg was stopped, not that it was killed
		return nil, fmt.Errorf("transcode: %s: stopped (limit %s): %w", what, limit, ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("transcode: %s: %w", what, err)
	}
	return out, nil
}
