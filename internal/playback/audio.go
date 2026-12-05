package playback

import (
	"slices"
	"strings"
)

// Codecs a music transcode can end up as.
const (
	TargetFLAC = "flac"
	TargetAAC  = "aac"
)

// losslessCodecs are the source codecs worth keeping lossless when the
// client can play FLAC, so a transcode of them loses nothing audible.
var losslessCodecs = []string{"alac", "ape", "wavpack", "tta", "wmalossless", "mlp", "truehd"}

// isLossless reports whether codec keeps every sample: PCM, DSD, FLAC and
// the lossless codecs above.
func isLossless(codec string) bool {
	return codec == "flac" || strings.HasPrefix(codec, "pcm_") || strings.HasPrefix(codec, "dsd_") ||
		slices.Contains(losslessCodecs, codec)
}

// DecideAudio picks how a music track reaches a client: the file as it is
// when the client plays its container and codec, otherwise audio converted
// to FLAC (lossless sources, when the client plays FLAC) or AAC. Only the
// audio is judged: music has no video to copy.
func DecideAudio(src Source, caps Caps) Plan {
	plan := Plan{Container: Family(src.Container), AudioIdx: -1, Video: None, Audio: None}
	audio, ok := src.Streams.PrimaryAudio()
	if !ok {
		plan.Mode, plan.Reasons = Transcode, []Reason{{"audio", "none"}}
		return plan
	}
	plan.AudioIdx, plan.Audio = audio.Index, Copy
	if caps.plays(plan.Container, audio.Codec) {
		plan.Mode = Direct
		return plan
	}
	why := Reason{"container", plan.Container}
	if !caps.decodes(audio.Codec, func(p Profile) []string { return p.Audio }) {
		why = Reason{"audio", audio.Codec}
	}
	plan.Audio, plan.Mode, plan.Reasons = Encode, Transcode, []Reason{why}
	plan.Target = TargetAAC
	if isLossless(audio.Codec) && caps.decodes(TargetFLAC, func(p Profile) []string { return p.Audio }) {
		plan.Target = TargetFLAC
	}
	return plan
}

// plays reports whether the client plays codec inside this container.
func (c Caps) plays(family, codec string) bool {
	return slices.ContainsFunc(c.Profiles, func(p Profile) bool {
		return p.Container == family && slices.Contains(p.Audio, codec)
	})
}

// AudioMIME is the Content-Type of a converted music stream.
func AudioMIME(target string) string {
	if target == TargetFLAC {
		return "audio/flac"
	}
	return "audio/aac"
}
