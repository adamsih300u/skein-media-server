package convert

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestSamplesSpreadAcrossAFile(t *testing.T) {
	got := Samples(2 * 3600 * 1000)
	if len(got) != maxSamples {
		t.Fatalf("got %d samples", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i].StartMs < got[i-1].StartMs+got[i-1].LenMs {
			t.Errorf("samples %d and %d overlap", i-1, i)
		}
	}
	if got[0].StartMs <= 0 {
		t.Error("the first sample starts at the opening titles")
	}
}

func TestAShortFileIsScoredWhole(t *testing.T) {
	got := Samples(90_000)
	if len(got) != 1 || got[0].StartMs != 0 || got[0].LenMs != 90_000 {
		t.Fatalf("got %v", got)
	}
}

func TestParseScore(t *testing.T) {
	if s, err := ParseScore("frame=...\n[Parsed_libvmaf_4 @ 0x1] VMAF score: 95.432100\n"); err != nil || s != 95.4321 {
		t.Fatalf("score = %v, err = %v", s, err)
	}
	if _, err := ParseScore("No such filter: 'libvmaf'"); err == nil {
		t.Fatal("want an error when no score is printed")
	}
}

func TestHDRIsRefused(t *testing.T) {
	if err := checkScorable(media.Stream{ColorTrans: "smpte2084"}); err == nil {
		t.Fatal("HDR should be refused")
	}
	if err := checkScorable(media.Stream{ColorTrans: "bt709"}); err != nil {
		t.Fatal(err)
	}
}

func TestScoreArgsUseTenBitFormatForTenBitSources(t *testing.T) {
	if g := strings.Join(ScoreArgs("a", "b", media.Stream{BitDepth: 10}, 4, 0, nil), " "); !strings.Contains(g, "yuv420p10le") || !strings.Contains(g, "n_threads=4") {
		t.Fatal(g)
	}
}

func TestChoosePrefersReadyHardware(t *testing.T) {
	p := Profile{Mode: VMAF, Codec: H265, VMAF: 95}
	eight, ten := media.Stream{PixFmt: "yuv420p"}, media.Stream{PixFmt: "yuv420p10le"}
	ready := []string{"hevc_vaapi"}
	if e, _ := Choose(p, eight, ready); e.Name != "hevc_vaapi" {
		t.Errorf("got %s", e.Name)
	}
	if e, _ := Choose(p, ten, ready); e.Name != "hevc_vaapi" {
		t.Errorf("hevc_vaapi keeps 10-bit, got %s", e.Name)
	}
	if e, why := Choose(Profile{Codec: H264}, ten, []string{"h264_vaapi"}); e.Name != "libx264" || why == "" {
		t.Errorf("a 10-bit source must not go through h264_vaapi: %s %q", e.Name, why)
	}
	p.SoftwareOnly = true
	if e, _ := Choose(p, eight, ready); e.Name != "libx265" {
		t.Errorf("software only gave %s", e.Name)
	}
	if e, _ := Choose(Profile{Codec: AV1}, eight, []string{"av1_vaapi"}); e.Name != "libsvtav1" {
		t.Errorf("AV1 gave %s", e.Name)
	}
}

func TestChooseUsesRockchipWhenVAAPIIsAbsent(t *testing.T) {
	p := Profile{Mode: VMAF, Codec: H265, VMAF: 95}
	eight, ten := media.Stream{PixFmt: "yuv420p"}, media.Stream{PixFmt: "yuv420p10le"}
	ready := []string{"h264_rkmpp", "hevc_rkmpp"}
	if e, _ := Choose(p, eight, ready); e.Name != "hevc_rkmpp" {
		t.Errorf("an 8-bit source gave %s", e.Name)
	}
	if e, why := Choose(p, ten, ready); e.Name != "libx265" || !strings.Contains(why, "hevc_rkmpp cannot keep 10-bit") {
		t.Errorf("a 10-bit source gave %s %q", e.Name, why)
	}
	if e, _ := Choose(p, eight, []string{"hevc_vaapi", "hevc_rkmpp"}); e.Name != "hevc_vaapi" {
		t.Errorf("VAAPI is listed first, got %s", e.Name)
	}
}

func TestRockchipArgsSendSystemFramesAtConstantQP(t *testing.T) {
	p := Profile{Mode: CRF, Codec: H265, CRF: 28, Output: Replace}
	got := Args(p, "in.mkv", "out.mkv", media.Streams{{Index: 0, Type: media.Video, Codec: "h264", PixFmt: "yuv420p"}}, encoders["hevc_rkmpp"], 28)
	for _, want := range [][]string{{"-c:v:0", "hevc_rkmpp"}, {"-pix_fmt:v:0", "nv12"}, {"-qp_init", "28"}, {"-rc_mode", "CQP"}} {
		if !containsRun(got, want) {
			t.Errorf("args lack %v: %v", want, got)
		}
	}
	if slices.Contains(got, "hwupload") || slices.Contains(got, "-vaapi_device") {
		t.Errorf("Rockchip takes system frames: %v", got)
	}
}

func TestHardwareArgsUploadFramesAndSetTheDevice(t *testing.T) {
	enc := encoders["hevc_vaapi"]
	p := Profile{Mode: CRF, Codec: H265, CRF: 26, Output: Replace}
	got := Args(p, "in.mkv", "out.mkv", media.Streams{{Index: 0, Type: media.Video, Codec: "h264", PixFmt: "yuv420p10le"}}, enc, 26)
	for _, want := range [][]string{{"-vaapi_device"}, {"-filter:v:0", "format=p010,hwupload"}, {"-qp", "26"}} {
		if !containsRun(got, want) {
			t.Errorf("args lack %v: %v", want, got)
		}
	}
	if slices.Index(got, "-vaapi_device") > slices.Index(got, "-i") {
		t.Error("the device must come before the input")
	}
}
