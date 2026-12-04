package media

import "slices"

// textSubtitles are the subtitle codecs ffmpeg can turn into WebVTT. Bitmap
// formats (PGS, VobSub) need burning into the video, which is a later job.
var textSubtitles = []string{"subrip", "srt", "ass", "ssa", "mov_text", "webvtt", "text"}

// IsText reports whether s is a text subtitle stream a browser can show.
func (s Stream) IsText() bool {
	return s.Type == Subtitle && slices.Contains(textSubtitles, s.Codec)
}

// Of returns the streams of type t, in file order.
func (s Streams) Of(t StreamType) Streams {
	var out Streams
	for _, st := range s {
		if st.Type == t {
			out = append(out, st)
		}
	}
	return out
}

// Text returns the subtitle streams a browser can show.
func (s Streams) Text() Streams {
	return slices.DeleteFunc(s.Of(Subtitle), func(st Stream) bool { return !st.IsText() })
}

// ByIndex returns the stream of type t with the given file stream index.
func (s Streams) ByIndex(i int, t StreamType) (Stream, bool) {
	k := slices.IndexFunc(s, func(st Stream) bool { return st.Index == i && st.Type == t })
	if k < 0 {
		return Stream{}, false
	}
	return s[k], true
}
