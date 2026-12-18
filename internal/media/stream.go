package media

import "strings"

// StreamType is the kind of an elementary stream inside a media file.
type StreamType string

const (
	Video    StreamType = "video"
	Audio    StreamType = "audio"
	Subtitle StreamType = "subtitle"
)

// Stream describes one stream as probed by ffprobe. Stored as jsonb on the
// item, so field names here are the persisted format: add, never rename.
type Stream struct {
	Index      int        `json:"index"`
	Type       StreamType `json:"type"`
	Codec      string     `json:"codec"`
	Profile    string     `json:"profile,omitempty"`
	Language   string     `json:"language,omitempty"`
	Title      string     `json:"title,omitempty"`
	Default    bool       `json:"default,omitempty"`
	Forced     bool       `json:"forced,omitempty"`
	Width      int        `json:"width,omitempty"`
	Height     int        `json:"height,omitempty"`
	FrameRate  float64    `json:"frameRate,omitempty"`
	BitRate    int64      `json:"bitRate,omitempty"`
	Channels   int        `json:"channels,omitempty"`
	SampleRate int        `json:"sampleRate,omitempty"`
	PixFmt     string     `json:"pixFmt,omitempty"`
	BitDepth   int        `json:"bitDepth,omitempty"`
	ColorTrans string     `json:"colorTransfer,omitempty"`
	// FieldOrder is ffprobe's field_order: "progressive", or tt, bb, tb or bt
	// for interlaced video.
	FieldOrder  string `json:"fieldOrder,omitempty"`
	DolbyVision bool   `json:"dolbyVision,omitempty"`
}

// Depth is the video bit depth: the probed value, else read from the pixel
// format ("yuv420p10le" is 10-bit), else 8.
func (s Stream) Depth() int {
	if s.BitDepth > 0 {
		return s.BitDepth
	}
	f := strings.TrimSuffix(strings.TrimSuffix(s.PixFmt, "le"), "be")
	for _, d := range []struct {
		suffix string
		bits   int
	}{{"p10", 10}, {"p12", 12}, {"p14", 14}, {"p16", 16}} {
		if strings.HasSuffix(f, d.suffix) {
			return d.bits
		}
	}
	return 8
}

// PrimaryAudio is the audio stream a player starts with: the one flagged
// default, else the first.
func (s Streams) PrimaryAudio() (Stream, bool) {
	first, found := Stream{}, false
	for _, st := range s {
		if st.Type != Audio {
			continue
		}
		if st.Default {
			return st, true
		}
		if !found {
			first, found = st, true
		}
	}
	return first, found
}

// Streams is the ordered stream list of a file.
type Streams []Stream

// First returns the first stream of type t, if any.
func (s Streams) First(t StreamType) (Stream, bool) {
	for _, st := range s {
		if st.Type == t {
			return st, true
		}
	}
	return Stream{}, false
}
