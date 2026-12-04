package artwork

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"

	"golang.org/x/image/draw"
)

// maxSide caps requested sizes so a client can't ask for giant variants.
const maxSide = 4096

// fit returns w×h scaled down to fit maxW×maxH (0 = unbounded), never up.
func fit(w, h, maxW, maxH int) (int, int) {
	scale := 1.0
	if maxW > 0 && w > maxW {
		scale = float64(maxW) / float64(w)
	}
	if maxH > 0 && h > maxH {
		scale = min(scale, float64(maxH)/float64(h))
	}
	return max(1, int(float64(w)*scale+0.5)), max(1, int(float64(h)*scale+0.5))
}

// resize decodes src, scales it to fit maxW×maxH and writes dst as PNG
// (keeping alpha) or JPEG. It reports false when no downscale was needed,
// in which case nothing is written and the original should be served.
func resize(src, dst string, maxW, maxH, quality int, asPNG bool) (bool, error) {
	f, err := os.Open(src)
	if err != nil {
		return false, err
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return false, err
	}
	b := img.Bounds()
	w, h := fit(b.Dx(), b.Dy(), maxW, maxH)
	if w == b.Dx() && h == b.Dy() {
		return false, nil
	}
	var buf bytes.Buffer
	if asPNG {
		out := image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, out)
	} else {
		out := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
		err = jpeg.Encode(&buf, out, &jpeg.Options{Quality: quality})
	}
	if err != nil {
		return false, err
	}
	return true, writeAtomic(dst, buf.Bytes())
}
