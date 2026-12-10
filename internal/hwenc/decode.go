package hwenc

import (
	"context"
	"os/exec"
	"sort"
	"strings"
)

// DecodeStatus is how a codec is decoded on this machine.
type DecodeStatus string

const (
	DecodeHardware DecodeStatus = "hardware" // the driver lists a decode entry
	DecodeSoftware DecodeStatus = "software" // ffmpeg decodes on the CPU
	DecodeNone     DecodeStatus = "none"     // no decoder
)

// DecodeTracked is the order codecs appear in the decode report.
var DecodeTracked = []string{"h264", "hevc", "av1", "vp9", "mpeg2video"}

// Decoder says how one codec is decoded.
type Decoder struct {
	Codec    string
	Status   DecodeStatus
	Via      string   // "vaapi", "rkmpp", or the software decoder's name
	Profiles []string // hardware profiles the driver lists
}

// vaProfiles maps a VA-API profile name prefix to the codec it decodes.
var vaProfiles = map[string]string{
	"VAProfileH264": "h264", "VAProfileHEVC": "hevc", "VAProfileAV1": "av1",
	"VAProfileVP9": "vp9", "VAProfileMPEG2": "mpeg2video",
}

// ParseVainfo reads `vainfo` output and returns the profiles that have a
// decode entry (VAEntrypointVLD), grouped by codec name and in listed order.
func ParseVainfo(out string) map[string][]string {
	got := map[string][]string{}
	for _, line := range strings.Split(out, "\n") {
		name, entry, ok := strings.Cut(line, ":")
		name, entry = strings.TrimSpace(name), strings.TrimSpace(entry)
		if !ok || !strings.HasPrefix(name, "VAProfile") || entry != "VAEntrypointVLD" {
			continue
		}
		for prefix, codec := range vaProfiles {
			if rest, found := strings.CutPrefix(name, prefix); found {
				got[codec] = append(got[codec], strings.TrimLeft(rest, "_"))
			}
		}
	}
	return got
}

// softwareDecoders maps a codec to the ffmpeg decoders that run on the CPU.
// libdav1d comes first for AV1: it is the fast one.
var softwareDecoders = map[string][]string{
	"h264": {"h264"}, "hevc": {"hevc"}, "vp9": {"vp9"}, "mpeg2video": {"mpeg2video"},
	"av1": {"libdav1d", "libaom-av1", "av1"},
}

// hwDecoderSuffixes are the hardware decoders ffmpeg lists by name.
var hwDecoderSuffixes = []string{"_rkmpp", "_cuvid", "_qsv"}

// ParseDecoders reads `ffmpeg -decoders` and returns the names of the video
// decoders it lists.
func ParseDecoders(out string) map[string]bool {
	names := map[string]bool{}
	body := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "------") {
			body = true
			continue
		}
		f := strings.Fields(line)
		if body && len(f) >= 2 && strings.HasPrefix(f[0], "V") {
			names[f[1]] = true
		}
	}
	return names
}

// Decoders decides, for each tracked codec, how this machine decodes it:
// hardware when the VA-API driver lists it or ffmpeg names a hardware decoder,
// else software, else none. A listed entry is a claim by the driver, not a
// test decode.
func Decoders(va map[string][]string, names map[string]bool) []Decoder {
	out := make([]Decoder, 0, len(DecodeTracked))
	for _, codec := range DecodeTracked {
		d := Decoder{Codec: codec, Status: DecodeNone}
		switch hw := hardwareDecoder(codec, names); {
		case len(va[codec]) > 0:
			d.Status, d.Via, d.Profiles = DecodeHardware, "vaapi", va[codec]
		case hw != "":
			d.Status, d.Via = DecodeHardware, strings.TrimPrefix(hw[strings.LastIndex(hw, "_"):], "_")
		default:
			for _, n := range softwareDecoders[codec] {
				if names[n] {
					d.Status, d.Via = DecodeSoftware, n
					break
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// hardwareDecoder returns the name of a hardware decoder for codec, or "".
func hardwareDecoder(codec string, names map[string]bool) string {
	var found []string
	for _, s := range hwDecoderSuffixes {
		if n := codec + s; names[n] {
			found = append(found, n)
		}
	}
	sort.Strings(found)
	if len(found) == 0 {
		return ""
	}
	return found[0]
}

// Vainfo runs `vainfo` on a render node and returns its output.
type Vainfo func(ctx context.Context, device string) (string, error)

// VainfoBinary runs the named vainfo binary.
func VainfoBinary(bin string) Vainfo {
	return func(ctx context.Context, device string) (string, error) {
		out, err := exec.CommandContext(ctx, bin, "--display", "drm", "--device", device).CombinedOutput()
		return string(out), err
	}
}

// DecodesVAAPI reports whether the report lists hardware decode for codec on the VA-API
// interface, which is the one the transcoder can use.
func (r Report) DecodesVAAPI(codec string) bool {
	for _, d := range r.Decoders {
		if d.Codec == codec {
			return d.Status == DecodeHardware && d.Via == "vaapi"
		}
	}
	return false
}

// DecodesInHardware reports whether the report lists hardware decode for codec
// on any interface.
func (r Report) DecodesInHardware(codec string) bool {
	for _, d := range r.Decoders {
		if d.Codec == codec {
			return d.Status == DecodeHardware
		}
	}
	return false
}
