package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/media"
)

// probeTimeout bounds one ffprobe run; a hung network mount must not stall
// the whole scan.
const probeTimeout = 60 * time.Second

// probeResult is what the scanner keeps from ffprobe.
type probeResult struct {
	durationMs *int64
	width      *int32
	height     *int32
	streams    media.Streams
	tags       map[string]string // container tags, then stream tags where the container has none
	coverCodec string            // codec of an attached picture (embedded cover art), or ""
	chapters   []probeChapter    // embedded chapter markers, in file order
}

// probeChapter is one embedded chapter; times are milliseconds into the file.
type probeChapter struct {
	title        string
	startMs, end int64
}

type ffChapter struct {
	StartTime string            `json:"start_time"`
	EndTime   string            `json:"end_time"`
	Tags      map[string]string `json:"tags"`
}

type ffFormat struct {
	Duration string            `json:"duration"`
	Tags     map[string]string `json:"tags"`
}

type ffStream struct {
	Index         int               `json:"index"`
	CodecType     string            `json:"codec_type"`
	CodecName     string            `json:"codec_name"`
	Profile       string            `json:"profile"`
	Width         int               `json:"width"`
	Height        int               `json:"height"`
	AvgFrameRate  string            `json:"avg_frame_rate"`
	BitRate       string            `json:"bit_rate"`
	Channels      int               `json:"channels"`
	SampleRate    string            `json:"sample_rate"`
	PixFmt        string            `json:"pix_fmt"`
	BitsPerSample string            `json:"bits_per_raw_sample"`
	ColorTransfer string            `json:"color_transfer"`
	Tags          map[string]string `json:"tags"`
	Disposition   map[string]int    `json:"disposition"`
}

type ffOutput struct {
	Format   ffFormat    `json:"format"`
	Streams  []ffStream  `json:"streams"`
	Chapters []ffChapter `json:"chapters"`
}

// probe runs ffprobe on path and maps its output to domain types.
func probe(ctx context.Context, ffprobe, path string) (probeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-print_format", "json",
		"-show_format", "-show_streams", "-show_chapters", "--", path)
	out, err := cmd.Output()
	if err != nil {
		return probeResult{}, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	var ff ffOutput
	if err := json.Unmarshal(out, &ff); err != nil {
		return probeResult{}, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	return mapProbe(ff), nil
}

func mapProbe(ff ffOutput) probeResult {
	var r probeResult
	if d, err := strconv.ParseFloat(ff.Format.Duration, 64); err == nil && d > 0 {
		ms := int64(d * 1000)
		r.durationMs = &ms
	}
	r.streams = make(media.Streams, 0, len(ff.Streams))
	r.tags = mergeTags(ff)
	r.chapters = mapChapters(ff.Chapters)
	for _, s := range ff.Streams {
		t := media.StreamType(s.CodecType)
		if t != media.Video && t != media.Audio && t != media.Subtitle {
			continue
		}
		if t == media.Video && s.Disposition["attached_pic"] == 1 {
			r.coverCodec = s.CodecName
			continue // cover art, not a video track
		}
		st := media.Stream{
			Index: s.Index, Type: t, Codec: s.CodecName, Profile: s.Profile,
			Language: s.Tags["language"], Title: s.Tags["title"],
			Default: s.Disposition["default"] == 1, Forced: s.Disposition["forced"] == 1,
			Width: s.Width, Height: s.Height, FrameRate: ratio(s.AvgFrameRate),
			BitRate: atoi64(s.BitRate), Channels: s.Channels, SampleRate: int(atoi64(s.SampleRate)),
			PixFmt: s.PixFmt, BitDepth: int(atoi64(s.BitsPerSample)), ColorTrans: s.ColorTransfer,
		}
		r.streams = append(r.streams, st)
		if t == media.Video && r.width == nil {
			w, h := int32(s.Width), int32(s.Height)
			r.width, r.height = &w, &h
		}
	}
	return r
}

func mapChapters(in []ffChapter) []probeChapter {
	out := make([]probeChapter, 0, len(in))
	for _, c := range in {
		start, err1 := strconv.ParseFloat(c.StartTime, 64)
		end, err2 := strconv.ParseFloat(c.EndTime, 64)
		if err1 != nil || err2 != nil || end <= start {
			continue
		}
		out = append(out, probeChapter{title: strings.TrimSpace(c.Tags["title"]), startMs: int64(start * 1000), end: int64(end * 1000)})
	}
	return out
}

func ratio(s string) float64 {
	num, den, ok := strings.Cut(s, "/")
	if !ok {
		return 0
	}
	n, err1 := strconv.ParseFloat(num, 64)
	d, err2 := strconv.ParseFloat(den, 64)
	if err1 != nil || err2 != nil || d == 0 {
		return 0
	}
	return n / d
}

func atoi64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
