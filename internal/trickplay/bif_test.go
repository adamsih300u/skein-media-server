package trickplay_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"os"
	"testing"

	"github.com/adamsih300u/skein/internal/trickplay"
)

func TestEncodeBIFIndexesEveryFrame(t *testing.T) {
	b := trickplay.EncodeBIF([][]byte{[]byte("aa"), []byte("bbb")}, 10000)
	le := binary.LittleEndian
	if b[1] != 'B' || le.Uint32(b[12:]) != 2 || le.Uint32(b[16:]) != 10000 {
		t.Fatalf("bad header % x", b[:20])
	}
	idx := 64
	if le.Uint32(b[idx+8:]) != 1 || le.Uint32(b[idx+16:]) != 0xFFFFFFFF {
		t.Fatal("bad index")
	}
	start, end := le.Uint32(b[idx+12:]), le.Uint32(b[idx+20:])
	if string(b[start:end]) != "bbb" || int(end) != len(b) {
		t.Fatalf("frame 1 is %q", b[start:end])
	}
}

func TestBIFCutsFramesFromSheets(t *testing.T) {
	ctx := context.Background()
	svc, w, _, id, _ := setup(t)
	svc.CacheDir = t.TempDir()
	if _, err := svc.BIF(ctx, id); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("before the cut: %v", err)
	}
	if !w.Next(ctx) {
		t.Fatal("the job did not run")
	}
	b, err := svc.BIF(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(b[12:]); got != 151 {
		t.Fatalf("frames = %d", got)
	}
	start := binary.LittleEndian.Uint32(b[64+4:])
	end := binary.LittleEndian.Uint32(b[64+12:])
	img, err := jpeg.Decode(bytes.NewReader(b[start:end]))
	if err != nil || img.Bounds().Dx() != 32 || img.Bounds().Dy() != 18 {
		t.Fatalf("frame: %v %v", err, img)
	}
	again, err := svc.BIF(ctx, id)
	if err != nil || !bytes.Equal(again, b) {
		t.Fatalf("the cached file differs: %v", err)
	}
}
