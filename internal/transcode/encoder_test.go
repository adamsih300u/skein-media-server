package transcode

import (
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/playback"
)

func TestEncoderChoiceOnlyAffectsEncodedVideo(t *testing.T) {
	enc := job(playback.Encode, playback.Copy, hevc, eac3)
	enc.Encoder = "h264_rkmpp"
	args, _ := Args(enc)
	if !has(args, "-c:v", "h264_rkmpp") || has(args, "-c:v", "libx264") {
		t.Errorf("want rkmpp only: %v", args)
	}

	cp := job(playback.Copy, playback.Encode, h264, eac3)
	cp.Encoder = "h264_rkmpp"
	args, _ = Args(cp)
	if !has(args, "-c:v", "copy") || has(args, "-c:v", "h264_rkmpp") {
		t.Errorf("copied video must ignore the encoder: %v", args)
	}
}

func TestVAAPIUploadsFramesToTheGPU(t *testing.T) {
	j := job(playback.Encode, playback.Copy, hevc, eac3)
	j.Encoder = "h264_vaapi"
	args, _ := Args(j)
	dev, in := indexOf(args, "-vaapi_device"), indexOf(args, "-i")
	if dev < 0 || dev > in || args[dev+1] != hwenc.VAAPIDevice {
		t.Errorf("-vaapi_device must come before -i: %v", args)
	}
	if !has(args, "-c:v", "h264_vaapi") || indexOf(args, "-pix_fmt") >= 0 {
		t.Errorf("want h264_vaapi and no -pix_fmt: %v", args)
	}
	vf := args[indexOf(args, "-vf")+1]
	if !strings.HasSuffix(vf, ",format=nv12,hwupload") {
		t.Errorf("filter must end with the upload: %q", vf)
	}

	cp := job(playback.Copy, playback.Encode, h264, eac3)
	cp.Encoder = "h264_vaapi"
	if args, _ = Args(cp); indexOf(args, "-vaapi_device") >= 0 {
		t.Errorf("copied video needs no GPU: %v", args)
	}
}

func indexOf(args []string, want string) int {
	for i, a := range args {
		if a == want {
			return i
		}
	}
	return -1
}

func TestUnknownEncoderFallsBackToSoftware(t *testing.T) {
	j := job(playback.Encode, playback.Copy, hevc, eac3)
	j.Encoder = "h264_nope"
	args, _ := Args(j)
	if !has(args, "-c:v", Software) {
		t.Errorf("want software fallback: %v", args)
	}
}

func TestManagerUseEncoder(t *testing.T) {
	var m Manager
	if m.Encoder() != Software {
		t.Errorf("default = %q", m.Encoder())
	}
	if m.UseEncoder("h264_nvenc") || m.Encoder() != Software {
		t.Error("unsupported encoder must be refused")
	}
	if !m.UseEncoder("h264_rkmpp") || m.Encoder() != "h264_rkmpp" {
		t.Error("supported encoder must be taken")
	}
}
