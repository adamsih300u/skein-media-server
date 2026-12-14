package playback

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

type ver struct {
	codec string
	size  int64
}

func TestBest(t *testing.T) {
	caps := Caps{Profiles: []Profile{{Container: "mp4", Video: []string{"h264"}, Audio: []string{"aac"}}}}
	plan := func(v ver) Plan {
		return Decide(Source{Container: "mp4", Streams: media.Streams{
			{Index: 0, Type: media.Video, Codec: v.codec},
			{Index: 1, Type: media.Audio, Codec: "aac", Default: true},
		}}, caps)
	}
	size := func(v ver) int64 { return v.size }
	for _, c := range []struct {
		name string
		in   []ver
		want int
	}{
		{"direct beats a smaller transcode", []ver{{"h264", 900}, {"hevc", 300}}, 0},
		{"a device that can't decode the lead gets the other", []ver{{"hevc", 300}, {"h264", 900}}, 1},
		{"equal plans pick the smaller file", []ver{{"h264", 900}, {"h264", 400}}, 1},
		{"a tie keeps the lead", []ver{{"h264", 500}, {"h264", 500}}, 0},
		{"unknown size loses to a known size", []ver{{"h264", 0}, {"h264", 400}}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := Best(c.in, plan, size); got != c.want {
				t.Fatalf("got %d, want %d", got, c.want)
			}
		})
	}
}
