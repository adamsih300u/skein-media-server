package hwenc

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const sample = `Encoders:
 V..... = Video
 ------
 V....D libx264              libx264 H.264 (codec h264)
 V....D libx265              libx265 H.265 (codec hevc)
 V....D h264_rkmpp           Rockchip MPP H264 encoder (codec h264)
 V....D hevc_rkmpp           Rockchip MPP HEVC encoder (codec hevc)
 V....D mjpeg_rkmpp          Rockchip MPP MJPEG encoder (codec mjpeg)
 V....D h264_vaapi           H.264/AVC (VAAPI) (codec h264)
 V....D libsvtav1            SVT-AV1 (codec av1)
 V....D mpeg4                MPEG-4 part 2
 A....D aac                  AAC (Advanced Audio Coding)
`

func TestParse(t *testing.T) {
	got := Parse(sample)
	want := []struct {
		name, codec string
		fam         Family
	}{
		{"libsvtav1", "av1", Software}, {"libx264", "h264", Software}, {"libx265", "hevc", Software},
		{"h264_rkmpp", "h264", Rockchip}, {"h264_vaapi", "h264", VAAPI}, {"hevc_rkmpp", "hevc", Rockchip},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d encoders %v, want %d", len(got), got, len(want))
	}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Codec != w.codec || got[i].Family != w.fam {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], w)
		}
	}
}

func fakeRun(fail map[string]bool) Runner {
	return func(_ context.Context, args ...string) (string, error) {
		switch args[len(args)-1] {
		case "-encoders":
			return sample, nil
		case "-version":
			return "ffmpeg version 9.1 Copyright", nil
		}
		for i, a := range args {
			if a == "-c:v" && fail[args[i+1]] {
				return "Cannot open device\nNothing was written into output file", errors.New("exit 1")
			}
		}
		return "", nil
	}
}

func TestCheckVAAPI(t *testing.T) {
	defer func(f func(string) bool) { hasDevice = f }(hasDevice)
	e := Encoder{Name: "h264_vaapi", Codec: "h264", Family: VAAPI}

	hasDevice = func(string) bool { return false }
	if r := Check(context.Background(), fakeRun(nil), e); r.Status != Untested {
		t.Errorf("no render node: got %s", r.Status)
	}
	hasDevice = func(string) bool { return true }
	if r := Check(context.Background(), fakeRun(nil), e); r.Status != Ready {
		t.Errorf("working GPU: got %s", r.Status)
	}
	if r := Check(context.Background(), fakeRun(map[string]bool{"h264_vaapi": true}), e); r.Status != Failed {
		t.Errorf("broken GPU: got %s", r.Status)
	}
	args := strings.Join(probeArgs(e), " ")
	if !strings.Contains(args, "-vaapi_device "+VAAPIDevice) || !strings.Contains(args, "hwupload") {
		t.Errorf("probe must open the device and upload frames: %s", args)
	}
}

func TestCheck(t *testing.T) {
	run := fakeRun(map[string]bool{"hevc_rkmpp": true})
	cases := []struct {
		enc    Encoder
		status Status
		detail string
	}{
		{Encoder{Name: "libx264", Codec: "h264", Family: Software}, Builtin, ""},
		{Encoder{Name: "h264_rkmpp", Codec: "h264", Family: Rockchip}, Ready, ""},
		{Encoder{Name: "hevc_rkmpp", Codec: "hevc", Family: Rockchip}, Failed, "Cannot open device"},
		{Encoder{Name: "h264_qsv", Codec: "h264", Family: QSV}, Untested, ""},
	}
	for _, c := range cases {
		r := Check(context.Background(), run, c.enc)
		if r.Status != c.status || r.Detail != c.detail {
			t.Errorf("%s: got %s %q, want %s %q", c.enc.Name, r.Status, r.Detail, c.status, c.detail)
		}
	}
}

func TestReporterCaches(t *testing.T) {
	calls := 0
	run := fakeRun(nil)
	r := &Reporter{TTL: time.Minute, Run: func(ctx context.Context, a ...string) (string, error) {
		calls++
		return run(ctx, a...)
	}}
	rep, err := r.Get(context.Background())
	if err != nil || rep.Version != "9.1" || len(rep.Codecs) != len(Tracked) {
		t.Fatalf("report = %+v, %v", rep, err)
	}
	first := calls
	if _, err := r.Get(context.Background()); err != nil || calls != first {
		t.Errorf("second Get ran ffmpeg again (%d calls, was %d)", calls, first)
	}
}
