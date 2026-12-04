package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func pickSource(pick int) Source {
	return Source{
		Container: "mp4",
		AudioPick: pick,
		Streams: media.Streams{
			{Index: 0, Type: media.Video, Codec: "h264"},
			{Index: 1, Type: media.Audio, Codec: "aac", Default: true},
			{Index: 2, Type: media.Audio, Codec: "aac", Language: "fra"},
			{Index: 3, Type: media.Audio, Codec: "eac3", Language: "spa"},
		},
	}
}

var mp4Caps = Caps{Profiles: []Profile{{Container: "mp4", Video: []string{"h264"}, Audio: []string{"aac"}}}}

func TestAudioPick(t *testing.T) {
	for _, c := range []struct {
		name      string
		pick      int
		mode      Mode
		audio     Action
		audioIdx  int
		wantAudio bool // a reason about the audio track
	}{
		{"default track plays direct", 0, Direct, Copy, 1, false},
		{"choosing the default is still direct", 1, Direct, Copy, 1, false},
		{"another track is a remux, audio copied", 2, Remux, Copy, 2, true},
		{"another track that fails is encoded", 3, Remux, Encode, 3, true},
		{"unknown index falls back to the default", 9, Direct, Copy, 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := Decide(pickSource(c.pick), mp4Caps)
			if p.Mode != c.mode || p.Audio != c.audio || p.AudioIdx != c.audioIdx || p.Video != Copy {
				t.Fatalf("got mode=%s video=%s audio=%s idx=%d, want %s/copy/%s/%d",
					p.Mode, p.Video, p.Audio, p.AudioIdx, c.mode, c.audio, c.audioIdx)
			}
			hasAudioReason := false
			for _, r := range p.Reasons {
				hasAudioReason = hasAudioReason || r.Part == "audio"
			}
			if hasAudioReason != c.wantAudio {
				t.Fatalf("audio reason = %v, want %v (%v)", hasAudioReason, c.wantAudio, p.Reasons)
			}
		})
	}
}
