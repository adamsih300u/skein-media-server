package convert

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

// AudioMode says how a profile treats audio streams.
type AudioMode string

const (
	AudioCopy   AudioMode = "copy"   // keep every kept track as it is
	AudioEncode AudioMode = "encode" // re-encode tracks (ADR 0083)
)

// AudioCodec is a target audio codec.
type AudioCodec string

const (
	AAC  AudioCodec = "aac"
	AC3  AudioCodec = "ac3"
	EAC3 AudioCodec = "eac3"
	Opus AudioCodec = "opus"
)

// AudioSources are the source codecs a profile may list for re-encoding.
var AudioSources = []string{"truehd", "dts", "ac3", "eac3", "aac", "flac", "opus", "mp3", "vorbis"}

// Audio is what a profile does with audio tracks (ADR 0083).
type Audio struct {
	Mode  AudioMode  `json:"mode,omitempty"` // empty means copy
	Codec AudioCodec `json:"codec,omitempty"`
	// Channels caps the channel count: 0 keeps it, 2 is stereo, 6 is 5.1.
	Channels int `json:"channels,omitempty"`
	// KbpsPerChannel is the bitrate for each output channel, so a 5.1 track
	// gets three times a stereo track.
	KbpsPerChannel int `json:"kbpsPerChannel,omitempty"`
	// KeepOriginal writes the encoded track after the original.
	KeepOriginal bool `json:"keepOriginal,omitempty"`
	// Sources limits re-encoding to tracks in these codecs. Empty is any.
	Sources []string `json:"sources,omitempty"`
	// DropExtras drops commentary and description tracks.
	DropExtras bool `json:"dropExtras,omitempty"`
}

// Encodes is true when the profile re-encodes audio.
func (a Audio) Encodes() bool { return a.Mode == AudioEncode }

func (a Audio) validate() error {
	if a.Mode == AudioCopy || a.Mode == "" {
		return nil
	}
	if a.Mode != AudioEncode {
		return fmt.Errorf("unknown audio mode %q", a.Mode)
	}
	switch a.Codec {
	case AAC, AC3, EAC3, Opus:
	default:
		return errors.New("choose an audio codec to encode to")
	}
	if a.Channels != 0 && a.Channels != 2 && a.Channels != 6 {
		return errors.New("the channel limit is Keep, Stereo or 5.1")
	}
	if a.KbpsPerChannel < 16 || a.KbpsPerChannel > 256 {
		return errors.New("the audio bitrate is 16 to 256 kbps per channel")
	}
	for _, c := range a.Sources {
		if !slices.Contains(AudioSources, c) {
			return fmt.Errorf("unknown audio source codec %q", c)
		}
	}
	return nil
}

// encoder is the FFmpeg encoder that writes the codec.
func (a Audio) encoder() string {
	if a.Codec == Opus {
		return "libopus"
	}
	return string(a.Codec)
}

// outChannels is the channel count a track has after encoding.
func (a Audio) outChannels(s media.Stream) int {
	if a.Channels > 0 && (s.Channels == 0 || s.Channels > a.Channels) {
		return a.Channels
	}
	return s.Channels
}

// needs reports whether track s is re-encoded. A track already in the
// target codec within the channel limit is left alone. With KeepOriginal, a
// track that has an encoded twin is left alone too, so a second run adds
// nothing.
func (a Audio) needs(s media.Stream, all media.Streams) bool {
	if !a.Encodes() || s.Type != media.Audio {
		return false
	}
	if len(a.Sources) > 0 && !slices.Contains(a.Sources, s.Codec) {
		return false
	}
	if a.fits(s) {
		return false
	}
	return !(a.KeepOriginal && a.hasTwin(s, all))
}

// fits is true when s is already in the target codec within the limit.
func (a Audio) fits(s media.Stream) bool {
	return s.Codec == string(a.Codec) && (a.Channels == 0 || s.Channels <= a.Channels)
}

// hasTwin is true when another main track of the same language already fits.
func (a Audio) hasTwin(s media.Stream, all media.Streams) bool {
	for _, t := range all {
		if t.Index != s.Index && t.Type == media.Audio && t.IsMainAudio() && t.Language == s.Language && a.fits(t) {
			return true
		}
	}
	return false
}

// flags are the FFmpeg flags for output audio stream n, which is s encoded.
// twin marks a track written after its original: it is not the default.
func (a Audio) flags(n int, s media.Stream, twin bool) []string {
	i := strconv.Itoa(n)
	ch := a.outChannels(s)
	out := []string{"-c:a:" + i, a.encoder()}
	if ch > 0 {
		out = append(out, "-ac:a:"+i, strconv.Itoa(ch))
	}
	kbps := a.KbpsPerChannel * max(ch, 2)
	if a.Codec == AC3 {
		kbps = min(kbps, 640)
	}
	out = append(out, "-b:a:"+i, strconv.Itoa(kbps)+"k")
	if a.Codec == Opus && ch == 6 {
		out = append(out, "-filter:a:"+i, "aformat=channel_layouts=5.1")
	}
	if twin {
		out = append(out, "-disposition:a:"+i, "0")
	}
	return out
}

// Out is one stream of the output file.
type Out struct {
	Src    media.Stream
	Encode bool // an audio track written by the encoder
	Twin   bool // an encoded track written after its original
}

// Outputs lists the output streams in file order: every kept stream, with an
// audio track replaced by its encoded form or followed by it.
func Outputs(p Profile, streams media.Streams) []Out {
	kept := Kept(p, streams)
	var out []Out
	for _, s := range kept {
		if !p.Audio.needs(s, streams) {
			out = append(out, Out{Src: s})
			continue
		}
		if p.Audio.KeepOriginal {
			out = append(out, Out{Src: s})
		}
		out = append(out, Out{Src: s, Encode: true, Twin: p.Audio.KeepOriginal})
	}
	return out
}
