package convert

import (
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

// Args returns the FFmpeg arguments that write out from in. enc is the video
// encoder (unused by a copy profile) and q the quality number it encodes at.
// Every stream is mapped by its index, so a dropped language never shifts
// the others, and a picture attached as cover art is copied, never encoded.
func Args(p Profile, in, out string, streams media.Streams, enc Encoder, q int) []string {
	a := []string{"-hide_banner", "-nostdin", "-y"}
	if p.Encodes() {
		a = append(a, enc.Pre...)
	}
	a = append(a, "-i", in, "-map_metadata", "0", "-map_chapters", "0")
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
				a = append(a, "-c:v:"+strconv.Itoa(v), enc.Name)
				a = append(a, enc.videoFlags(v, s)...)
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
		a = append(a, enc.Flag, strconv.Itoa(q))
		a = append(a, enc.Extra...)
	}
	return append(a, "-f", "matroska", out)
}
