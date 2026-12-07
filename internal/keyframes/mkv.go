package keyframes

import "io"

// Matroska element ids.
const (
	idSegment   = 0x18538067
	idSeekHead  = 0x114D9B74
	idSeek      = 0x4DBB
	idSeekID    = 0x53AB
	idSeekPos   = 0x53AC
	idInfo      = 0x1549A966
	idScale     = 0x2AD7B1
	idTracks    = 0x1654AE6B
	idTrack     = 0xAE
	idTrackNum  = 0xD7
	idTrackType = 0x83
	idCluster   = 0x1F43B675
	idCues      = 0x1C53BB6B
	idCuePoint  = 0xBB
	idCueTime   = 0xB3
	idCuePos    = 0xB7
	idCueTrack  = 0xF7
)

const videoTrack = 1

// matroska reads the Cues entries of the first video track.
func matroska(r io.ReaderAt) ([]float64, error) {
	head, err := header(r, 0)
	if err != nil {
		return nil, err
	}
	seg, err := header(r, head.end)
	if err != nil || seg.id != idSegment {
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
		e, err := header(r, seg.start+at)
		if err != nil || e.id != idCues {
			return nil, ErrNoIndex
		}
		if found[idCues], err = body(r, e); err != nil {
			return nil, err
		}
	}
	return cueTimes(found[idCues], videoNumber(found[idTracks]), scaleOf(found[idInfo])), nil
}

// front loads the index elements that precede the first cluster of media.
func front(r io.ReaderAt, seg element) (map[uint32][]byte, error) {
	found := map[uint32][]byte{}
	for off := seg.start; off < seg.end; {
		e, err := header(r, off)
		if err != nil || e.id == idCluster {
			break
		}
		switch e.id {
		case idSeekHead, idInfo, idTracks, idCues:
			if found[e.id], err = body(r, e); err != nil {
				return nil, err
			}
		}
		off = e.end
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

// scaleOf is the length of one timestamp tick in seconds.
func scaleOf(info []byte) float64 {
	scale := uint64(1_000_000) // nanoseconds
	children(info, func(id uint32, v []byte) {
		if id == idScale {
			scale = uintOf(v)
		}
	})
	return float64(scale) / 1e9
}

func videoNumber(tracks []byte) (number uint64) {
	children(tracks, func(id uint32, track []byte) {
		var n, kind uint64
		children(track, func(id uint32, v []byte) {
			switch id {
			case idTrackNum:
				n = uintOf(v)
			case idTrackType:
				kind = uintOf(v)
			}
		})
		if id == idTrack && kind == videoTrack && number == 0 {
			number = n
		}
	})
	return number
}

func cueTimes(cues []byte, video uint64, scale float64) []float64 {
	var times []float64
	children(cues, func(id uint32, point []byte) {
		if id != idCuePoint {
			return
		}
		var at uint64
		isVideo := false
		children(point, func(id uint32, v []byte) {
			switch id {
			case idCueTime:
				at = uintOf(v)
			case idCuePos:
				children(v, func(id uint32, t []byte) {
					isVideo = isVideo || (id == idCueTrack && uintOf(t) == video)
				})
			}
		})
		if isVideo {
			times = append(times, float64(at)*scale)
		}
	})
	return times
}
