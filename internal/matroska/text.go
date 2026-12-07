package matroska

import (
	"context"
	"io"

	"golang.org/x/sync/errgroup"
)

// Line is one subtitle line as stored, with its times in seconds.
type Line struct {
	Start, End float64
	Text       string
}

// readers is how many lines are fetched at once: on network storage every
// read is a round trip, and a film has over a thousand lines.
const readers = 16

// SRT reads a SubRip track through the index, one block per line, so a large
// file costs a few small reads instead of being read from end to end. index
// is ffmpeg's stream index. Anything unexpected is ErrNoIndex, and the caller
// falls back to ffmpeg. r must allow concurrent reads.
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
	var cues []Cue
	for _, c := range f.Cues {
		if c.Track == t.Number {
			cues = append(cues, c)
		}
	}
	if len(cues) == 0 {
		return nil, ErrNoIndex
	}
	return f.lines(cues)
}

// lines reads the block behind each cue, in cue order.
func (f *File) lines(cues []Cue) ([]Line, error) {
	lines := make([]Line, len(cues))
	group, failed := errgroup.WithContext(context.Background())
	group.SetLimit(readers)
	for i, c := range cues {
		if failed.Err() != nil {
			break
		}
		group.Go(func() error {
			data, duration, err := f.Block(c)
			if err != nil {
				return err
			}
			if duration == 0 {
				return ErrNoIndex
			}
			lines[i] = Line{
				Start: float64(c.Time) * f.Scale,
				End:   float64(c.Time+duration) * f.Scale,
				Text:  string(data),
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return lines, nil
}
