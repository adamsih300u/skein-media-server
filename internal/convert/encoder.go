package convert

import (
	"slices"
	"strconv"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/media"
)

// Encoder is one FFmpeg video encoder and how to drive it at a quality
// number. For every encoder a higher number means a smaller file and a worse
// picture, so one search serves them all.
type Encoder struct {
	Name     string
	Hardware bool
	Flag     string   // the quality flag: "-crf" or "-qp"
	Min, Max int      // the range the search may use
	Start    int      // the first quality to try
	Extra    []string // flags the encoder always gets
	Pre      []string // flags before the input, such as a device
	TenBit   bool     // keeps 10-bit video; otherwise a 10-bit source is reduced to 8-bit
}

// encoders are the encoders conversion can drive, by FFmpeg name. Hardware
// encoders appear only where a test encode worked (hwenc).
var encoders = map[string]Encoder{
	"libx264":   {Name: "libx264", Flag: "-crf", Min: 14, Max: 30, Start: 21, Extra: []string{"-preset", "medium"}},
	"libx265":   {Name: "libx265", Flag: "-crf", Min: 16, Max: 34, Start: 22, Extra: []string{"-preset", "medium"}, TenBit: true},
	"libsvtav1": {Name: "libsvtav1", Flag: "-crf", Min: 20, Max: 50, Start: 32, Extra: []string{"-preset", "6"}, TenBit: true},
	"h264_vaapi": {Name: "h264_vaapi", Hardware: true, Flag: "-qp", Min: 16, Max: 34, Start: 24,
		Pre: []string{"-vaapi_device", hwenc.VAAPIDevice}},
	"hevc_vaapi": {Name: "hevc_vaapi", Hardware: true, Flag: "-qp", Min: 16, Max: 38, Start: 26, TenBit: true,
		Pre: []string{"-vaapi_device", hwenc.VAAPIDevice}},
}

// software and hardware name the encoder for each target codec. AV1 has no
// hardware entry: its VAAPI quality scale is not verified.
var (
	software = map[Codec]string{H264: "libx264", H265: "libx265", AV1: "libsvtav1"}
	hardware = map[Codec]string{H264: "h264_vaapi", H265: "hevc_vaapi"}
)

// SoftwareEncoder is the encoder that runs on any CPU.
func SoftwareEncoder(c Codec) Encoder { return encoders[software[c]] }

// Choose picks the encoder for a profile and its main video stream. ready
// lists the hardware encoders whose test encode worked on this machine. The
// reason says why a hardware encoder was not used.
func Choose(p Profile, v media.Stream, ready []string) (enc Encoder, reason string) {
	sw := SoftwareEncoder(p.Codec)
	hw, ok := encoders[hardware[p.Codec]]
	switch {
	case p.SoftwareOnly:
		return sw, "the profile is software only"
	case !ok:
		return sw, "no hardware encoder is supported for " + string(p.Codec)
	case !slices.Contains(ready, hw.Name):
		return sw, hw.Name + " is not ready on this machine"
	case v.Depth() > 8 && !hw.TenBit:
		return sw, hw.Name + " cannot keep 10-bit video"
	}
	return hw, ""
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

// videoFlags are the per-stream flags for video stream number n.
func (e Encoder) videoFlags(n int, s media.Stream) []string {
	i := strconv.Itoa(n)
	if e.Hardware {
		return []string{"-filter:v:" + i, "format=" + e.pixFmt(s.Depth()) + ",hwupload"}
	}
	return []string{"-pix_fmt:v:" + i, e.pixFmt(s.Depth())}
}
