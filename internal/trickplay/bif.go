package trickplay

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// bifMagic starts every BIF file.
var bifMagic = []byte{0x89, 'B', 'I', 'F', 0x0D, 0x0A, 0x1A, 0x0A}

const (
	bifHeader  = 64
	bifQuality = 70
)

// EncodeBIF packs JPEG frames into a BIF file. Frame n shows at n * stepMs.
func EncodeBIF(frames [][]byte, stepMs int) []byte {
	var out bytes.Buffer
	out.Write(bifMagic)
	le := binary.LittleEndian
	for _, v := range []uint32{0, uint32(len(frames)), uint32(stepMs)} {
		binary.Write(&out, le, v)
	}
	out.Write(make([]byte, bifHeader-out.Len()))
	offset := uint32(bifHeader + 8*(len(frames)+1))
	for i, f := range frames {
		binary.Write(&out, le, uint32(i))
		binary.Write(&out, le, offset)
		offset += uint32(len(f))
	}
	binary.Write(&out, le, uint32(0xFFFFFFFF))
	binary.Write(&out, le, offset)
	for _, f := range frames {
		out.Write(f)
	}
	return out.Bytes()
}

// BIF returns the title's preview as a BIF file, or os.ErrNotExist when the
// title has no sheets. It keeps the file in the cache directory.
func (s *Service) BIF(ctx context.Context, id uuid.UUID) ([]byte, error) {
	info, ok, err := s.ForItem(ctx, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, os.ErrNotExist
	}
	first, err := s.SheetPath(id, 0)
	if err != nil {
		return nil, err
	}
	cached := s.bifPath(id)
	if cached != "" && newer(cached, first) {
		if b, err := os.ReadFile(cached); err == nil {
			return b, nil
		}
	}
	frames, err := s.cutFrames(id, info)
	if err != nil {
		return nil, err
	}
	b := EncodeBIF(frames, info.IntervalMs)
	if cached != "" {
		if os.MkdirAll(filepath.Dir(cached), 0o755) == nil {
			os.WriteFile(cached, b, 0o644) // a failed write only costs a rebuild
		}
	}
	return b, nil
}

func (s *Service) bifPath(id uuid.UUID) string {
	if s.CacheDir == "" {
		return ""
	}
	return filepath.Join(s.CacheDir, "trickplay-bif", id.String()+".bif")
}

// newer reports whether a was written after b.
func newer(a, b string) bool {
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	return err == nil && sa.ModTime().After(sb.ModTime())
}

// cutFrames crops every frame out of the sheets and encodes it as a JPEG.
func (s *Service) cutFrames(id uuid.UUID, info Info) ([][]byte, error) {
	per := info.Columns * info.Rows
	frames := make([][]byte, 0, info.Frames)
	for n := 0; n < info.Frames; n++ {
		if n%per != 0 {
			continue
		}
		sheet, err := s.readSheet(id, n/per)
		if err != nil {
			return nil, err
		}
		for k := n; k < n+per && k < info.Frames; k++ {
			j, err := cropFrame(sheet, info, k%per)
			if err != nil {
				return nil, err
			}
			frames = append(frames, j)
		}
	}
	return frames, nil
}

func (s *Service) readSheet(id uuid.UUID, n int) (image.Image, error) {
	p, err := s.SheetPath(id, n)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return jpeg.Decode(f)
}

// cropFrame cuts frame k of a sheet and encodes it.
func cropFrame(sheet image.Image, info Info, k int) ([]byte, error) {
	x, y := (k%info.Columns)*info.Width, (k/info.Columns)*info.Height
	r := image.Rect(x, y, x+info.Width, y+info.Height)
	sub, ok := sheet.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return nil, fmt.Errorf("trickplay: sheet type %T cannot be cropped", sheet)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, sub.SubImage(r), &jpeg.Options{Quality: bifQuality}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
