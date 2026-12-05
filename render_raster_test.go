package barcode

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
)

func TestMatrixPNGModuleBounds(t *testing.T) {
	m := Matrix{width: 2, height: 2, modules: []bool{true, false, false, true}}
	g, err := New2D(ModuleSize(3, 2), Padding(1), ForegroundCSS("#369"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := g.Render(m, PNGFormat)
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds() != image.Rect(0, 0, 8, 6) {
		t.Fatalf("bounds %v", im.Bounds())
	}
	for y := range 6 {
		for x := range 8 {
			want := color.NRGBA{R: 255, G: 255, B: 255}
			if image.Pt(x, y).In(image.Rect(1, 1, 4, 3)) || image.Pt(x, y).In(image.Rect(4, 3, 7, 5)) {
				want = color.NRGBA{R: 51, G: 102, B: 153, A: 255}
			}
			if got := color.NRGBAModel.Convert(im.At(x, y)); got != want {
				t.Fatalf("(%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestLogoIsCopiedAndRestrictedToPNG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	red := color.NRGBA{R: 255, A: 255}
	draw.Draw(src, src.Bounds(), image.NewUniform(red), image.Point{}, draw.Src)
	opt := Logo(src, .2)
	src.SetNRGBA(0, 0, color.NRGBA{})
	g, err := New2D(opt)
	if err != nil {
		t.Fatal(err)
	}
	typ, err := QR()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.SVG("TEST", typ); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("logo SVG: %v", err)
	}
	data, err := g.PNG("TEST", typ)
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := color.NRGBAModel.Convert(im.At(31, 31)); got != red {
		t.Fatalf("logo center = %v", got)
	}
	if _, err := New2D(LogoBytes([]byte("invalid"), .1)); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("invalid logo: %v", err)
	}
}
