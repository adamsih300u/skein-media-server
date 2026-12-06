package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

// player is a browser-like music client: FLAC, MP3 and AAC, no ALAC, no APE.
var player = Caps{Profiles: []Profile{
	{Container: "flac", Audio: []string{"flac"}},
	{Container: "mp3", Audio: []string{"mp3"}},
	{Container: "m4a", Audio: []string{"aac"}},
	{Container: "ogg", Audio: []string{"vorbis", "opus"}},
}}

// lossyOnly is a client that plays no FLAC.
var lossyOnly = Caps{Profiles: []Profile{
	{Container: "mp3", Audio: []string{"mp3"}},
	{Container: "m4a", Audio: []string{"aac"}},
}}

func TestDecideAudio(t *testing.T) {
	tests := []struct {
		name   string
		caps   Caps
		ext    string
		codec  string
		mode   Mode
		target string
	}{
		{"flac plays as is", player, "flac", "flac", Direct, ""},
		{"mp3 plays as is", player, "mp3", "mp3", Direct, ""},
		{"m4a aac plays as is", player, "m4a", "aac", Direct, ""},
		{"alac in m4a goes to flac", player, "m4a", "alac", Transcode, TargetFLAC},
		{"ape goes to flac", player, "ape", "ape", Transcode, TargetFLAC},
		{"wavpack goes to flac", player, "wv", "wavpack", Transcode, TargetFLAC},
		{"dsd goes to flac", player, "dsf", "dsd_lsbf_planar", Transcode, TargetFLAC},
		{"ape for a lossy-only client goes to aac", lossyOnly, "ape", "ape", Transcode, TargetAAC},
		{"flac for a lossy-only client goes to aac", lossyOnly, "flac", "flac", Transcode, TargetAAC},
		{"lossy wma is never made lossless", player, "wma", "wmav2", Transcode, TargetAAC},
		{"known codec in a wrong container converts", player, "mka", "aac", Transcode, TargetAAC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			streams := media.Streams{{Index: 0, Type: media.Audio, Codec: tt.codec}}
			p := DecideAudio(Source{Container: tt.ext, Streams: streams}, tt.caps)
			if p.Mode != tt.mode || p.Target != tt.target {
				t.Errorf("mode %q target %q, want %q %q (reasons %v)", p.Mode, p.Target, tt.mode, tt.target, p.Reasons)
			}
			if p.Video != None || p.AudioIdx != 0 {
				t.Errorf("video %q, audio index %d: want none and 0", p.Video, p.AudioIdx)
			}
			if (tt.mode == Direct) != (len(p.Reasons) == 0) {
				t.Errorf("reasons %v do not match mode %q", p.Reasons, p.Mode)
			}
		})
	}
}

func TestDecideAudioWithoutAudio(t *testing.T) {
	p := DecideAudio(Source{Container: "flac"}, player)
	if p.Mode != Transcode || len(p.Reasons) != 1 {
		t.Errorf("a file with no audio: %+v", p)
	}
}

func TestForRequestMP3(t *testing.T) {
	flac := Source{Container: "flac", Streams: media.Streams{{Index: 0, Type: media.Audio, Codec: "flac", BitRate: 900_000}}}
	mp3 := Source{Container: "mp3", Streams: media.Streams{{Index: 0, Type: media.Audio, Codec: "mp3", BitRate: 320_000}}}
	tests := []struct {
		name   string
		src    Source
		want   string
		maxBps int64
		mode   Mode
		target string
	}{
		{"flac asked as mp3 converts to mp3", flac, "mp3", 0, Transcode, TargetMP3},
		{"mp3 asked as mp3 plays as is", mp3, "mp3", 0, Direct, ""},
		{"mp3 over the cap stays mp3", mp3, "mp3", 128_000, Transcode, TargetMP3},
		{"flac over the cap without a format is aac", flac, "", 128_000, Transcode, TargetAAC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := ForRequest(tt.src, tt.want, tt.maxBps)
			if p.Mode != tt.mode || p.Target != tt.target {
				t.Errorf("mode %q target %q, want %q %q", p.Mode, p.Target, tt.mode, tt.target)
			}
		})
	}
	if AudioMIME(TargetMP3) != "audio/mpeg" {
		t.Error("mp3 mime")
	}
}
