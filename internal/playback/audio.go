package playback

import (
	"slices"
	"strings"
)

// Codecs a music transcode can end up as.
const (
	TargetFLAC = "flac"
	TargetAAC  = "aac"
	TargetMP3  = "mp3" // only when a client asks for it by name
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
		return CapAudio(src, plan)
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
	return CapAudio(src, plan)
}

// ForRequest decides a plain stream request, as Jellyfin's /Audio/{id}/stream
// and Subsonic's stream both make: want names a codec or container (empty,
// "raw" or the file's own mean "as it is") and maxBps caps the bitrate (0 for
// no cap). A file over the cap is converted to AAC.
func ForRequest(src Source, want string, maxBps int64) Plan {
	want = strings.ToLower(want)
	audio, _ := src.Streams.PrimaryAudio()
	family := Family(src.Container)
	caps := Caps{Profiles: []Profile{{Container: family, Audio: []string{audio.Codec}}}}
	if want != "" && want != "raw" && want != audio.Codec && Family(want) != family {
		caps = Caps{Profiles: []Profile{{Container: Family(want), Audio: []string{want}}}}
	}
	plan := DecideAudio(src, caps)
	if plan.Mode == Transcode && want == TargetMP3 {
		plan.Target = TargetMP3
	}
	if maxBps > 0 && src.rate() > maxBps {
		return Plan{Mode: Transcode, Audio: Encode, Target: lossyTarget(want)}
	}
	return plan
}

// lossyTarget is MP3 for a client that asked for it, AAC for the rest.
func lossyTarget(want string) string {
	if want == TargetMP3 {
		return TargetMP3
	}
	return TargetAAC
}

func totalBitrate(src Source) int64 {
	var n int64
	for _, s := range src.Streams {
		n += s.BitRate
	}
	return n
}

// plays reports whether the client plays codec inside this container.
func (c Caps) plays(family, codec string) bool {
	return slices.ContainsFunc(c.Profiles, func(p Profile) bool {
		return p.Container == family && slices.Contains(p.Audio, codec)
	})
}

// AudioMIME is the Content-Type of a converted music stream.
func AudioMIME(target string) string {
	switch target {
	case TargetFLAC:
		return "audio/flac"
	case TargetMP3:
		return "audio/mpeg"
	}
	return "audio/aac"
}
