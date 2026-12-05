package transcode

import (
	"testing"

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
	if m.UseEncoder("h264_vaapi") || m.Encoder() != Software {
		t.Error("unsupported encoder must be refused")
	}
	if !m.UseEncoder("h264_rkmpp") || m.Encoder() != "h264_rkmpp" {
		t.Error("supported encoder must be taken")
	}
}
