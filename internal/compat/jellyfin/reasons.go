package jellyfin

import (
	"slices"
	"strings"

	"github.com/adamsih300u/skein/internal/playback"
)

// transcodeReasons names a plan's reasons in Jellyfin's TranscodeReason
// vocabulary, which clients show in their playback info panel. It reads the
// reasons playback.Decide already produced; nothing is decided here.
func transcodeReasons(plan playback.Plan) []string {
	var out []string
	add := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, r := range plan.Reasons {
		_, over := r.OverValue()
		switch {
		case over:
			add("ContainerBitrateExceedsLimit")
		case r.Part == "video":
			add("VideoCodecNotSupported")
		case r.Part == "audio" && r.Value == "another track":
			add("AudioIsExternal")
		case r.Part == "audio":
			add("AudioCodecNotSupported")
		case r.Part == "container":
			add("ContainerNotSupported")
		}
	}
	return out
}

// reasonsParam is the comma-joined TranscodeReasons query value.
func reasonsParam(plan playback.Plan) string {
	return strings.Join(transcodeReasons(plan), ",")
}
