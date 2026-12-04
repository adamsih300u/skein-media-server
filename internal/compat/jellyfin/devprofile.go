package jellyfin

import (
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// PlaybackInfoRequest is the body of POST /Items/{id}/PlaybackInfo. Only the
// fields Skein acts on are read.
type PlaybackInfoRequest struct {
	DeviceProfile    *DeviceProfile `json:"DeviceProfile"`
	AudioStreamIndex *int           `json:"AudioStreamIndex"`
	StartTimeTicks   int64          `json:"StartTimeTicks"`
}

// ticksPerSecond is Jellyfin's time unit (100 ns).
const ticksPerSecond = 10_000_000

// startSec is the requested start position in seconds, never negative.
func (r PlaybackInfoRequest) startSec() float64 {
	return float64(max(r.StartTimeTicks, 0)) / ticksPerSecond
}

// DeviceProfile is what a client says it can play.
type DeviceProfile struct {
	DirectPlayProfiles []DirectPlayProfile `json:"DirectPlayProfiles"`
	CodecProfiles      []CodecProfile      `json:"CodecProfiles"`
}

// DirectPlayProfile lists containers and the codecs playable inside them.
// Each field is a comma list; an empty one means "anything".
type DirectPlayProfile struct {
	Type       string `json:"Type"`
	Container  string `json:"Container"`
	VideoCodec string `json:"VideoCodec"`
	AudioCodec string `json:"AudioCodec"`
}

// CodecProfile limits one codec (bit depth, height, ...).
type CodecProfile struct {
	Type       string             `json:"Type"`
	Codec      string             `json:"Codec"`
	Conditions []ProfileCondition `json:"Conditions"`
}

// ProfileCondition is one limit, e.g. VideoBitDepth LessThanEqual 8.
type ProfileCondition struct {
	Condition string `json:"Condition"`
	Property  string `json:"Property"`
	Value     string `json:"Value"`
}

// codecAlias maps Jellyfin's codec spellings onto ffprobe's.
var codecAlias = map[string]string{"h265": "hevc", "avc": "h264"}

// capsFor turns a device profile into the decider's Caps for one file. A
// missing profile, or a list left empty, means the client takes what the
// file has: the source's own container and codecs fill in for "anything".
func (d *DeviceProfile) capsFor(streams media.Streams, container string) playback.Caps {
	family := playback.Family(container)
	video, _ := streams.First(media.Video)
	var caps playback.Caps
	if d != nil {
		for _, p := range d.DirectPlayProfiles {
			if !strings.EqualFold(p.Type, "Video") {
				continue
			}
			vids, auds := codecList(p.VideoCodec, video.Codec), audioCodecs(streams, p.AudioCodec)
			for _, c := range splitList(p.Container, container) {
				caps.Profiles = mergeProfile(caps.Profiles, playback.Family(c), vids, auds)
			}
		}
		caps.Limits = d.limits()
	}
	if len(caps.Profiles) == 0 {
		caps.Profiles = []playback.Profile{{Container: family, Video: []string{video.Codec}, Audio: audioCodecs(streams, "")}}
	}
	return caps
}

// audioCodecs is the profile's audio codecs, or every audio codec in the
// file when the profile names none.
func audioCodecs(streams media.Streams, list string) []string {
	if list != "" {
		return codecList(list, "")
	}
	var out []string
	for _, s := range streams {
		if s.Type == media.Audio {
			out = append(out, s.Codec)
		}
	}
	return out
}

// codecList reads a comma list of codecs, lower-cased and aliased to
// ffprobe's names. An empty list yields fallback.
func codecList(list, fallback string) []string {
	var out []string
	for _, c := range splitList(list, fallback) {
		c = strings.ToLower(c)
		if a, ok := codecAlias[c]; ok {
			c = a
		}
		out = append(out, c)
	}
	return out
}

func splitList(list, fallback string) []string {
	if strings.TrimSpace(list) == "" {
		if fallback == "" {
			return nil
		}
		return []string{fallback}
	}
	var out []string
	for _, s := range strings.Split(list, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// mergeProfile adds codecs to the profile for family, creating it if new, so
// "mp4" and "m4v" entries become one MP4 profile.
func mergeProfile(ps []playback.Profile, family string, video, audio []string) []playback.Profile {
	for i := range ps {
		if ps[i].Container == family {
			ps[i].Video, ps[i].Audio = append(ps[i].Video, video...), append(ps[i].Audio, audio...)
			return ps
		}
	}
	return append(ps, playback.Profile{Container: family, Video: video, Audio: audio})
}

// limits reads VideoBitDepth and Height caps per video codec.
func (d *DeviceProfile) limits() []playback.Limit {
	var out []playback.Limit
	for _, cp := range d.CodecProfiles {
		if !strings.EqualFold(cp.Type, "Video") {
			continue
		}
		for _, codec := range codecList(cp.Codec, "") {
			l := playback.Limit{Codec: codec}
			for _, c := range cp.Conditions {
				n, err := strconv.Atoi(c.Value)
				if err != nil || !strings.EqualFold(c.Condition, "LessThanEqual") {
					continue
				}
				switch strings.ToLower(c.Property) {
				case "videobitdepth":
					l.MaxBitDepth = n
				case "height":
					l.MaxHeight = n
				}
			}
			if l.MaxBitDepth > 0 || l.MaxHeight > 0 {
				out = append(out, l)
			}
		}
	}
	return out
}
