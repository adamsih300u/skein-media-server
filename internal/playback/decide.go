package playback

import (
	"fmt"
	"slices"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// aviFamily is the container whose audio is encoded, not copied, when the
// video is encoded.
const aviFamily = "avi"

// Decide picks the lightest way to deliver src to a client with caps:
//
//   - Direct: container, video and the starting audio track all play as is.
//   - Remux: the video plays, but the container or audio doesn't.
//   - Transcode: the video itself can't be decoded.
//
// A browser plays only the file's primary audio track, so that is the one
// judged; choosing another track (Source.AudioPick) is a remux or
// transcode job.
func Decide(src Source, caps Caps) Plan {
	plan := Plan{Container: Family(src.Container), AudioIdx: -1, Video: None, Audio: None}
	video, hasVideo := src.Streams.First(media.Video)
	audio, hasAudio := src.Streams.PrimaryAudio()
	primary := audio.Index
	if pick, ok := src.Streams.ByIndex(src.AudioPick, media.Audio); ok {
		audio = pick
	}
	if hasAudio {
		plan.AudioIdx = audio.Index
	}
	if !hasVideo {
		plan.Mode, plan.Reasons = Transcode, []Reason{{"video", "none"}}
		return plan
	}

	plan.Video = Copy
	if why := caps.videoWhy(video); why != "" {
		plan.Video = Encode
		plan.Reasons = append(plan.Reasons, Reason{"video", why})
	}
	if hasAudio {
		plan.Audio = Copy
		if !caps.decodes(audio.Codec, func(p Profile) []string { return p.Audio }) {
			plan.Audio = Encode
			plan.Reasons = append(plan.Reasons, Reason{"audio", audio.Codec})
		}
	}
	if hasAudio && src.AudioFilter != "" {
		plan.Audio, plan.AudioFilter = Encode, src.AudioFilter
		plan.Reasons = append(plan.Reasons, Reason{"audio", languageFilter})
	}
	if hasAudio && audio.Index != primary {
		plan.Reasons = append(plan.Reasons, Reason{"audio", "another track"})
	}
	if plan.Video == Copy {
		if why := caps.containerFit(plan.Container, video, audio, plan.Audio == Copy); why != "" {
			plan.Reasons = append(plan.Reasons, Reason{"container", why})
		}
	}

	if src.OverLimit() {
		plan.Video = Encode
		plan.Reasons = append(plan.Reasons, overReason("video", src.MaxBitRate))
	}

	if len(plan.Reasons) == 0 {
		plan.Mode = Direct
		return plan
	}
	hlsFit(&plan, video.Codec, audio.Codec)
	plan.Segments = segmentsFor(caps.Segments)
	plan.Mode = Remux
	if plan.Video == Encode {
		plan.Mode = Transcode
		if plan.Audio == Copy && plan.Container == aviFamily {
			// AVI audio keeps loose source timestamps that HLS segments inherit
			// when copied beside video built on a clean clock.
			plan.Audio = Encode
			plan.Reasons = append(plan.Reasons, Reason{"audio", fmt.Sprintf("%s in %s", audio.Codec, aviFamily)})
		}
		if plan.MaxBitRate = src.MaxBitRate; plan.MaxBitRate > 0 && hasAudio {
			plan.Audio = Encode // so the whole stream's size is known
		}
	}
	return plan
}

// videoWhy explains why the client can't take the video stream as is, or
// returns "".
func (c Caps) videoWhy(v media.Stream) string {
	if why := c.videoLimit(v); why != "" {
		return why
	}
	if !c.decodes(v.Codec, func(p Profile) []string { return p.Video }) {
		return v.Codec
	}
	return ""
}

// containerFit explains why the client can't play this video (and audio,
// when checkAudio) inside the source's own container, or returns "".
func (c Caps) containerFit(family string, v, a media.Stream, checkAudio bool) string {
	i := slices.IndexFunc(c.Profiles, func(p Profile) bool { return p.Container == family })
	switch {
	case i < 0:
		return family
	case !slices.Contains(c.Profiles[i].Video, v.Codec):
		return fmt.Sprintf("%s in %s", v.Codec, family)
	case checkAudio && !slices.Contains(c.Profiles[i].Audio, a.Codec):
		return fmt.Sprintf("%s in %s", a.Codec, family)
	}
	return ""
}

// decodes reports whether any profile lists codec: the client can decode it
// from some container, which is all a remux needs.
func (c Caps) decodes(codec string, list func(Profile) []string) bool {
	return slices.ContainsFunc(c.Profiles, func(p Profile) bool { return slices.Contains(list(p), codec) })
}

// videoLimit explains which cap v exceeds, or returns "".
func (c Caps) videoLimit(v media.Stream) string {
	for _, l := range c.Limits {
		if !strings.EqualFold(l.Codec, v.Codec) {
			continue
		}
		if l.MaxBitDepth > 0 && v.Depth() > l.MaxBitDepth {
			return fmt.Sprintf("%s %d-bit", v.Codec, v.Depth())
		}
		if l.MaxHeight > 0 && v.Height > l.MaxHeight {
			return fmt.Sprintf("%s %dp", v.Codec, v.Height)
		}
	}
	return ""
}
