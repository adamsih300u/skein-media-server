package matroska

import "io"

// Line is one subtitle line as stored, with its times in seconds.
type Line struct {
	Start, End float64
	Text       string
}

// SRT reads a SubRip track through the index, one block per line, so a large
// file costs a few small reads instead of being read from end to end. index
// is ffmpeg's stream index. Anything unexpected is ErrNoIndex, and the caller
// falls back to ffmpeg.
func SRT(r io.ReaderAt, index int) ([]Line, error) {
	f, err := Open(r)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(f.Tracks) {
		return nil, ErrNoIndex
	}
	t := f.Tracks[index]
	if t.Type != SubtitleTrack || t.Codec != "S_TEXT/UTF8" || t.Encoded {
		return nil, ErrNoIndex
	}
	var lines []Line
	for _, c := range f.Cues {
		if c.Track != t.Number {
			continue
		}
		data, duration, err := f.Block(c)
		if err != nil {
			return nil, err
		}
		if duration == 0 {
			return nil, ErrNoIndex
		}
		lines = append(lines, Line{
			Start: float64(c.Time) * f.Scale,
			End:   float64(c.Time+duration) * f.Scale,
			Text:  string(data),
		})
	}
	if len(lines) == 0 {
		return nil, ErrNoIndex
	}
	return lines, nil
}
