// Package keyframes lists where a video can be cut without re-encoding.
// Matroska and MP4 carry an index, which is read directly; anything else is
// scanned packet by packet with ffprobe.
package keyframes

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"slices"
)

// ErrNoIndex means the file carries no usable keyframe index.
var ErrNoIndex = errors.New("keyframes: no index")

// Read returns the keyframe times of path's video in seconds, ascending.
// ffprobe is the binary used when the container index is missing.
func Read(ctx context.Context, path, ffprobe string) ([]float64, error) {
	times, err := fromIndex(path)
	if err != nil || len(times) < 2 {
		times, err = fromPackets(ctx, path, ffprobe)
	}
	if err != nil {
		return nil, err
	}
	slices.Sort(times)
	return slices.Compact(times), nil
}

func fromIndex(path string) ([]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 8)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil, err
	}
	switch {
	case bytes.HasPrefix(head, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return matroska(f)
	case string(head[4:8]) == "ftyp":
		return mp4(f)
	}
	return nil, ErrNoIndex
}
