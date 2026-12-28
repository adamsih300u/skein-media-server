package convert

import (
	"slices"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/media"
)

// Encoder is one FFmpeg video encoder and how to drive it at a quality
// number. For every encoder a higher number means a smaller file and a worse
// picture, so one search serves them all.
type Encoder struct {
	Name     string
	Hardware bool
	Upload   bool     // frames go to the device with hwupload (VAAPI); otherwise the encoder takes system frames
	Flag     string   // the quality flag: "-crf", "-qp" or "-qp_init"
	Min, Max int      // the range the search may use
	Start    int      // the first quality to try
	Extra    []string // flags the encoder always gets
	Pre      []string // flags before the input, such as a device
	Decode   []string // hardware decode flags for the source, set per job; empty decodes on the CPU
	TenBit   bool     // keeps 10-bit video; otherwise a 10-bit source is reduced to 8-bit
}

// encoders are the encoders conversion can drive, by FFmpeg name. Hardware
// encoders appear only where a test encode worked (hwenc).
var encoders = map[string]Encoder{
	"libx264":   {Name: "libx264", Flag: "-crf", Min: 14, Max: 30, Start: 21, Extra: []string{"-preset", "medium"}},
	"libx265":   {Name: "libx265", Flag: "-crf", Min: 16, Max: 34, Start: 22, Extra: []string{"-preset", "medium"}, TenBit: true},
	"libsvtav1": {Name: "libsvtav1", Flag: "-crf", Min: 20, Max: 50, Start: 32, Extra: []string{"-preset", "6"}, TenBit: true},
	"h264_vaapi": {Name: "h264_vaapi", Hardware: true, Upload: true, Flag: "-qp", Min: 16, Max: 34, Start: 24,
		Pre: []string{"-vaapi_device", hwenc.VAAPIDevice}},
	"hevc_vaapi": {Name: "hevc_vaapi", Hardware: true, Upload: true, Flag: "-qp", Min: 16, Max: 38, Start: 26, TenBit: true,
		Pre: []string{"-vaapi_device", hwenc.VAAPIDevice}},
	// Rockchip MPP: constant-QP mode, 8-bit only (the encoder has a single main profile).
	"h264_rkmpp": {Name: "h264_rkmpp", Hardware: true, Flag: "-qp_init", Min: 16, Max: 40, Start: 26,
		Extra: []string{"-rc_mode", "CQP"}},
	"hevc_rkmpp": {Name: "hevc_rkmpp", Hardware: true, Flag: "-qp_init", Min: 16, Max: 42, Start: 28,
		Extra: []string{"-rc_mode", "CQP"}},
}

// software names the encoder for each target codec. hardware lists the
// hardware encoders for a codec in order of preference; the first one whose
// test encode worked on the machine wins. AV1 has no hardware entry: its
// quality scale is not verified.
var (
	software = map[Codec]string{H264: "libx264", H265: "libx265", AV1: "libsvtav1"}
	hardware = map[Codec][]string{
		H264: {"h264_vaapi", "h264_rkmpp"},
		H265: {"hevc_vaapi", "hevc_rkmpp"},
	}
)

// SoftwareEncoder is the encoder that runs on any CPU.
func SoftwareEncoder(c Codec) Encoder { return encoders[software[c]] }

// Choose picks the encoder for a profile and its main video stream. ready
// lists the hardware encoders whose test encode worked on this machine. The
// reason says why a hardware encoder was not used.
func Choose(p Profile, v media.Stream, ready []string) (enc Encoder, reason string) {
	sw := SoftwareEncoder(p.Codec)
	names := hardware[p.Codec]
	if why := p.software(v); why != "" {
		return sw, why
	}
	if len(names) == 0 {
		return sw, "no hardware encoder is supported for " + string(p.Codec)
	}
	var skipped []string
	for _, name := range names {
		hw := encoders[name]
		switch {
		case !slices.Contains(ready, name):
			skipped = append(skipped, name+" is not ready on this machine")
		case v.Depth() > 8 && !hw.TenBit:
			skipped = append(skipped, name+" cannot keep 10-bit video")
		default:
			return hw, ""
		}
	}
	return sw, strings.Join(skipped, "; ")
}

// pixFmt is the pixel format the encoder is given for a source of depth bits.
func (e Encoder) pixFmt(depth int) string {
	if depth > 8 && e.TenBit {
		if e.Hardware {
			return "p010"
		}
		return "yuv420p10le"
	}
	if e.Hardware {
		return "nv12"
	}
	return "yuv420p"
}

// videoFlags are the per-stream flags for video stream number n. maxH caps
// the height: the scale filter never enlarges a smaller picture.
func (e Encoder) videoFlags(n int, s media.Stream, maxH int) []string {
	i := strconv.Itoa(n)
	var chain []string
	if s.Interlaced() {
		chain = append(chain, deinterlace)
	}
	if maxH > 0 {
		chain = append(chain, ScaleFilter(maxH))
	}
	if e.Upload {
		chain = append(chain, "format="+e.pixFmt(s.Depth()), "hwupload")
		return []string{"-filter:v:" + i, strings.Join(chain, ",")}
	}
	out := []string{"-pix_fmt:v:" + i, e.pixFmt(s.Depth())}
	if len(chain) > 0 {
		out = append(out, "-filter:v:"+i, strings.Join(chain, ","))
	}
	return out
}

// ScaleFilter shrinks the picture to at most h lines and keeps its shape.
func ScaleFilter(h int) string { return "scale=-2:'min(" + strconv.Itoa(h) + ",ih)'" }
