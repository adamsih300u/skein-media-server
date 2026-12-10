package artwork

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"

	"golang.org/x/image/draw"
)

const (
	cardWide      = 1.5 // a picture at least this wide fills the card, cropped at the sides
	cardBlurWidth = 24  // the fill behind a poster is drawn this wide, then scaled up
	cardDim       = 140 // alpha of the black laid over the fill
)

// renderCard draws src on a 16:9 card. A wide picture is cropped to fill the
// card. A tall one, such as a poster, sits whole on a blurred, darkened copy
// of itself.
func renderCard(src image.Image, width int) ([]byte, error) {
	width = max(width, tileMinWidth)
	h := int(float64(width) * tileRatio)
	out := image.NewRGBA(image.Rect(0, 0, width, h))
	sb := src.Bounds()
	if float64(sb.Dx())/float64(sb.Dy()) >= cardWide {
		draw.CatmullRom.Scale(out, out.Bounds(), src, coverRect(sb, width, h), draw.Src, nil)
	} else {
		paintFill(out, src)
		pw := int(float64(h) * float64(sb.Dx()) / float64(sb.Dy()))
		x := (width - pw) / 2
		draw.CatmullRom.Scale(out, image.Rect(x, 0, x+pw, h), src, sb, draw.Over, nil)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: tileQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// coverRect is the centered part of b with the same shape as a w by h target.
func coverRect(b image.Rectangle, w, h int) image.Rectangle {
	cw, ch := b.Dx(), b.Dy()
	if cw*h > ch*w { // source is wider than the target: trim the sides
		cw = ch * w / h
	} else {
		ch = cw * h / w
	}
	x, y := b.Min.X+(b.Dx()-cw)/2, b.Min.Y+(b.Dy()-ch)/2
	return image.Rect(x, y, x+cw, y+ch)
}

// paintFill blurs src across dst and darkens it.
func paintFill(dst *image.RGBA, src image.Image) {
	b := dst.Bounds()
	sw := cardBlurWidth
	sh := max(sw*b.Dy()/b.Dx(), 1)
	small := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.CatmullRom.Scale(small, small.Bounds(), src, coverRect(src.Bounds(), sw, sh), draw.Src, nil)
	draw.BiLinear.Scale(dst, b, small, small.Bounds(), draw.Src, nil)
	draw.Draw(dst, b, image.NewUniform(color.NRGBA{A: cardDim}), image.Point{}, draw.Over)
}
