package jellyfin

// MediaSourceInfo is one playable version of an item and how this client
// should get it. Clients choose between SupportsDirectPlay and
// TranscodingUrl from these flags.
type MediaSourceInfo struct {
	Protocol              string            `json:"Protocol"`
	ID                    string            `json:"Id"`
	Type                  string            `json:"Type"`
	Container             string            `json:"Container,omitempty"`
	Name                  string            `json:"Name"`
	IsRemote              bool              `json:"IsRemote"`
	RunTimeTicks          *int64            `json:"RunTimeTicks,omitempty"`
	Bitrate               *int64            `json:"Bitrate,omitempty"`
	SupportsTranscoding   bool              `json:"SupportsTranscoding"`
	SupportsDirectStream  bool              `json:"SupportsDirectStream"`
	SupportsDirectPlay    bool              `json:"SupportsDirectPlay"`
	SupportsProbing       bool              `json:"SupportsProbing"`
	IsInfiniteStream      bool              `json:"IsInfiniteStream"`
	RequiresOpening       bool              `json:"RequiresOpening"`
	RequiresClosing       bool              `json:"RequiresClosing"`
	RequiresLooping       bool              `json:"RequiresLooping"`
	ReadAtNativeFramerate bool              `json:"ReadAtNativeFramerate"`
	RequiredHTTPHeaders   map[string]string `json:"RequiredHttpHeaders"`
	MediaStreams          []MediaStream     `json:"MediaStreams"`
	MediaAttachments      []struct{}        `json:"MediaAttachments"`
	Formats               []string          `json:"Formats"`

	DefaultAudioStreamIndex    *int `json:"DefaultAudioStreamIndex,omitempty"`
	DefaultSubtitleStreamIndex *int `json:"DefaultSubtitleStreamIndex,omitempty"`

	TranscodingURL         string `json:"TranscodingUrl,omitempty"`
	TranscodingSubProtocol string `json:"TranscodingSubProtocol,omitempty"`
	TranscodingContainer   string `json:"TranscodingContainer,omitempty"`
}

// MediaStream is one video, audio or subtitle stream of a source. Index is
// the file's own stream index, which is what clients send back as
// AudioStreamIndex.
type MediaStream struct {
	Index        int      `json:"Index"`
	Type         string   `json:"Type"`
	Codec        string   `json:"Codec"`
	Profile      string   `json:"Profile,omitempty"`
	Language     string   `json:"Language,omitempty"`
	Title        string   `json:"Title,omitempty"`
	DisplayTitle string   `json:"DisplayTitle"`
	IsDefault    bool     `json:"IsDefault"`
	IsForced     bool     `json:"IsForced"`
	IsExternal   bool     `json:"IsExternal"`
	IsInterlaced bool     `json:"IsInterlaced"`
	BitRate      *int64   `json:"BitRate,omitempty"`
	BitDepth     *int     `json:"BitDepth,omitempty"`
	Channels     *int     `json:"Channels,omitempty"`
	SampleRate   *int     `json:"SampleRate,omitempty"`
	Width        *int     `json:"Width,omitempty"`
	Height       *int     `json:"Height,omitempty"`
	FrameRate    *float64 `json:"RealFrameRate,omitempty"`
	PixelFormat  string   `json:"PixelFormat,omitempty"`

	ColorTransfer          string `json:"ColorTransfer,omitempty"`
	IsTextSubtitleStream   bool   `json:"IsTextSubtitleStream"`
	SupportsExternalStream bool   `json:"SupportsExternalStream"`
	DeliveryMethod         string `json:"DeliveryMethod,omitempty"`
}

// PlaybackInfoResponse answers POST /Items/{id}/PlaybackInfo.
type PlaybackInfoResponse struct {
	MediaSources  []MediaSourceInfo `json:"MediaSources"`
	PlaySessionID string            `json:"PlaySessionId"`
	ErrorCode     string            `json:"ErrorCode,omitempty"` // "NotAllowed" when playback is refused
}
