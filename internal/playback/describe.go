package playback

import (
	"fmt"
	"strings"
)

// Plain-language descriptions of a plan, written here so every client shows
// the same words.

// Text says why one part of the file can't be taken as it is.
func (r Reason) Text() string {
	hlsCodec, inHLS := strings.CutSuffix(r.Value, " in HLS")
	limit, over := r.OverValue()
	switch {
	case over:
		return "streams away from home are limited to " + limit
	case inHLS:
		return fmt.Sprintf("%s %s can't go into HLS as it is", hlsCodec, r.Part)
	case r.Part == "container":
		if codec, container, ok := strings.Cut(r.Value, " in "); ok {
			return fmt.Sprintf("%s audio can't be stored in %s files", codec, container)
		}
		return fmt.Sprintf("this device can't play %s files", r.Value)
	case r.Part == "video" && r.Value == "none":
		return "the file has no video track"
	case r.Part == "video":
		return fmt.Sprintf("this device can't decode %s video", r.Value)
	case r.Part == "audio" && r.Value == languageFilter:
		return "the language filter is on for you"
	case r.Part == "audio" && r.Value == "another track":
		return "you picked a different audio track"
	case r.Part == "audio":
		return fmt.Sprintf("this device can't play %s audio", r.Value)
	}
	return fmt.Sprintf("%s: %s", r.Part, r.Value)
}

// languageFilter is the Reason value for audio that is muted in places.
const languageFilter = "language filter"

// Summary says how the file is delivered, and what is copied or converted.
func (p Plan) Summary() string {
	if p.Mode == Direct {
		return "direct play (file as is)"
	}
	head := string(p.Mode)
	if p.Video != None {
		head += " over HLS"
	}
	var parts []string
	for _, s := range []struct {
		name   string
		action Action
	}{{"video", p.Video}, {"audio", p.Audio}} {
		switch s.action {
		case Copy:
			parts = append(parts, s.name+" copied")
		case Encode:
			parts = append(parts, s.name+" converted")
		}
	}
	if len(parts) == 0 {
		return head
	}
	return head + ": " + strings.Join(parts, ", ")
}
