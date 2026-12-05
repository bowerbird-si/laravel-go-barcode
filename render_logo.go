package barcode

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"math"
	"reflect"
)

// MaxLogoBytes is the largest accepted encoded logo.
const MaxLogoBytes = 16777216

// MaxLogoSide is the largest accepted logo dimension.
const MaxLogoSide = 4096

// MaxLogoPixels is the largest accepted logo area.
const MaxLogoPixels = 16777216

type barcodeLogo struct {
	pixels   *image.RGBA
	fraction float64
}

// Logo adds a copied, in-memory logo to matrix PNG output.
func Logo(src image.Image, fraction float64) Option2D {
	value, err := copyLogo(src, fraction)
	return matrixOption(func(o *renderOptions) error {
		if err != nil {
			return err
		}
		o.logo = value
		return nil
	})
}

// LogoBytes decodes and copies a PNG, JPEG or GIF logo for matrix PNG output.
func LogoBytes(data []byte, fraction float64) Option2D {
	if len(data) > MaxLogoBytes || !validSize(fraction, 1) {
		return Logo(nil, fraction)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !validLogoSize(cfg.Width, cfg.Height) || (format != "png" && format != "jpeg" && format != "gif") {
		return Logo(nil, fraction)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Logo(nil, fraction)
	}
	return Logo(src, fraction)
}

func validLogoSize(w, h int) bool {
	return w > 0 && h > 0 && w <= MaxLogoSide && h <= MaxLogoSide && int64(w)*int64(h) <= MaxLogoPixels
}
func copyLogo(src image.Image, fraction float64) (barcodeLogo, error) {
	if src == nil || !validSize(fraction, 1) {
		return barcodeLogo{}, ErrInvalidOption
	}
	value := reflect.ValueOf(src)
	switch value.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.Interface:
		if value.IsNil() {
			return barcodeLogo{}, ErrInvalidOption
		}
	}
	bounds := src.Bounds()
	if !validLogoSize(bounds.Dx(), bounds.Dy()) {
		return barcodeLogo{}, ErrInvalidOption
	}
	pixels := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(pixels, pixels.Bounds(), src, bounds.Min, draw.Src)
	return barcodeLogo{pixels, max(.05, min(fraction, .35))}, nil
}

func (l barcodeLogo) overlay(dst *image.NRGBA) {
	src := l.pixels
	canvas := dst.Bounds()
	cw, ch := canvas.Dx(), canvas.Dy()
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	w := max(1, int(math.Round(float64(cw)*l.fraction)))
	h := max(1, int(math.Round(float64(w)*float64(sh)/float64(sw))))
	margin := max(2, int(math.Round(float64(w)*.12)))
	margin = min(margin, (min(cw, ch)-1)/2)
	availableW, availableH := cw-2*margin, ch-2*margin
	if w > availableW || h > availableH {
		ratio := min(float64(availableW)/float64(w), float64(availableH)/float64(h))
		w = max(1, int(math.Round(float64(w)*ratio)))
		h = max(1, int(math.Round(float64(h)*ratio)))
	}
	bw, bh := w+2*margin, h+2*margin
	left, top := (cw-bw)/2, (ch-bh)/2
	box := image.Rect(left, top, left+bw, top+bh)
	draw.Draw(dst, box, image.NewUniform(color.White), image.Point{}, draw.Src)
	for y := range h {
		for x := range w {
			dst.SetNRGBA(box.Min.X+margin+x, box.Min.Y+margin+y, averageLogoPixel(src, x, y, w, h))
		}
	}
}

func averageLogoPixel(src *image.RGBA, x, y, w, h int) color.NRGBA {
	dx, dy := float64(src.Bounds().Dx())/float64(w), float64(src.Bounds().Dy())/float64(h)
	x0, x1 := float64(x)*dx, float64(x+1)*dx
	y0, y1 := float64(y)*dy, float64(y+1)*dy
	var red, green, blue, total float64
	for sy := int(y0); sy < min(int(math.Ceil(y1)), src.Bounds().Dy()); sy++ {
		wy := min(y1, float64(sy+1)) - max(y0, float64(sy))
		for sx := int(x0); sx < min(int(math.Ceil(x1)), src.Bounds().Dx()); sx++ {
			weight := wy * (min(x1, float64(sx+1)) - max(x0, float64(sx)))
			p := src.RGBAAt(sx, sy)
			red += weight * float64(int(p.R)+255-int(p.A))
			green += weight * float64(int(p.G)+255-int(p.A))
			blue += weight * float64(int(p.B)+255-int(p.A))
			total += weight
		}
	}
	return color.NRGBA{R: byte(math.Round(red / total)), G: byte(math.Round(green / total)), B: byte(math.Round(blue / total)), A: 255}
}
