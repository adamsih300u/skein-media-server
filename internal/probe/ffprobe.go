// Package probe reads the streams, duration and tags of a media file with
// ffprobe (ADR 0055). The scanner and the workers share it, so both read a
// file the same way.
package probe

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

// timeout bounds one ffprobe run; a hung network mount must not stall
// the whole scan.
const timeout = 60 * time.Second

// Result is what ffprobe says about one file.
type Result struct {
	DurationMs *int64            `json:"durationMs,omitempty"`
	Width      *int32            `json:"width,omitempty"`
	Height     *int32            `json:"height,omitempty"`
	Streams    media.Streams     `json:"streams"`
	Tags       map[string]string `json:"tags"`                 // container tags, then stream tags where the container has none
	CoverCodec string            `json:"coverCodec,omitempty"` // codec of an attached picture (embedded cover art), or ""
	Chapters   []Chapter         `json:"chapters,omitempty"`   // embedded chapter markers, in file order
}

// Chapter is one embedded chapter; times are milliseconds into the file.
type Chapter struct {
	Title   string `json:"title"`
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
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
	FieldOrder    string            `json:"field_order"`
	SideData      []ffSideData      `json:"side_data_list"`
	Tags          map[string]string `json:"tags"`
	Disposition   map[string]int    `json:"disposition"`
}

type ffSideData struct {
	Type string `json:"side_data_type"`
}

type ffOutput struct {
	Format   ffFormat    `json:"format"`
	Streams  []ffStream  `json:"streams"`
	Chapters []ffChapter `json:"chapters"`
}

// Run runs ffprobe on path and maps its output to domain types.
func Run(ctx context.Context, ffprobe, path string) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-print_format", "json",
		"-show_format", "-show_streams", "-show_chapters", "--", path)
	out, err := cmd.Output()
	if err != nil {
		return Result{}, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	var ff ffOutput
	if err := json.Unmarshal(out, &ff); err != nil {
		return Result{}, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	return mapOutput(ff), nil
}

func mapOutput(ff ffOutput) Result {
	var r Result
	if d, err := strconv.ParseFloat(ff.Format.Duration, 64); err == nil && d > 0 {
		ms := int64(d * 1000)
		r.DurationMs = &ms
	}
	r.Streams = make(media.Streams, 0, len(ff.Streams))
	r.Tags = mergeTags(ff)
	r.Chapters = mapChapters(ff.Chapters)
	for _, s := range ff.Streams {
		t := media.StreamType(s.CodecType)
		if t != media.Video && t != media.Audio && t != media.Subtitle {
			continue
		}
		if t == media.Video && s.Disposition["attached_pic"] == 1 {
			r.CoverCodec = s.CodecName
			continue // cover art, not a video track
		}
		st := media.Stream{
			Index: s.Index, Type: t, Codec: s.CodecName, Profile: s.Profile,
			Language: s.Tags["language"], Title: s.Tags["title"],
			Default: s.Disposition["default"] == 1, Forced: s.Disposition["forced"] == 1,
			Width: s.Width, Height: s.Height, FrameRate: ratio(s.AvgFrameRate),
			BitRate: atoi64(s.BitRate), Channels: s.Channels, SampleRate: int(atoi64(s.SampleRate)),
			PixFmt: s.PixFmt, BitDepth: int(atoi64(s.BitsPerSample)), ColorTrans: s.ColorTransfer,
			FieldOrder: s.FieldOrder, DolbyVision: s.dolbyVision(),
		}
		r.Streams = append(r.Streams, st)
		if t == media.Video && r.Width == nil {
			w, h := int32(s.Width), int32(s.Height)
			r.Width, r.Height = &w, &h
		}
	}
	return r
}

func mapChapters(in []ffChapter) []Chapter {
	out := make([]Chapter, 0, len(in))
	for _, c := range in {
		start, err1 := strconv.ParseFloat(c.StartTime, 64)
		end, err2 := strconv.ParseFloat(c.EndTime, 64)
		if err1 != nil || err2 != nil || end <= start {
			continue
		}
		out = append(out, Chapter{Title: strings.TrimSpace(c.Tags["title"]), StartMs: int64(start * 1000), EndMs: int64(end * 1000)})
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

// dolbyVision is true when the stream carries a Dolby Vision configuration.
func (s ffStream) dolbyVision() bool {
	for _, d := range s.SideData {
		if d.Type == "DOVI configuration record" {
			return true
		}
	}
	return false
}
