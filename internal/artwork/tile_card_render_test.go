package artwork

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"testing"
)

func flatImage(w, h int, c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func decodeJPEG(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestRenderCardWideFillsTheCard(t *testing.T) {
	b, err := renderCard(flatImage(1600, 900, color.NRGBA{B: 255, A: 255}), 640)
	if err != nil {
		t.Fatal(err)
	}
	img := decodeJPEG(t, b)
	if got := img.Bounds().Size(); got != image.Pt(640, 360) {
		t.Fatalf("size = %v, want 640x360", got)
	}
	for _, p := range []image.Point{{4, 4}, {320, 180}, {635, 355}} {
		if _, _, bl, _ := img.At(p.X, p.Y).RGBA(); bl>>8 < 200 {
			t.Errorf("pixel %v is not blue", p)
		}
	}
}

func TestRenderCardPosterSitsOnADarkFill(t *testing.T) {
	b, err := renderCard(flatImage(200, 300, color.NRGBA{R: 255, A: 255}), 640)
	if err != nil {
		t.Fatal(err)
	}
	img := decodeJPEG(t, b)
	if got := img.Bounds().Size(); got != image.Pt(640, 360) {
		t.Fatalf("size = %v, want 640x360", got)
	}
	cr, _, _, _ := img.At(320, 180).RGBA()
	er, _, _, _ := img.At(5, 180).RGBA()
	if cr>>8 < 230 {
		t.Errorf("poster center is not full red: %d", cr>>8)
	}
	if er>>8 > 150 || er>>8 < 40 {
		t.Errorf("fill at the edge should be dim red, got %d", er>>8)
	}
}

func TestCoverRectKeepsTheShape(t *testing.T) {
	got := coverRect(image.Rect(0, 0, 2000, 1000), 16, 9)
	if got.Dy() != 1000 || got.Dx() != 1777 {
		t.Errorf("wide source: got %v", got)
	}
	got = coverRect(image.Rect(0, 0, 1000, 1500), 16, 9)
	if got.Dx() != 1000 || got.Dy() != 562 {
		t.Errorf("tall source: got %v", got)
	}
}
