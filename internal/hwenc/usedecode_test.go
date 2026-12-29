package hwenc

import (
	"context"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func rockchip() Report {
	var r Report
	for _, c := range DecodeTracked {
		r.Decoders = append(r.Decoders, Decoder{Codec: c, Status: DecodeHardware, Via: "rkmpp"})
	}
	return r
}

func TestRockchipDecodesOnlyWhatMatchesTheCPU(t *testing.T) {
	cases := []struct {
		name string
		v    media.Stream
		want bool
	}{
		{"h264", media.Stream{Codec: "h264", PixFmt: "yuv420p", FieldOrder: "progressive"}, true},
		{"h264 full range", media.Stream{Codec: "h264", PixFmt: "yuvj420p"}, true},
		{"h264 interlaced", media.Stream{Codec: "h264", PixFmt: "yuv420p", FieldOrder: "tt"}, false},
		{"h264 10-bit", media.Stream{Codec: "h264", PixFmt: "yuv420p10le"}, false},
		{"h264 4:4:4", media.Stream{Codec: "h264", PixFmt: "yuv444p"}, false},
		{"hevc", media.Stream{Codec: "hevc", PixFmt: "yuv420p"}, true},
		{"hevc 10-bit", media.Stream{Codec: "hevc", PixFmt: "yuv420p10le"}, true},
		{"hevc 12-bit", media.Stream{Codec: "hevc", PixFmt: "yuv420p12le"}, false},
		{"av1 10-bit", media.Stream{Codec: "av1", PixFmt: "yuv420p10le"}, true},
		{"av1 labelled interlaced", media.Stream{Codec: "av1", PixFmt: "yuv420p10le", FieldOrder: "tb"}, true},
		{"hevc interlaced", media.Stream{Codec: "hevc", PixFmt: "yuv420p", FieldOrder: "tt"}, false},
		{"vp9", media.Stream{Codec: "vp9", PixFmt: "yuv420p"}, true},
		{"mpeg2", media.Stream{Codec: "mpeg2video", PixFmt: "yuv420p"}, false},
		{"mpeg4", media.Stream{Codec: "mpeg4", PixFmt: "yuv420p"}, false},
	}
	for _, c := range cases {
		got := strings.Join(rockchip().DecodeArgs(c.v), " ")
		if want := map[bool]string{true: "-hwaccel rkmpp"}[c.want]; got != want {
			t.Errorf("%s: %q, want %q", c.name, got, want)
		}
	}
}

func TestVAAPIDecodeNamesTheDevice(t *testing.T) {
	rep := Report{Decoders: Decoders(ParseVainfo(gar01Vainfo), ParseDecoders(decodersList))}
	got := strings.Join(rep.DecodeArgs(media.Stream{Codec: "hevc"}), " ")
	if got != "-hwaccel vaapi -hwaccel_device "+VAAPIDevice {
		t.Errorf("got %q", got)
	}
}

func TestNoFlagsWithoutAReportOrAFunc(t *testing.T) {
	v := media.Stream{Codec: "h264"}
	if got := (Report{}).DecodeArgs(v); got != nil {
		t.Errorf("empty report: %v", got)
	}
	if got := (&Reporter{}).DecodeArgs(context.Background(), v); got != nil {
		t.Errorf("before the first report: %v", got)
	}
	if got := DecodeFunc(nil).Args(context.Background(), v); got != nil {
		t.Errorf("nil func: %v", got)
	}
}
