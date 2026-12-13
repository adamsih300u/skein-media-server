package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

// chrome is roughly what desktop Chrome reports: no HEVC, no AC-3, 8-bit H.264.
var chrome = Caps{
	Profiles: []Profile{
		{Container: "mp4", Video: []string{"h264", "av1", "vp9"}, Audio: []string{"aac", "mp3", "opus", "flac"}},
		{Container: "webm", Video: []string{"vp9", "vp8", "av1"}, Audio: []string{"opus", "vorbis"}},
		{Container: "matroska", Video: []string{"h264", "vp9"}, Audio: []string{"aac", "opus"}},
	},
	Limits: []Limit{{Codec: "h264", MaxBitDepth: 8}},
}

func vid(codec string) media.Stream {
	return media.Stream{Index: 0, Type: media.Video, Codec: codec, Height: 1080, PixFmt: "yuv420p"}
}

func aud(idx int, codec string, def bool) media.Stream {
	return media.Stream{Index: idx, Type: media.Audio, Codec: codec, Default: def}
}

func TestDecide(t *testing.T) {
	ten := vid("h264")
	ten.PixFmt = "yuv420p10le"
	tests := []struct {
		name    string
		ext     string
		streams media.Streams
		mode    Mode
		reason  Reason
		audio   int
	}{
		{"mp4 h264 aac plays as is", "mp4", media.Streams{vid("h264"), aud(1, "aac", true)}, Direct, Reason{}, 1},
		{"m4v counts as mp4", "m4v", media.Streams{vid("h264"), aud(1, "aac", true)}, Direct, Reason{}, 1},
		{"mkv h264 aac in a supported container", "mkv", media.Streams{vid("h264"), aud(1, "aac", true)}, Direct, Reason{}, 1},
		{"avi is not a browser container", "avi", media.Streams{vid("h264"), aud(1, "aac", true)}, Remux, Reason{"container", "avi"}, 1},
		{"ac3 audio forces a remux", "mp4", media.Streams{vid("h264"), aud(1, "ac3", true)}, Remux, Reason{"audio", "ac3"}, 1},
		{"codec not allowed in this container", "mp4", media.Streams{vid("h264"), aud(1, "vorbis", true)}, Remux, Reason{"container", "vorbis in mp4"}, 1},
		{"hevc can't be decoded", "mkv", media.Streams{vid("hevc"), aud(1, "aac", true)}, Transcode, Reason{"video", "hevc"}, 1},
		{"10-bit h264 exceeds the cap", "mp4", media.Streams{ten, aud(1, "aac", true)}, Transcode, Reason{"video", "h264 10-bit"}, 1},
		{"default audio wins over first", "mp4", media.Streams{vid("h264"), aud(1, "ac3", false), aud(2, "aac", true)}, Direct, Reason{}, 2},
		{"no audio is fine", "mp4", media.Streams{vid("h264")}, Direct, Reason{}, -1},
		{"no video is not playable", "mp4", media.Streams{aud(1, "aac", true)}, Transcode, Reason{"video", "none"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Decide(Source{Container: tc.ext, Streams: tc.streams}, chrome)
			if got.Mode != tc.mode {
				t.Fatalf("mode = %s (%v), want %s", got.Mode, got.Reasons, tc.mode)
			}
			if tc.reason != (Reason{}) && (len(got.Reasons) == 0 || got.Reasons[0] != tc.reason) {
				t.Fatalf("reasons = %v, want first %v", got.Reasons, tc.reason)
			}
			if tc.reason == (Reason{}) && len(got.Reasons) != 0 {
				t.Fatalf("direct play has reasons: %v", got.Reasons)
			}
			if got.AudioIdx != tc.audio {
				t.Fatalf("audio index = %d, want %d", got.AudioIdx, tc.audio)
			}
		})
	}
}

func TestDecideAviAudio(t *testing.T) {
	for _, tc := range []struct {
		ext   string
		video string
		audio Action
	}{
		{"avi", "hevc", Encode},
		{"avi", "h264", Copy},
		{"mkv", "hevc", Copy},
	} {
		got := Decide(Source{Container: tc.ext, Streams: media.Streams{vid(tc.video), aud(1, "mp3", true)}}, chrome)
		if got.Audio != tc.audio {
			t.Errorf("%s %s: audio = %v (%v), want %v", tc.ext, tc.video, got.Audio, got.Reasons, tc.audio)
		}
	}
}

// A client that decodes AC-3 still gets it as AAC when the file is repackaged
// into HLS, because a Roku plays an AC-3 copy in fMP4 HLS without sound.
func TestDecideHLSAudioIsEncodedForAC3(t *testing.T) {
	roku := Caps{Profiles: []Profile{
		{Container: "matroska", Video: []string{"h264"}, Audio: []string{"aac", "ac3"}},
	}}
	src := Source{Container: "mkv", Streams: media.Streams{vid("vc1"), aud(1, "ac3", true)}}
	got := Decide(src, roku)
	if got.Mode != Transcode || got.Audio != Encode {
		t.Fatalf("mode = %s, audio = %v (%v), want transcode with encoded audio", got.Mode, got.Audio, got.Reasons)
	}
	direct := Decide(Source{Container: "mkv", Streams: media.Streams{vid("h264"), aud(1, "ac3", true)}}, roku)
	if direct.Mode != Direct || direct.Audio != Copy {
		t.Fatalf("direct play changed: mode = %s, audio = %v", direct.Mode, direct.Audio)
	}
}

func TestFamily(t *testing.T) {
	for in, want := range map[string]string{"MKV": "matroska", ".mov": "mp4", "m2ts": "mpegts", "webm": "webm"} {
		if got := Family(in); got != want {
			t.Errorf("Family(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecideSegmentsFollowTheClient(t *testing.T) {
	src := Source{Container: "mkv", Streams: media.Streams{vid("h264"), aud(1, "ac3", true)}}
	for _, tc := range []struct{ ask, want Segments }{
		{"", FMP4}, {FMP4, FMP4}, {MPEGTS, MPEGTS}, {"bogus", FMP4},
	} {
		caps := chrome
		caps.Segments = tc.ask
		if got := Decide(src, caps).Segments; got != tc.want {
			t.Errorf("asked %q: segments = %q, want %q", tc.ask, got, tc.want)
		}
	}
}
