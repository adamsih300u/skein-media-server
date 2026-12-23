package subtitles

import (
	"os"

	"github.com/adamsih300u/skein/internal/matroska"
	"github.com/adamsih300u/skein/internal/media"
)

// indexed reads an embedded track through the file's index. It fails for
// anything but an indexed SubRip, ASS or SSA track in Matroska; ffmpeg handles
// the rest.
func indexed(path string, index int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m, err := matroska.Open(f)
	if err != nil {
		return nil, err
	}
	codec, lines, err := m.Text(index)
	if err != nil {
		return nil, err
	}
	if codec != matroska.SubRip {
		for i := range lines {
			lines[i].Text = assText(lines[i].Text)
		}
	}
	return webVTT(lines), nil
}

// unindexed is the tracks that indexed cannot read, found with a few small
// reads.
func unindexed(path string, text media.Streams) (media.Streams, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m, err := matroska.Open(f)
	if err != nil {
		return text, nil // not Matroska, or no index at all
	}
	var out media.Streams
	for _, t := range text {
		if !m.HasText(t.Index) {
			out = append(out, t)
		}
	}
	return out, nil
}
