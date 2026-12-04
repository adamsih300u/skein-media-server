// Package hwenc reports which video encoders this server's ffmpeg has and
// whether the hardware ones work here. Codec names are ffprobe's ("h264",
// "hevc"), the same as the playback package uses.
package hwenc

import (
	"sort"
	"strings"
)

// Family is how an encoder does its work.
type Family string

const (
	Software     Family = "software"
	Rockchip     Family = "rockchip"
	VAAPI        Family = "vaapi"
	QSV          Family = "qsv"
	NVENC        Family = "nvenc"
	Vulkan       Family = "vulkan"
	AMF          Family = "amf"
	VideoToolbox Family = "videotoolbox"
	V4L2         Family = "v4l2"
)

// suffixes maps an encoder name suffix to its hardware family.
var suffixes = map[string]Family{
	"_rkmpp": Rockchip, "_vaapi": VAAPI, "_qsv": QSV, "_nvenc": NVENC,
	"_vulkan": Vulkan, "_amf": AMF, "_videotoolbox": VideoToolbox, "_v4l2m2m": V4L2,
}

// software maps the software encoders we know to the codec they make.
var software = map[string]string{
	"libx264": "h264", "libx265": "hevc", "libsvtav1": "av1",
	"libaom-av1": "av1", "librav1e": "av1", "libvpx-vp9": "vp9",
}

// Tracked is the order codecs appear in a report.
var Tracked = []string{"h264", "hevc", "av1", "vp9"}

// Encoder is one ffmpeg video encoder.
type Encoder struct {
	Name   string
	Codec  string
	Family Family
}

// Hardware reports whether the encoder runs on dedicated silicon.
func (e Encoder) Hardware() bool { return e.Family != Software }

// classify names an encoder's codec and family; ok is false for encoders we
// don't track.
func classify(name string) (Encoder, bool) {
	if codec, ok := software[name]; ok {
		return Encoder{Name: name, Codec: codec, Family: Software}, true
	}
	for suffix, fam := range suffixes {
		if base, found := strings.CutSuffix(name, suffix); found && tracked(base) {
			return Encoder{Name: name, Codec: base, Family: fam}, true
		}
	}
	return Encoder{}, false
}

func tracked(codec string) bool {
	for _, c := range Tracked {
		if c == codec {
			return true
		}
	}
	return false
}

// Parse reads the output of `ffmpeg -encoders` and returns the tracked video
// encoders, software first, then by name.
func Parse(out string) []Encoder {
	var encs []Encoder
	body := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "------") {
			body = true
			continue
		}
		f := strings.Fields(line)
		if !body || len(f) < 2 || !strings.HasPrefix(f[0], "V") {
			continue
		}
		if e, ok := classify(f[1]); ok {
			encs = append(encs, e)
		}
	}
	sort.Slice(encs, func(i, j int) bool {
		a, b := encs[i], encs[j]
		if a.Hardware() != b.Hardware() {
			return !a.Hardware()
		}
		return a.Name < b.Name
	})
	return encs
}
