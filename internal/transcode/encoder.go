package transcode

import (
	"strings"
	"sync/atomic"
)

// Software is the encoder used when no hardware one is chosen.
const Software = "libx264"

// encoderArgs maps an ffmpeg H.264 encoder to its rate-control flags. Most
// take system-memory yuv420p frames, so the filter chain is shared; VAAPI
// encoders take GPU frames (see isVAAPI). Encoders with no entry fall back to
// Software.
var encoderArgs = map[string][]string{
	Software:     {"-preset", "veryfast", "-crf", "21"},
	"h264_rkmpp": {"-rc_mode", "VBR", "-b:v", "8M", "-maxrate", "12M"},
	"h264_vaapi": {"-profile:v", "high", "-b:v", "8M", "-maxrate", "12M"},
}

// isVAAPI reports whether name needs a VAAPI device and GPU frames.
func isVAAPI(name string) bool { return strings.HasSuffix(name, "_vaapi") && Supported(name) }

// Supported reports whether name can be used as the H.264 encoder.
func Supported(name string) bool {
	_, ok := encoderArgs[name]
	return ok
}

// encoderFlags returns "-c:v <name> ..." for name, or the software encoder
// when name is empty or unknown.
func encoderFlags(name string) []string {
	flags, ok := encoderArgs[name]
	if !ok {
		name, flags = Software, encoderArgs[Software]
	}
	return append([]string{"-c:v", name}, flags...)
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
