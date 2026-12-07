package matroska

import "io"

// Element ids of the index.
const (
	idSegment  = 0x18538067
	idSeekHead = 0x114D9B74
	idSeek     = 0x4DBB
	idSeekID   = 0x53AB
	idSeekPos  = 0x53AC
	idInfo     = 0x1549A966
	idScale    = 0x2AD7B1
	idTracks   = 0x1654AE6B
	idCluster  = 0x1F43B675
	idCues     = 0x1C53BB6B
)

// File is an opened Matroska file's index.
type File struct {
	r       io.ReaderAt
	segment int64   // where positions in the index count from
	Scale   float64 // length of one timestamp tick in seconds
	Tracks  []Track // in file order, which is ffmpeg's stream order
	Cues    []Cue
}

// Open reads the headers and the Cues of the file behind r.
func Open(r io.ReaderAt) (*File, error) {
	head, err := Header(r, 0)
	if err != nil {
		return nil, err
	}
	seg, err := Header(r, head.End)
	if err != nil || seg.ID != idSegment {
		return nil, ErrNoIndex
	}
	found, err := front(r, seg)
	if err != nil {
		return nil, err
	}
	if found[idCues] == nil { // usually at the end, pointed to by SeekHead
		at := cuesPosition(found[idSeekHead])
		if at < 0 {
			return nil, ErrNoIndex
		}
		e, err := Header(r, seg.Start+at)
		if err != nil || e.ID != idCues {
			return nil, ErrNoIndex
		}
		if found[idCues], err = Body(r, e); err != nil {
			return nil, err
		}
	}
	return &File{r: r, segment: seg.Start, Scale: scaleOf(found[idInfo]),
		Tracks: tracks(found[idTracks]), Cues: cues(found[idCues])}, nil
}

// front loads the index elements that precede the first cluster of media.
func front(r io.ReaderAt, seg Element) (map[uint32][]byte, error) {
	found := map[uint32][]byte{}
	for off := seg.Start; off < seg.End; {
		e, err := Header(r, off)
		if err != nil || e.ID == idCluster {
			break
		}
		switch e.ID {
		case idSeekHead, idInfo, idTracks, idCues:
			if found[e.ID], err = Body(r, e); err != nil {
				return nil, err
			}
		}
		off = e.End
	}
	return found, nil
}

// cuesPosition is where SeekHead says Cues is, from the segment's data
// start, or -1.
func cuesPosition(seekHead []byte) int64 {
	at := int64(-1)
	children(seekHead, func(id uint32, seek []byte) {
		var target uint64
		pos := int64(-1)
		children(seek, func(id uint32, v []byte) {
			switch id {
			case idSeekID:
				target = uintOf(v)
			case idSeekPos:
				pos = int64(uintOf(v))
			}
		})
		if id == idSeek && target == idCues {
			at = pos
		}
	})
	return at
}

func scaleOf(info []byte) float64 {
	scale := uint64(1_000_000) // nanoseconds
	children(info, func(id uint32, v []byte) {
		if id == idScale {
			scale = uintOf(v)
		}
	})
	return float64(scale) / 1e9
}
