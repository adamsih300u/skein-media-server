package media

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ExternalBase is the first stream index given to subtitle files beside a
// video. Embedded streams keep the index ffprobe gave them; files count up
// from here in name order, so an index names the same file until the folder
// changes.
const ExternalBase = 1000

// maxSidecars bounds how many subtitle files one video offers.
const maxSidecars = 32

// sidecarCodecs maps a subtitle file extension to the codec name ffprobe
// would give the same text.
var sidecarCodecs = map[string]string{".srt": "subrip", ".vtt": "webvtt", ".ass": "ass", ".ssa": "ssa"}

// Sidecar is a subtitle file next to a video.
type Sidecar struct {
	Path   string
	Stream Stream
}

// parseSidecar reads a file name such as "Movie.en.forced.srt" for the video
// "Movie.mkv". The words between the two names say what the track is: a
// language, "forced", "default", or a label such as "SDH".
func parseSidecar(video, name string) (Stream, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	codec, ok := sidecarCodecs[ext]
	if !ok {
		return Stream{}, false
	}
	base := strings.TrimSuffix(filepath.Base(video), filepath.Ext(video))
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if len(stem) < len(base) || !strings.EqualFold(stem[:len(base)], base) {
		return Stream{}, false
	}
	rest := stem[len(base):]
	if rest != "" && rest[0] != '.' {
		return Stream{}, false // another video's file that starts with the same words
	}
	s := Stream{Type: Subtitle, Codec: codec}
	var label []string
	for _, w := range strings.Split(strings.Trim(rest, "."), ".") {
		switch lw := strings.ToLower(w); {
		case w == "":
		case lw == "forced":
			s.Forced = true
		case lw == "default":
			s.Default = true
		case s.Language == "" && (len(lw) == 2 || len(lw) == 3) && isLetters(lw) && lw != "sdh" && lw != "cc":
			s.Language = lw
		default:
			label = append(label, w)
		}
	}
	s.Title = strings.Join(label, " ")
	return s, true
}

func isLetters(s string) bool {
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

// FindSidecars lists the subtitle files beside a video, in name order, each
// with its external stream index. A folder that can't be read has none.
func FindSidecars(video string) []Sidecar {
	entries, err := os.ReadDir(filepath.Dir(video))
	if err != nil {
		return nil
	}
	var out []Sidecar
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if st, ok := parseSidecar(video, e.Name()); ok {
			out = append(out, Sidecar{Path: filepath.Join(filepath.Dir(video), e.Name()), Stream: st})
		}
	}
	slices.SortFunc(out, func(a, b Sidecar) int { return strings.Compare(a.Path, b.Path) })
	out = out[:min(len(out), maxSidecars)]
	for i := range out {
		out[i].Stream.Index = ExternalBase + i
	}
	return out
}

// WithSidecars is streams plus a stream for each subtitle file beside video.
func WithSidecars(streams Streams, video string) Streams {
	out := slices.Clone(streams)
	for _, sc := range FindSidecars(video) {
		out = append(out, sc.Stream)
	}
	return out
}
