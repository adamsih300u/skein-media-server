package keyframes

import (
	"encoding/binary"
	"io"

	"github.com/adamsih300u/skein/internal/matroska"
)

// mp4 reads the sync samples of the first video track from moov.
func mp4(r io.ReaderAt) ([]float64, error) {
	var head [16]byte
	for off := int64(0); ; {
		if n, _ := r.ReadAt(head[:], off); n < 8 {
			return nil, ErrNoIndex
		}
		size, skip := int64(binary.BigEndian.Uint32(head[:4])), int64(8)
		if size == 1 {
			size, skip = int64(binary.BigEndian.Uint64(head[8:])), 16
		}
		if size < skip {
			return nil, ErrNoIndex
		}
		if string(head[4:8]) != "moov" {
			off += size
			continue
		}
		moov, err := matroska.Body(r, matroska.Element{Start: off + skip, End: off + size})
		if err != nil {
			return nil, err
		}
		for _, trak := range boxes(moov)["trak"] {
			if times := videoSync(trak); times != nil {
				return times, nil
			}
		}
		return nil, ErrNoIndex
	}
}

// boxes indexes the boxes directly inside b by type.
func boxes(b []byte) map[string][][]byte {
	out := map[string][][]byte{}
	for len(b) >= 8 {
		size := int(binary.BigEndian.Uint32(b))
		if size < 8 || size > len(b) {
			break
		}
		out[string(b[4:8])] = append(out[string(b[4:8])], b[8:size])
		b = b[size:]
	}
	return out
}

// path follows the first box of each type.
func path(b []byte, types ...string) []byte {
	for _, t := range types {
		found := boxes(b)[t]
		if len(found) == 0 {
			return nil
		}
		b = found[0]
	}
	return b
}

// table splits a full box into entries of the given number of words.
func table(b []byte, words int) (rows [][]uint32) {
	if len(b) < 8 {
		return nil
	}
	n := int(binary.BigEndian.Uint32(b[4:]))
	for i, at := 0, 8; i < n && at+words*4 <= len(b); i, at = i+1, at+words*4 {
		row := make([]uint32, words)
		for w := range row {
			row[w] = binary.BigEndian.Uint32(b[at+w*4:])
		}
		rows = append(rows, row)
	}
	return rows
}

// videoSync returns the presentation times of trak's keyframes, or nil when
// it is not a video track with a sync table.
func videoSync(trak []byte) []float64 {
	mdia := path(trak, "mdia")
	hdlr, mdhd := path(mdia, "hdlr"), path(mdia, "mdhd")
	if len(hdlr) < 12 || string(hdlr[8:12]) != "vide" || len(mdhd) < 24 {
		return nil
	}
	scale := binary.BigEndian.Uint32(mdhd[12:])
	if mdhd[0] == 1 {
		scale = binary.BigEndian.Uint32(mdhd[20:])
	}
	stbl := path(mdia, "minf", "stbl")
	sync := table(path(stbl, "stss"), 1)
	if scale == 0 || len(sync) == 0 {
		return nil
	}
	dts := runs{rows: table(path(stbl, "stts"), 2)}
	cts := runs{rows: table(path(stbl, "ctts"), 2)}
	shift := editStart(path(trak, "edts", "elst"))
	var times []float64
	var clock int64
	next := 0
	for sample := uint32(1); next < len(sync); sample++ {
		delta, ok := dts.next()
		if !ok {
			break
		}
		offset, _ := cts.next()
		if sample == sync[next][0] {
			times = append(times, float64(clock+int64(int32(offset))-shift)/float64(scale))
			next++
		}
		clock += int64(delta)
	}
	return times
}

// runs walks a (count, value) run-length table one sample at a time.
type runs struct {
	rows [][]uint32
	used uint32
}

func (r *runs) next() (uint32, bool) {
	for len(r.rows) > 0 && r.used >= r.rows[0][0] {
		r.rows, r.used = r.rows[1:], 0
	}
	if len(r.rows) == 0 {
		return 0, false
	}
	r.used++
	return r.rows[0][1], true
}

// editStart is the media time the first real edit begins at.
func editStart(elst []byte) int64 {
	if len(elst) < 8 {
		return 0
	}
	width := 12
	if elst[0] == 1 {
		width = 20
	}
	for at := 8; at+width <= len(elst); at += width {
		var media int64
		if elst[0] == 1 {
			media = int64(binary.BigEndian.Uint64(elst[at+8:]))
		} else {
			media = int64(int32(binary.BigEndian.Uint32(elst[at+4:])))
		}
		if media >= 0 {
			return media
		}
	}
	return 0
}
