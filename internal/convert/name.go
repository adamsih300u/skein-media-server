package convert

import (
	"path/filepath"
	"regexp"
	"strings"
)

// token finds a codec word between separators. Group 2 is the word.
var token = regexp.MustCompile(`(?i)(^|[ ._\-\[(])(x264|x265|h\.?264|h\.?265|avc|hevc|av1|xvid|divx)($|[ ._\-\])])`)

// group is a scene release's "-GROUP" suffix.
var group = regexp.MustCompile(`-[A-Za-z0-9]+$`)

type style int

const (
	styleName style = iota // AVC, HEVC
	styleX                 // x264, x265
	styleDot               // H.264, H.265
	styleH                 // H264, H265
)

func styleOf(word string) style {
	w := strings.ToLower(word)
	switch {
	case strings.HasPrefix(w, "x26"):
		return styleX
	case strings.HasPrefix(w, "h.26"):
		return styleDot
	case strings.HasPrefix(w, "h26"):
		return styleH
	}
	return styleName
}

// render writes codec c in style s. A hardware encode never uses the x
// style, because x264 and x265 name software encoders. The word keeps the
// case of the word it replaces.
func render(s style, c Codec, hardware bool, old string) string {
	if c == AV1 {
		return "AV1"
	}
	// x264 is lower case by custom, so only other styles keep a lower case word.
	lower := s != styleX && old == strings.ToLower(old)
	if s == styleX && hardware {
		s = styleDot
	}
	n := "264"
	if c == H265 {
		n = "265"
	}
	var w string
	switch s {
	case styleX:
		return "x" + n
	case styleDot:
		w = "H." + n
	case styleH:
		w = "H" + n
	default:
		w = "AVC"
		if c == H265 {
			w = "HEVC"
		}
	}
	if lower {
		return strings.ToLower(w)
	}
	return w
}

// bareWord is the codec word added to a name that has none.
func bareWord(c Codec) string {
	switch c {
	case H265:
		return "HEVC"
	case AV1:
		return "AV1"
	}
	return "AVC"
}

// OutputName returns the file name the converted file gets. name is the
// source's file name with its extension. A copy profile keeps the name and
// changes only the extension. An encoding profile swaps the codec word in the
// name, or adds one when the name has none.
func OutputName(name string, p Profile, hardware bool) string {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if !p.Encodes() {
		return stem + ".mkv"
	}
	if loc := token.FindAllStringSubmatchIndex(stem, -1); len(loc) > 0 {
		var b strings.Builder
		last := 0
		for _, m := range loc {
			word := stem[m[4]:m[5]]
			b.WriteString(stem[last:m[4]])
			b.WriteString(render(styleOf(word), p.Codec, hardware, word))
			last = m[5]
		}
		b.WriteString(stem[last:])
		return b.String() + ".mkv"
	}
	w := bareWord(p.Codec)
	if strings.Contains(stem, " ") {
		return stem + " - " + w + ".mkv"
	}
	if g := group.FindStringIndex(stem); g != nil {
		return stem[:g[0]] + "." + w + stem[g[0]:] + ".mkv"
	}
	return stem + "." + w + ".mkv"
}

// StemWithoutCodec is a file's name without its extension and codec words. A
// file and its conversion share it, whichever profile made the conversion.
func StemWithoutCodec(name string) string {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	var b strings.Builder
	last := 0
	for _, m := range token.FindAllStringSubmatchIndex(stem, -1) {
		b.WriteString(strings.TrimRight(stem[last:m[2]], " ._-"))
		last = m[5]
	}
	b.WriteString(stem[last:])
	return b.String()
}

// videoExt marks files that are never sidecars.
var videoExt = map[string]bool{".mkv": true, ".mp4": true, ".m4v": true, ".avi": true, ".mov": true, ".wmv": true, ".ts": true, ".m2ts": true, ".mpg": true, ".mpeg": true}

// Sidecars maps the files that share oldStem (subtitles, .nfo, artwork) to
// their names under newStem. entries are file names in the source's folder.
func Sidecars(oldStem, newStem string, entries []string) map[string]string {
	out := map[string]string{}
	for _, e := range entries {
		if videoExt[strings.ToLower(filepath.Ext(e))] || !strings.HasPrefix(e, oldStem+".") {
			continue
		}
		out[e] = newStem + e[len(oldStem):]
	}
	return out
}
