package transcode

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
)

// join writes pieces as one segment at dst and removes them. For fMP4 (box)
// the per-piece styp and sidx boxes are dropped after the first piece, since
// they would describe only part of the segment. MPEG-TS pieces join as bytes.
func join(dst string, pieces []string, box bool) (size int64, err error) {
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = os.Rename(tmp, filepath.Clean(dst))
		}
	}()
	for i, p := range pieces {
		n, err := appendPiece(out, p, box && i > 0)
		if err != nil {
			return size, err
		}
		size += n
		_ = os.Remove(p)
	}
	return size, nil
}

func appendPiece(out io.Writer, path string, trim bool) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if trim {
		var head [8]byte
		for {
			if _, err := io.ReadFull(f, head[:]); err != nil {
				return 0, err
			}
			kind := string(head[4:])
			next := int64(binary.BigEndian.Uint32(head[:4])) - 8
			if (kind != "styp" && kind != "sidx") || next < 0 {
				if _, err := f.Seek(-8, io.SeekCurrent); err != nil {
					return 0, err
				}
				break
			}
			if _, err := f.Seek(next, io.SeekCurrent); err != nil {
				return 0, err
			}
		}
	}
	return io.Copy(out, f)
}
