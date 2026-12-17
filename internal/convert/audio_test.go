package convert

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

var movie = media.Streams{
	{Index: 0, Type: media.Video, Codec: "hevc", Width: 3840, Height: 2160},
	{Index: 1, Type: media.Audio, Codec: "truehd", Language: "eng", Channels: 8},
	{Index: 2, Type: media.Audio, Codec: "ac3", Language: "eng", Channels: 6, Title: "Director's commentary"},
	{Index: 3, Type: media.Audio, Codec: "aac", Language: "eng", Channels: 2},
}

func encodeAudio(keep bool) Profile {
	return Profile{Mode: CRF, Codec: H265, CRF: 22, Output: Replace, Audio: Audio{
		Mode: AudioEncode, Codec: AC3, Channels: 6, KbpsPerChannel: 64, KeepOriginal: keep, Sources: []string{"truehd", "dts"}}}
}

func TestAudioEncodeReplacesTheTrackAndCapsChannels(t *testing.T) {
	got := strings.Join(Args(encodeAudio(false), "in.mkv", "out.mkv", movie, SoftwareEncoder(H265), 22), " ")
	for _, want := range []string{"-c:a:0 ac3", "-ac:a:0 6", "-b:a:0 384k"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, "-c:a:1") {
		t.Error("an AC-3 track outside the source list was encoded")
	}
}

func TestKeepOriginalMapsTheTrackTwiceAndDemotesTheCopy(t *testing.T) {
	outs := Outputs(encodeAudio(true), movie)
	var audio []Out
	for _, o := range outs {
		if o.Src.Type == media.Audio {
			audio = append(audio, o)
		}
	}
	if len(audio) != 4 || audio[0].Encode || !audio[1].Encode || !audio[1].Twin {
		t.Fatalf("got %+v", audio)
	}
	got := Args(encodeAudio(true), "in.mkv", "out.mkv", movie, SoftwareEncoder(H265), 22)
	if !slices.Contains(got, "-disposition:a:1") {
		t.Errorf("the encoded twin stays the default track: %v", got)
	}
}

func TestAnEncodedTwinIsNotEncodedAgain(t *testing.T) {
	p := encodeAudio(true)
	done := media.Streams{
		{Index: 0, Type: media.Video, Codec: "hevc", Height: 1080},
		{Index: 1, Type: media.Audio, Codec: "truehd", Language: "eng", Channels: 8},
		{Index: 2, Type: media.Audio, Codec: "ac3", Language: "eng", Channels: 6},
	}
	if !Matches(p, "a.mkv", done) {
		t.Error("a file with the twin already present did not match")
	}
	if Matches(p, "a.mkv", movie) {
		t.Error("a file with a TrueHD track and no twin matched")
	}
}

func TestResolutionCapScalesDownOnly(t *testing.T) {
	p := Profile{Mode: CRF, Codec: H265, CRF: 22, Output: Replace, MaxHeight: 1080}
	got := strings.Join(Args(p, "in.mkv", "out.mkv", movie, SoftwareEncoder(H265), 22), " ")
	if !strings.Contains(got, "scale=-2:'min(1080,ih)'") {
		t.Errorf("no scale filter: %s", got)
	}
	small := media.Streams{{Index: 0, Type: media.Video, Codec: "hevc", Height: 720}}
	if !Matches(p, "a.mkv", small) {
		t.Error("a 720p file did not match a 1080p cap")
	}
	if Matches(p, "a.mkv", movie) {
		t.Error("a 2160p file matched a 1080p cap")
	}
	if err := (Profile{Mode: Copy, Output: Replace, MaxHeight: 720}).Validate(); err == nil {
		t.Error("a copy profile accepted a resolution cap")
	}
}

func TestDropExtrasKeepsMainAudioOnly(t *testing.T) {
	p := Profile{Mode: Copy, Output: Replace, Audio: Audio{DropExtras: true}}
	for _, s := range Kept(p, movie) {
		if s.Index == 2 {
			t.Error("the commentary track was kept")
		}
	}
	only := media.Streams{{Index: 0, Type: media.Audio, Codec: "ac3", Title: "Commentary"}}
	if len(Kept(p, only)) != 1 {
		t.Error("the only track was dropped")
	}
}

func TestSampleCountGrowsWithLength(t *testing.T) {
	for mins, want := range map[int64]int{45: 6, 90: 11, 120: 14, 300: 14} {
		if got := len(Samples(mins * 60_000)); got != want {
			t.Errorf("%d minutes: got %d samples, want %d", mins, got, want)
		}
	}
}
