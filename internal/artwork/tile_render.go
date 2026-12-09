package artwork

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

const (
	tileRatio    = 9.0 / 16.0
	fanTurn      = 5 * math.Pi / 180 // turn per step from the middle poster
	fanLift      = 0.02              // drop per step, as a share of the height
	fanOverlap   = 0.62              // distance between posters, as a share of a poster's width
	tallShare    = 0.74              // poster height as a share of the tile
	squareShare  = 0.70
	darkEnd      = 0.55 // the gradient ends at this share of the color
	tileQuality  = 88
	tileMinWidth = 120
)

func parseHex(s string) color.NRGBA {
	if len(s) != 7 || s[0] != '#' {
		return color.NRGBA{A: 255}
	}
	n, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return color.NRGBA{A: 255}
	}
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}
}

// paintGradient fills dst with the tile color, darkening toward the far corner.
func paintGradient(dst *image.NRGBA, c color.NRGBA) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			k := 1 - (1-darkEnd)*((float64(x)/w+float64(y)/h)/2)
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] =
				uint8(float64(c.R)*k), uint8(float64(c.G)*k), uint8(float64(c.B)*k), 255
		}
	}
}

// drawFan lays the posters in a fan: each turned a little more than the one
// before it, the middle one level, later ones over earlier ones.
func drawFan(dst *image.NRGBA, posters []image.Image, square bool) {
	n := len(posters)
	if n == 0 {
		return
	}
	W, H := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	share := tallShare
	if square {
		share = squareShare
	}
	h := H * share
	mid := float64(n-1) / 2
	avgW := 0.0
	for _, p := range posters {
		avgW += h * float64(p.Bounds().Dx()) / float64(p.Bounds().Dy())
	}
	step := fanOverlap * avgW / float64(n)
	for i, p := range posters {
		off := float64(i) - mid
		cx, cy := W/2+off*step, H/2+math.Abs(off)*fanLift*H
		place(dst, p, cx, cy+0.015*H, h, off*fanTurn, true)
		place(dst, p, cx, cy, h, off*fanTurn, false)
	}
}

// place draws src (or its shadow) centered on cx,cy, scaled to height h and
// turned by theta radians.
func place(dst *image.NRGBA, src image.Image, cx, cy, h, theta float64, shadow bool) {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	k := h / sh
	cos, sin := math.Cos(theta)*k, math.Sin(theta)*k
	m := f64.Aff3{
		cos, -sin, cx - cos*sw/2 + sin*sh/2,
		sin, cos, cy - sin*sw/2 - cos*sh/2,
	}
	var s image.Image = src
	if shadow {
		s = image.NewUniform(color.NRGBA{A: 110})
	}
	draw.CatmullRom.Transform(dst, m, s, sb, draw.Over, nil)
}

// renderTile draws the tile at the given width as a JPEG. Narrow tiles are
// drawn twice as large and scaled down, which smooths the turned edges.
func renderTile(spec TileSpec, width int, posters []image.Image) ([]byte, error) {
	width = max(width, tileMinWidth)
	ss := 1
	if width <= 640 {
		ss = 2
	}
	big := image.NewNRGBA(image.Rect(0, 0, width*ss, int(float64(width*ss)*tileRatio)))
	paintGradient(big, parseHex(spec.Color))
	drawFan(big, posters, spec.Square)
	out := image.NewRGBA(image.Rect(0, 0, width, int(float64(width)*tileRatio)))
	draw.CatmullRom.Scale(out, out.Bounds(), big, big.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: tileQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
