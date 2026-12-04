package jellyfin

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

func streams(video, audio string, bits int) media.Streams {
	pix := "yuv420p"
	if bits == 10 {
		pix = "yuv420p10le"
	}
	return media.Streams{
		{Index: 0, Type: media.Video, Codec: video, Height: 1080, PixFmt: pix},
		{Index: 1, Type: media.Audio, Codec: audio, Default: true, Channels: 6},
	}
}

func TestDeviceProfileDecisions(t *testing.T) {
	broad := &DeviceProfile{DirectPlayProfiles: []DirectPlayProfile{
		{Type: "Video", Container: "mkv,mp4,m4v", VideoCodec: "h264,h265", AudioCodec: "aac,ac3"},
	}}
	eightBit := &DeviceProfile{
		DirectPlayProfiles: broad.DirectPlayProfiles,
		CodecProfiles: []CodecProfile{{Type: "Video", Codec: "hevc", Conditions: []ProfileCondition{
			{Condition: "LessThanEqual", Property: "VideoBitDepth", Value: "8"}}}},
	}
	tests := []struct {
		name      string
		profile   *DeviceProfile
		streams   media.Streams
		container string
		mode      playback.Mode
		video     playback.Action
		audio     playback.Action
	}{
		{"mkv h264 aac plays as is", broad, streams("h264", "aac", 8), "mkv", playback.Direct, playback.Copy, playback.Copy},
		{"h265 alias matches hevc", broad, streams("hevc", "ac3", 8), "mkv", playback.Direct, playback.Copy, playback.Copy},
		{"eac3 converts audio only", broad, streams("h264", "eac3", 8), "mkv", playback.Remux, playback.Copy, playback.Encode},
		{"10-bit hevc over the cap converts video only", eightBit, streams("hevc", "aac", 10), "mkv", playback.Transcode, playback.Encode, playback.Copy},
		{"no profile means the client takes the file", nil, streams("av1", "dts", 10), "mkv", playback.Direct, playback.Copy, playback.Copy},
		{"empty codec lists mean anything", &DeviceProfile{DirectPlayProfiles: []DirectPlayProfile{{Type: "Video", Container: "mkv"}}},
			streams("av1", "dts", 10), "mkv", playback.Direct, playback.Copy, playback.Copy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := playback.Decide(playback.Source{Container: tc.container, Streams: tc.streams}, tc.profile.capsFor(tc.streams, tc.container))
			if plan.Mode != tc.mode || plan.Video != tc.video || plan.Audio != tc.audio {
				t.Fatalf("got %s video=%s audio=%s (%v), want %s video=%s audio=%s",
					plan.Mode, plan.Video, plan.Audio, plan.Reasons, tc.mode, tc.video, tc.audio)
			}
		})
	}
}

func TestSourceInfoRoutes(t *testing.T) {
	s := source{container: "mkv", streams: streams("h264", "eac3", 8), durationMs: 1000}
	direct := sourceInfo(s, nil, "")
	if !direct.SupportsDirectPlay || direct.TranscodingURL != "" {
		t.Fatalf("listing source should be direct: %+v", direct)
	}
	plan := playback.Plan{Mode: playback.Remux, Video: playback.Copy, Audio: playback.Encode, AudioIdx: 1}
	hls := sourceInfo(s, &plan, "/videos/x/hls/s/index.m3u8")
	if hls.SupportsDirectPlay || hls.TranscodingURL == "" || hls.TranscodingSubProtocol != "hls" {
		t.Fatalf("remux source should point at HLS: %+v", hls)
	}
}
