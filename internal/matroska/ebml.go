// Package matroska reads the parts of a Matroska file Skein needs without
// reading the whole file: the index at its ends and single blocks.
package matroska

import (
	"encoding/binary"
	"errors"
	"io"
)

// ErrNoIndex means the file carries no usable index.
var ErrNoIndex = errors.New("matroska: no usable index")

// MaxElement bounds an element read into memory.
const MaxElement = 64 << 20

// Element is one EBML element: its id and where its data lies in the file.
type Element struct {
	ID         uint32
	Start, End int64
}

// vint decodes an EBML variable-length integer. Ids keep their marker bit.
func vint(b []byte, keepMarker bool) (value uint64, n int) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0
	}
	n = 1
	for mask := byte(0x80); b[0]&mask == 0; mask >>= 1 {
		n++
	}
	if len(b) < n {
		return 0, 0
	}
	value = uint64(b[0])
	if !keepMarker {
		value &= uint64(0xFF >> n)
	}
	for _, c := range b[1:n] {
		value = value<<8 | uint64(c)
	}
	return value, n
}

// Header reads the element that starts at off.
func Header(r io.ReaderAt, off int64) (Element, error) {
	var b [12]byte
	n, err := r.ReadAt(b[:], off)
	if n == 0 {
		return Element{}, err
	}
	id, a := vint(b[:n], true)
	if a == 0 || a > 4 {
		return Element{}, ErrNoIndex
	}
	size, c := vint(b[a:n], false)
	if c == 0 {
		return Element{}, ErrNoIndex
	}
	start := off + int64(a+c)
	end := start + int64(size)
	if size == 1<<(7*c)-1 { // unknown size: runs to the end of its parent
		end = 1<<62 - 1
	}
	return Element{ID: uint32(id), Start: start, End: end}, nil
}

// Body loads an element's data.
func Body(r io.ReaderAt, e Element) ([]byte, error) {
	if e.End < e.Start || e.End-e.Start > MaxElement {
		return nil, ErrNoIndex
	}
	b := make([]byte, e.End-e.Start)
	_, err := r.ReadAt(b, e.Start)
	return b, err
}

// children calls fn for each element inside an in-memory element body.
func children(b []byte, fn func(id uint32, data []byte)) {
	for len(b) > 0 {
		id, a := vint(b, true)
		if a == 0 {
			return
		}
		size, c := vint(b[a:], false)
		if c == 0 || size > uint64(len(b)-a-c) {
			return
		}
		fn(uint32(id), b[a+c:a+c+int(size)])
		b = b[a+c+int(size):]
	}
}

func uintOf(b []byte) uint64 {
	if len(b) > 8 {
		return 0
	}
	var full [8]byte
	copy(full[8-len(b):], b)
	return binary.BigEndian.Uint64(full[:])
}
