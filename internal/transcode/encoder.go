package transcode

import (
	"strings"
	"sync/atomic"
)

// Software is the encoder used when no hardware one is chosen.
const Software = "libx264"

// profile is how one H.264 encoder is driven. With no bitrate limit it aims
// for quality, not a size: the picture gets the bits it needs, so scene cuts
// stay clean. A limit replaces quality with the cap flags in rateFlags.
type profile struct {
	base    []string // always
	quality []string // with no limit, after base
}

// profiles maps an ffmpeg H.264 encoder to its profile. Most take
// system-memory yuv420p frames, so the filter chain is shared; VAAPI encoders
// take GPU frames (see isVAAPI). Encoders with no entry fall back to Software.
var profiles = map[string]profile{
	// CRF 18 is visually close to the source.
	Software: {base: []string{"-preset", "veryfast", "-crf", "18"}},
	// Constant QP is the one quality mode every VAAPI driver offers.
	"h264_vaapi": {base: []string{"-profile:v", "high"}, quality: []string{"-qp", "19"}},
	// MPP has no quality mode here: a high average with a high ceiling.
	"h264_rkmpp": {base: []string{"-rc_mode", "VBR"}, quality: []string{"-b:v", "16M", "-maxrate", "40M"}},
}

// resolve returns name and its profile, or Software when name is empty or
// unknown.
func resolve(name string) (string, profile) {
	if p, ok := profiles[name]; ok {
		return name, p
	}
	return Software, profiles[Software]
}

// isVAAPI reports whether name needs a VAAPI device and GPU frames.
func isVAAPI(name string) bool { return strings.HasSuffix(name, "_vaapi") && Supported(name) }

// Supported reports whether name can be used as the H.264 encoder.
func Supported(name string) bool {
	_, ok := profiles[name]
	return ok
}

// encoderFlags returns "-c:v <name> ..." for name, or the software encoder
// when name is empty or unknown.
func encoderFlags(name string) []string {
	name, p := resolve(name)
	return append([]string{"-c:v", name}, p.base...)
}

// chosen holds the encoder new sessions use; it can change while running,
// once the startup probe finishes.
type chosen struct{ v atomic.Pointer[string] }

func (c *chosen) set(name string) { c.v.Store(&name) }

func (c *chosen) get() string {
	if p := c.v.Load(); p != nil {
		return *p
	}
	return Software
}
