package matroska

import (
	"context"
	"slices"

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

// Codecs of the tracks Text can read.
const (
	SubRip = "S_TEXT/UTF8"
	ASS    = "S_TEXT/ASS"
	SSA    = "S_TEXT/SSA"
)

// Text reads a text track through the index, one block per line, so a large
// file costs a few small reads instead of being read from end to end. index
// is ffmpeg's stream index. Anything unexpected is ErrNoIndex, and the caller
// falls back to ffmpeg. The reader must allow concurrent reads.
func (f *File) Text(index int) (codec string, lines []Line, err error) {
	codec, cues, err := f.textCues(index)
	if err != nil {
		return "", nil, err
	}
	lines, err = f.lines(cues)
	return codec, lines, err
}

// HasText reports whether Text can read a track. It tries the first line only.
func (f *File) HasText(index int) bool {
	_, cues, err := f.textCues(index)
	if err != nil {
		return false
	}
	_, err = f.lines(cues[:1])
	return err == nil
}

// textCues is the index's entries for a text track, never empty.
func (f *File) textCues(index int) (codec string, cues []Cue, err error) {
	if index < 0 || index >= len(f.Tracks) {
		return "", nil, ErrNoIndex
	}
	t := f.Tracks[index]
	if t.Type != SubtitleTrack || t.Encoded || !slices.Contains([]string{SubRip, ASS, SSA}, t.Codec) {
		return "", nil, ErrNoIndex
	}
	for _, c := range f.Cues {
		if c.Track == t.Number {
			cues = append(cues, c)
		}
	}
	if len(cues) == 0 {
		return "", nil, ErrNoIndex
	}
	return t.Codec, cues, nil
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
