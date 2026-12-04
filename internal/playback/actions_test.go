package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

// noMkv is chrome without Matroska, so an MKV needs repackaging.
var noMkv = Caps{Profiles: chrome.Profiles[:2], Limits: chrome.Limits}

func TestDecideActions(t *testing.T) {
	hevc10 := vid("hevc")
	hevc10.PixFmt = "yuv420p10le"
	tests := []struct {
		name         string
		caps         Caps
		ext          string
		streams      media.Streams
		mode         Mode
		video, audio Action
	}{
		{"eac3 + h264: copy video, encode audio", chrome, "mkv", media.Streams{vid("h264"), aud(1, "eac3", true)}, Remux, Copy, Encode},
		{"mkv h264/aac remuxes, copies both", noMkv, "mkv", media.Streams{vid("h264"), aud(1, "aac", true)}, Remux, Copy, Copy},
		{"hevc 10-bit + aac: encode video only", chrome, "mkv", media.Streams{hevc10, aud(1, "aac", true)}, Transcode, Encode, Copy},
		{"hevc 10-bit + eac3: encode both", chrome, "mkv", media.Streams{hevc10, aud(1, "eac3", true)}, Transcode, Encode, Encode},
		{"direct play copies both", chrome, "mp4", media.Streams{vid("h264"), aud(1, "aac", true)}, Direct, Copy, Copy},
		{"no audio stays none", noMkv, "mkv", media.Streams{vid("h264")}, Remux, Copy, None},
		{"opus is fine for the client but not HLS", noMkv, "mkv", media.Streams{vid("h264"), aud(1, "opus", true)}, Remux, Copy, Encode},
		{"vp9 is fine for the client but not HLS", noMkv, "mkv", media.Streams{vid("vp9"), aud(1, "aac", true)}, Transcode, Encode, Copy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Decide(Source{Container: tc.ext, Streams: tc.streams}, tc.caps)
			if got.Mode != tc.mode || got.Video != tc.video || got.Audio != tc.audio {
				t.Fatalf("got %s video=%s audio=%s (%v), want %s video=%s audio=%s",
					got.Mode, got.Video, got.Audio, got.Reasons, tc.mode, tc.video, tc.audio)
			}
		})
	}
}
