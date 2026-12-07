package keyframes

import (
	"encoding/binary"
	"io"
)

// maxElement bounds an element read into memory.
const maxElement = 64 << 20

// element is one EBML element: its id and where its data lies in the file.
type element struct {
	id         uint32
	start, end int64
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

// header reads the element that starts at off.
func header(r io.ReaderAt, off int64) (element, error) {
	var b [12]byte
	n, err := r.ReadAt(b[:], off)
	if n == 0 {
		return element{}, err
	}
	id, a := vint(b[:n], true)
	if a == 0 || a > 4 {
		return element{}, ErrNoIndex
	}
	size, c := vint(b[a:n], false)
	if c == 0 {
		return element{}, ErrNoIndex
	}
	start := off + int64(a+c)
	end := start + int64(size)
	if size == 1<<(7*c)-1 { // unknown size: runs to the end of its parent
		end = 1<<62 - 1
	}
	return element{id: uint32(id), start: start, end: end}, nil
}

// body loads an element's data.
func body(r io.ReaderAt, e element) ([]byte, error) {
	if e.end < e.start || e.end-e.start > maxElement {
		return nil, ErrNoIndex
	}
	b := make([]byte, e.end-e.start)
	_, err := r.ReadAt(b, e.start)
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
