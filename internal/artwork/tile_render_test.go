package artwork

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func solid(w, h int, c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
	}
	return img
}

func TestRenderTileIsSixteenByNine(t *testing.T) {
	spec := TileSpec{Color: "#2f4b7c"}
	data, err := renderTile(spec, 480, []image.Image{solid(200, 300, color.NRGBA{R: 255}), solid(200, 300, color.NRGBA{G: 255})})
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 480 || b.Dy() != 270 {
		t.Fatalf("size = %v", b)
	}
	// The middle holds a poster, the corner only the background.
	r, g, _, _ := img.At(240, 135).RGBA()
	if r>>8 < 150 && g>>8 < 150 {
		t.Fatalf("middle shows no poster: r=%d g=%d", r>>8, g>>8)
	}
}

func TestRenderTileWithNoPostersIsBackground(t *testing.T) {
	data, err := renderTile(TileSpec{Color: "#b3202a"}, 240, nil)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := jpeg.Decode(bytes.NewReader(data))
	r, g, _, _ := img.At(10, 10).RGBA()
	if r>>8 < 120 || g>>8 > 80 {
		t.Fatalf("corner not red: r=%d g=%d", r>>8, g>>8)
	}
}

func TestTileTagChangesWithSpec(t *testing.T) {
	a := TileSpec{Color: "#111111"}
	b := TileSpec{Color: "#222222"}
	if a.Tag() == b.Tag() || a.Tag() != a.Tag() || !tagPattern.MatchString(a.Tag()) {
		t.Fatal("tag should be stable, distinct and match the pattern")
	}
}
