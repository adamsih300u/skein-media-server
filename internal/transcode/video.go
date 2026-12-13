package transcode

import (
	"fmt"
	"strconv"

	"github.com/adamsih300u/skein/internal/playback"
)

// MaxHeight caps encoded video; copied video keeps its own size.
const MaxHeight = 1080

// HDR transfer functions that need tone-mapping when encoding to 8-bit SDR.
var hdrTransfers = map[string]bool{"smpte2084": true, "arib-std-b67": true}

// tonemap is the zscale/tonemap chain from HDR to BT.709 SDR.
const tonemap = "zscale=t=linear:npl=100,format=gbrpf32le,zscale=p=bt709," +
	"tonemap=hable:desat=0,zscale=t=bt709:m=bt709:r=tv,format=yuv420p"

func videoArgs(j Job) ([]string, error) {
	switch j.Plan.Video {
	case playback.None:
		return []string{"-vn"}, nil
	case playback.Copy:
		args := []string{"-map", "0:" + strconv.Itoa(j.Video.Index), "-c:v", "copy"}
		if j.Video.Codec == "hevc" && !isTS(j.Plan) {
			args = append(args, "-tag:v", "hvc1") // what Apple and browsers expect in MP4
		}
		return args, nil
	case playback.Encode:
		args := append([]string{"-map", "0:" + strconv.Itoa(j.Video.Index)}, encoderFlags(j.Encoder)...)
		args = append(args, rateFlags(j.Encoder, videoBudget(j))...)
		filter := videoFilter(j)
		if isVAAPI(j.Encoder) { // GPU frames: no -pix_fmt, upload after the CPU filters
			filter += ",format=nv12,hwupload"
		} else {
			args = append(args, "-pix_fmt", "yuv420p")
		}
		return append(args,
			"-vf", filter,
			"-sc_threshold", "0",
			// A keyframe on every grid line crossed, wherever the run starts.
			"-force_key_frames", fmt.Sprintf("expr:if(isnan(prev_forced_t),1,gt(floor((t+0.001)/%[1]d),floor((prev_forced_t+0.001)/%[1]d)))", SegmentSeconds),
		), nil
	}
	return nil, unknown("video", j.Plan.Video)
}

// videoFilter scales down (keeping even dimensions) and
// tone-maps HDR sources.
func videoFilter(j Job) string {
	scale := fmt.Sprintf("scale=-2:'min(ih,%d)'", height(videoBudget(j)))
	if hdrTransfers[j.Video.ColorTrans] {
		return tonemap + "," + scale
	}
	return scale
}
