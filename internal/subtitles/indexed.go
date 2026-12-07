package subtitles

import (
	"os"

	"github.com/adamsih300u/skein/internal/matroska"
)

// indexed reads an embedded track through the file's index. It fails for
// anything but an indexed SubRip track in Matroska; ffmpeg handles the rest.
func indexed(path string, index int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	lines, err := matroska.SRT(f, index)
	if err != nil {
		return nil, err
	}
	return webVTT(lines), nil
}
