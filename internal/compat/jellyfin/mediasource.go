package jellyfin

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// source is the file behind a MediaSourceInfo.
type source struct {
	id         uuid.UUID
	container  string
	streams    media.Streams
	durationMs int64
}

var streamTypes = map[media.StreamType]string{media.Video: "Video", media.Audio: "Audio", media.Subtitle: "Subtitle"}

// textSubtitles are the subtitle codecs that are text, not bitmaps.
var textSubtitles = map[string]bool{"subrip": true, "srt": true, "ass": true, "ssa": true, "webvtt": true, "mov_text": true}

// sourceInfo maps a file to a media source. A nil plan means "no decision
// asked for" (an item listing): the file is offered for direct play. With a
// plan, a non-direct mode points the client at hlsURL instead.
func sourceInfo(s source, plan *playback.Plan, hlsURL string) MediaSourceInfo {
	direct := plan == nil || plan.Mode == playback.Direct
	m := MediaSourceInfo{
		Protocol: "File", ID: formatID(s.id), Type: "Default", Name: "Default",
		Container: s.container, SupportsProbing: true, RequiredHTTPHeaders: map[string]string{},
		SupportsDirectPlay: direct, SupportsDirectStream: direct, SupportsTranscoding: hlsURL != "" || direct,
		MediaStreams: mediaStreams(s.streams, direct), MediaAttachments: []struct{}{}, Formats: []string{},
	}
	if s.durationMs > 0 {
		t := s.durationMs * ticksPerMs
		m.RunTimeTicks = &t
	}
	if br := totalBitrate(s.streams); br > 0 {
		m.Bitrate = &br
	}
	if a, ok := s.streams.PrimaryAudio(); ok {
		i := a.Index
		if plan != nil && plan.AudioIdx >= 0 {
			i = plan.AudioIdx
		}
		m.DefaultAudioStreamIndex = &i
	}
	if hlsURL != "" {
		m.TranscodingURL, m.TranscodingSubProtocol, m.TranscodingContainer = hlsURL, "hls", "mp4"
	}
	return m
}

func totalBitrate(ss media.Streams) int64 {
	var n int64
	for _, s := range ss {
		n += s.BitRate
	}
	return n
}

func mediaStreams(ss media.Streams, direct bool) []MediaStream {
	out := make([]MediaStream, len(ss))
	for i, s := range ss {
		out[i] = MediaStream{
			Index: s.Index, Type: streamTypes[s.Type], Codec: s.Codec, Profile: s.Profile,
			Language: s.Language, Title: s.Title, DisplayTitle: displayTitle(s),
			IsDefault: s.Default, IsForced: s.Forced, PixelFormat: s.PixFmt, ColorTransfer: s.ColorTrans,
			BitRate: nz(s.BitRate), Channels: nz(s.Channels), SampleRate: nz(s.SampleRate),
			Width: nz(s.Width), Height: nz(s.Height), FrameRate: nz(s.FrameRate),
		}
		switch s.Type {
		case media.Video:
			out[i].BitDepth = nz(s.Depth())
		case media.Subtitle:
			out[i].IsTextSubtitleStream = textSubtitles[s.Codec]
			if direct {
				out[i].DeliveryMethod = "Embed"
			}
		}
	}
	return out
}

// nz returns a pointer to v, or nil when v is zero, so unknown values are
// omitted from the JSON.
func nz[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

// displayTitle is the label a client shows for a stream: "1080p H264",
// "ENG - AC3 - 5.1 - Default".
func displayTitle(s media.Stream) string {
	var parts []string
	switch s.Type {
	case media.Video:
		if s.Height > 0 {
			parts = append(parts, fmt.Sprintf("%dp", s.Height))
		}
	default:
		if s.Language != "" {
			parts = append(parts, strings.ToUpper(s.Language))
		}
	}
	parts = append(parts, strings.ToUpper(s.Codec))
	if s.Type == media.Audio {
		parts = append(parts, channelLayout(s.Channels))
	}
	if s.Default && s.Type != media.Video {
		parts = append(parts, "Default")
	}
	return strings.Join(parts, " - ")
}

func channelLayout(n int) string {
	switch n {
	case 1:
		return "Mono"
	case 2:
		return "Stereo"
	case 6:
		return "5.1"
	case 8:
		return "7.1"
	}
	return fmt.Sprintf("%d ch", n)
}
