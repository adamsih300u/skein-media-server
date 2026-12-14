package hwenc

import "testing"

func TestPickTakesFirstReadyHardwareEncoder(t *testing.T) {
	sw := Result{Encoder: Encoder{Name: "libx264", Codec: "h264", Family: Software}, Status: Builtin}
	vaapi := Result{Encoder: Encoder{Name: "h264_vaapi", Codec: "h264", Family: VAAPI}, Status: Untested}
	bad := Result{Encoder: Encoder{Name: "h264_nvenc", Codec: "h264", Family: NVENC}, Status: Failed}
	rk := Result{Encoder: Encoder{Name: "h264_rkmpp", Codec: "h264", Family: Rockchip}, Status: Ready}

	rep := Report{Codecs: []CodecReport{{Codec: "h264", Encoders: []Result{sw, vaapi, bad, rk}}}}
	if got := rep.Pick("h264"); got != "h264_rkmpp" {
		t.Errorf("Pick = %q", got)
	}
	rep.Codecs[0].Encoders = []Result{sw, vaapi, bad}
	if got := rep.Pick("h264"); got != "" {
		t.Errorf("no ready hardware: Pick = %q", got)
	}
	if got := rep.Pick("hevc"); got != "" {
		t.Errorf("other codec: Pick = %q", got)
	}
}

func TestReadyListsOnlyWorkingHardware(t *testing.T) {
	rep := Report{Codecs: []CodecReport{{Codec: "hevc", Encoders: []Result{
		{Encoder: Encoder{Name: "libx265", Family: Software}, Status: Builtin},
		{Encoder: Encoder{Name: "hevc_vaapi", Family: VAAPI}, Status: Ready},
		{Encoder: Encoder{Name: "hevc_rkmpp", Family: Rockchip}, Status: Failed},
	}}}}
	got := rep.Ready()
	if len(got) != 1 || got[0] != "hevc_vaapi" {
		t.Fatalf("got %v", got)
	}
}
