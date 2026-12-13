package transcode

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

func job(v, a playback.Action, vs, as media.Stream) Job {
	mode := playback.Remux
	if v == playback.Encode {
		mode = playback.Transcode
	}
	return Job{
		Input: "/m/in.mkv", Dir: "/s/x",
		Plan:  playback.Plan{Mode: mode, AudioIdx: 1, Video: v, Audio: a},
		Video: vs, Audio: as,
	}
}

var (
	h264 = media.Stream{Index: 0, Type: media.Video, Codec: "h264", Height: 1080}
	hevc = media.Stream{Index: 0, Type: media.Video, Codec: "hevc", Height: 2160}
	eac3 = media.Stream{Index: 1, Type: media.Audio, Codec: "eac3", Channels: 6}
)

// has reports whether flag is followed by value in args.
func has(args []string, flag, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}

func TestArgsCopyExactlyWhenPlanned(t *testing.T) {
	tests := []struct {
		name         string
		v, a         playback.Action
		vs           media.Stream
		copyV, copyA bool
		encV, encA   bool
	}{
		{"eac3 audio only", playback.Copy, playback.Encode, h264, true, false, false, true},
		{"remux both", playback.Copy, playback.Copy, h264, true, true, false, false},
		{"video only", playback.Encode, playback.Copy, hevc, false, true, true, false},
		{"both encode", playback.Encode, playback.Encode, hevc, false, false, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args, err := Args(job(tc.v, tc.a, tc.vs, eac3))
			if err != nil {
				t.Fatal(err)
			}
			if got := has(args, "-c:v", "copy"); got != tc.copyV {
				t.Errorf("-c:v copy = %v, want %v: %v", got, tc.copyV, args)
			}
			if got := has(args, "-c:a", "copy"); got != tc.copyA {
				t.Errorf("-c:a copy = %v, want %v: %v", got, tc.copyA, args)
			}
			if got := has(args, "-c:v", "libx264"); got != tc.encV {
				t.Errorf("libx264 = %v, want %v", got, tc.encV)
			}
			if got := has(args, "-c:a", "aac"); got != tc.encA {
				t.Errorf("aac = %v, want %v", got, tc.encA)
			}
		})
	}
}

func TestArgsDetails(t *testing.T) {
	args, _ := Args(job(playback.Copy, playback.Encode, hevc, eac3))
	for _, kv := range [][2]string{
		{"-tag:v", "hvc1"}, {"-ac", "2"}, {"-b:a", "192k"}, {"-hls_segment_type", "fmp4"},
	} {
		if !has(args, kv[0], kv[1]) {
			t.Errorf("missing %s %s in %v", kv[0], kv[1], args)
		}
	}
	stereo := media.Stream{Index: 1, Type: media.Audio, Codec: "eac3", Channels: 2}
	args, _ = Args(job(playback.Copy, playback.Encode, h264, stereo))
	if !has(args, "-b:a", "192k") {
		t.Errorf("stereo bitrate: %v", args)
	}
	if slices.Contains(args, "-tag:v") {
		t.Error("h264 copy must not set hvc1 tag")
	}
}

func TestToneMapOnlyForHDR(t *testing.T) {
	sdr := job(playback.Encode, playback.Copy, hevc, eac3)
	hdr := sdr
	hdr.Video.ColorTrans = "smpte2084"
	if videoFilter(sdr) == videoFilter(hdr) {
		t.Error("HDR must add tone-mapping")
	}
	if got := videoFilter(sdr); got != "scale=-2:'min(ih,1080)'" {
		t.Errorf("sdr filter = %q", got)
	}
}

func TestArgsDirectAndStart(t *testing.T) {
	if _, err := Args(Job{Plan: playback.Plan{Mode: playback.Direct}}); !errors.Is(err, ErrDirect) {
		t.Errorf("direct: %v", err)
	}
	j := job(playback.Copy, playback.Copy, h264, eac3)
	j.StartSec = 90.5
	args, _ := Args(j)
	if !has(args, "-ss", "90.700") { // copied video seeks just past the cut
		t.Errorf("start offset missing: %v", args)
	}
	j.Plan.Video = playback.Encode
	if args, _ = Args(j); !has(args, "-ss", "90.500") {
		t.Errorf("start offset missing: %v", args)
	}
}

func TestArgsNoAudio(t *testing.T) {
	j := job(playback.Copy, playback.None, h264, media.Stream{})
	args, _ := Args(j)
	if !slices.Contains(args, "-an") {
		t.Errorf("want -an: %v", args)
	}
}

func TestArgsMPEGTS(t *testing.T) {
	j := job(playback.Copy, playback.Encode, hevc, eac3)
	j.Plan.Segments = playback.MPEGTS
	args, err := Args(j)
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"-hls_segment_type", "mpegts"}, {"-muxdelay", "0.7"}} {
		if !has(args, kv[0], kv[1]) {
			t.Errorf("missing %s %s in %v", kv[0], kv[1], args)
		}
	}
	for _, bad := range []string{"-hls_fmp4_init_filename", "-tag:v", "-hls_segment_options"} {
		if slices.Contains(args, bad) {
			t.Errorf("MPEG-TS must not set %s: %v", bad, args)
		}
	}
	if !slices.Contains(args, filepath.Join(j.Dir, "p%06d.ts")) {
		t.Errorf("pieces are not .ts: %v", args)
	}
}
