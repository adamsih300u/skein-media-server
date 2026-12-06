package transcode

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// Reading one subtitle track means reading the whole file (the tracks are
// interleaved with the video), so extractions are limited and bounded.
const (
	subtitleSlots   = 2
	subtitleTimeout = 90 * time.Second
)

// SubtitleArgs extracts stream index of input as WebVTT on stdout.
func SubtitleArgs(input string, index int) []string {
	return []string{
		"-nostdin", "-hide_banner", "-loglevel", "error",
		"-i", input, "-map", "0:" + strconv.Itoa(index), "-f", "webvtt", "pipe:1",
	}
}

// SubtitleFileArgs converts a subtitle file to WebVTT on stdout.
func SubtitleFileArgs(input string) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-i", input, "-f", "webvtt", "pipe:1"}
}

// Subtitle returns stream index of input as WebVTT.
func (m *Manager) Subtitle(ctx context.Context, input string, index int) ([]byte, error) {
	return m.extractSubtitle(ctx, SubtitleArgs(input, index), "subtitle "+strconv.Itoa(index))
}

// SubtitleFile returns a subtitle file (SRT, ASS, SSA or VTT) as WebVTT.
func (m *Manager) SubtitleFile(ctx context.Context, input string) ([]byte, error) {
	return m.extractSubtitle(ctx, SubtitleFileArgs(input), "subtitle file")
}

func (m *Manager) extractSubtitle(ctx context.Context, args []string, what string) ([]byte, error) {
	select {
	case m.subSlots <- struct{}{}:
		defer func() { <-m.subSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, subtitleTimeout)
	defer cancel()
	out, err := m.Command(ctx, args).Output()
	if err != nil {
		return nil, fmt.Errorf("transcode: %s: %w", what, err)
	}
	return out, nil
}
