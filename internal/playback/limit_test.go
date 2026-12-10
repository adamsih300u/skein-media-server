package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func movie(rate, max int64) Source {
	return Source{Container: "mp4", BitRate: rate, MaxBitRate: max, Streams: media.Streams{
		{Index: 0, Type: media.Video, Codec: "h264"}, {Index: 1, Type: media.Audio, Codec: "aac"},
	}}
}

var mp4 = Caps{Profiles: []Profile{{Container: "mp4", Video: []string{"h264"}, Audio: []string{"aac", "flac"}}}}

func TestDecideUnderLimit(t *testing.T) {
	for _, src := range []Source{movie(20e6, 0), movie(5e6, 8e6), movie(0, 8e6)} {
		if p := Decide(src, mp4); p.Mode != Direct {
			t.Errorf("rate %d limit %d: %s", src.BitRate, src.MaxBitRate, p.Mode)
		}
	}
	p := Decide(movie(20e6, 8e6), mp4)
	if p.Mode != Transcode || p.Video != Encode || p.Audio != Encode || p.MaxBitRate != 8e6 {
		t.Fatalf("over the limit: %+v", p)
	}
	if got := p.Reasons[0].Text(); got != "away-from-home streams are limited to 8 Mbps" {
		t.Errorf("text = %q", got)
	}
}

func TestCapAudio(t *testing.T) {
	src := Source{Container: "flac", MaxBitRate: 700_000, Streams: media.Streams{{Type: media.Audio, Codec: "flac", BitRate: 1_000_000}}}
	flac := Caps{Profiles: []Profile{{Container: Family("flac"), Audio: []string{"flac"}}}}
	if p := DecideAudio(src, flac); p.Mode != Transcode || p.Target != TargetAAC {
		t.Errorf("over: %+v", p)
	}
	src.MaxBitRate = 0
	if p := DecideAudio(src, flac); p.Mode != Direct {
		t.Errorf("no limit: %+v", p)
	}
}
