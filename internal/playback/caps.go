// Package playback decides how a file reaches a client: straight from disk
// (direct play), repackaged (remux) or re-encoded (transcode). Every API
// feeds it the same Caps and gets the same answer, so a browser and a TV
// app can't be treated differently by accident.
//
// Codec and container names are ffprobe's ("h264", "hevc", "aac", "ac3"),
// lower-case.
package playback

import "github.com/adamsih300u/skein/internal/media"

// Mode is how a file is delivered.
type Mode string

const (
	Direct    Mode = "direct"    // the file as it is
	Remux     Mode = "remux"     // same video, new container (and maybe new audio)
	Transcode Mode = "transcode" // video re-encoded
)

// Profile is a container a client plays directly, with the codecs it plays
// inside that container.
type Profile struct {
	Container string
	Video     []string
	Audio     []string
}

// Limit caps what a client can decode for one video codec. Zero means no cap.
type Limit struct {
	Codec       string
	MaxBitDepth int
	MaxHeight   int
}

// Caps is what a client says it can play.
type Caps struct {
	Profiles []Profile
	Limits   []Limit
	// Segments is the HLS segment container the client plays with sound.
	// Empty means FMP4.
	Segments Segments
}

// Reason says why direct play wasn't possible: which part of the file
// ("container", "video" or "audio") the client can't take, and its value.
type Reason struct {
	Part  string
	Value string
}

// Source is the file being played.
type Source struct {
	Container string // file extension as the scanner stores it
	Streams   media.Streams
	// AudioPick is the stream index of the audio the viewer chose; 0 means
	// the file's default track.
	AudioPick int
	BitRate   int64 // the whole file's bits per second, 0 if unknown
	// MaxBitRate is the viewer's limit in bits per second, 0 for none.
	MaxBitRate int64
	// AudioFilter is an ffmpeg filter every audio track must pass through, such
	// as the language filter's mutes. It forces the audio to be converted.
	AudioFilter string
}

// Action is what happens to one stream on its way to the client.
type Action string

const (
	Copy   Action = "copy"   // passed through untouched
	Encode Action = "encode" // converted
	None   Action = "none"   // nothing to deliver (no such stream)
)

// Plan is the decision. Video and Audio are judged independently: a stream is
// copied unless it alone can't be played. Mode is derived from them.
type Plan struct {
	Mode      Mode
	Container string // container family of the source ("mp4", "matroska", ...)
	AudioIdx  int    // stream index of the audio a player starts with, -1 for none
	Video     Action
	Audio     Action
	Reasons   []Reason
	// Target is the codec an audio-only Encode ends as (see DecideAudio).
	Target string
	// MaxBitRate bounds encoded output, 0 for no bound.
	MaxBitRate int64
	// AudioFilter is applied to encoded audio (see Source.AudioFilter).
	AudioFilter string
	// Segments is the HLS container the pieces are cut into. Empty means FMP4.
	Segments Segments
}
