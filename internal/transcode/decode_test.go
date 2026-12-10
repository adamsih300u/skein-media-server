package transcode

import (
	"testing"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/playback"
)

func TestHardwareDecodeComesBeforeTheInput(t *testing.T) {
	j := job(playback.Encode, playback.Copy, hevc, eac3)
	j.DecodeVAAPI = true
	args, _ := Args(j)
	hw, in := indexOf(args, "-hwaccel"), indexOf(args, "-i")
	if hw < 0 || hw > in || args[hw+1] != "vaapi" || !has(args, "-hwaccel_device", hwenc.VAAPIDevice) {
		t.Errorf("-hwaccel vaapi must come before -i: %v", args)
	}
	if indexOf(args, "-hwaccel_output_format") >= 0 {
		t.Errorf("frames must return to system memory: %v", args)
	}
}

func TestNoHardwareDecodeByDefaultOrForCopiedVideo(t *testing.T) {
	if args, _ := Args(job(playback.Encode, playback.Copy, hevc, eac3)); indexOf(args, "-hwaccel") >= 0 {
		t.Errorf("software decode is the default: %v", args)
	}
	cp := job(playback.Copy, playback.Encode, h264, eac3)
	cp.DecodeVAAPI = true
	if args, _ := Args(cp); indexOf(args, "-hwaccel") >= 0 {
		t.Errorf("copied video is not decoded: %v", args)
	}
}
