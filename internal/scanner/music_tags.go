package scanner

import "strings"

// audioExts are the audio containers a music library picks up.
var audioExts = map[string]bool{
	".flac": true, ".mp3": true, ".m4a": true, ".aac": true, ".ogg": true,
	".oga": true, ".opus": true, ".wav": true, ".wv": true, ".ape": true, ".alac": true,
	".dsf": true, ".dff": true, ".wma": true, ".aiff": true, ".aif": true, ".mka": true,
}

// mergeTags folds container tags and audio-stream tags into one map. Ogg and
// Opus keep their comments on the stream, MP3 and FLAC on the container; the
// container wins when both say something.
func mergeTags(ff ffOutput) map[string]string {
	out := make(map[string]string, len(ff.Format.Tags))
	for k, v := range ff.Format.Tags {
		out[strings.ToLower(k)] = v
	}
	for _, s := range ff.Streams {
		if s.CodecType != "audio" {
			continue
		}
		for k, v := range s.Tags {
			if _, has := out[strings.ToLower(k)]; !has {
				out[strings.ToLower(k)] = v
			}
		}
	}
	return out
}
