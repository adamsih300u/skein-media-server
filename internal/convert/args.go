package convert

import (
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

// SoftwareEncoder is the FFmpeg encoder that runs on any CPU.
func SoftwareEncoder(c Codec) string {
	switch c {
	case H265:
		return "libx265"
	case AV1:
		return "libsvtav1"
	}
	return "libx264"
}

// Args returns the FFmpeg arguments that write out from in. enc is the
// encoder name (ignored for a copy profile) and crf the quality to encode at.
// Every stream is mapped by its index, so a dropped language never shifts
// the others, and a picture attached as cover art is copied, never encoded.
func Args(p Profile, in, out string, streams media.Streams, enc string, crf int) []string {
	a := []string{"-hide_banner", "-nostdin", "-y", "-i", in, "-map_metadata", "0", "-map_chapters", "0"}
	kept := Kept(p, streams)
	for _, s := range kept {
		a = append(a, "-map", "0:"+strconv.Itoa(s.Index))
	}
	a = append(a, "-c", "copy")
	var v, sub int
	for _, s := range kept {
		switch s.Type {
		case media.Video:
			if p.Encodes() && !isCover(s) {
				a = append(a, "-c:v:"+strconv.Itoa(v), enc)
			}
			v++
		case media.Subtitle:
			if s.Codec == "mov_text" {
				a = append(a, "-c:s:"+strconv.Itoa(sub), "srt")
			}
			sub++
		}
	}
	if p.Encodes() {
		a = append(a, "-crf", strconv.Itoa(crf))
		if enc == "libx264" || enc == "libx265" {
			a = append(a, "-preset", "medium")
		}
	}
	return append(a, "-f", "matroska", out)
}
