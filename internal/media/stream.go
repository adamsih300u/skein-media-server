package media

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
