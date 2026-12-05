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

func TestTypedNilLogo(t *testing.T) {
	var logo *image.NRGBA
	if _, err := New2D(Logo(logo, .2)); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("typed nil: %v", err)
	}
}

func TestRetailJPEGMinimumLabelHeight(t *testing.T) {
	for _, h := range []float64{14, 21, 22} {
		g, err := New1D(Height(h), ShowCode(true))
		if err != nil {
			t.Fatal(err)
		}
		bars, err := g.Encode("042100005264", UPCA)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := g.vectorLayout(bars, JPEGFormat)
		if h < 22 {
			if !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("height %v: %v", h, err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, rect := range layout.rects {
			if rect.h < 1 {
				t.Fatalf("height %v lost a bar: %+v", h, rect)
			}
		}
		if _, err := g.Render(bars, JPEGFormat); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRasterLabelsPaintEveryGroup(t *testing.T) {
	for typ, code := range map[Type1D]string{C39: "ALPHA-42", EAN8: "96385074", EAN13: "5901234123457", UPCA: "042100005264", UPCE: "123450"} {
		t.Run(typ.String(), func(t *testing.T) {
			g, err := New1D(Height(50), ShowCode(true))
			if err != nil {
				t.Fatal(err)
			}
			b, err := g.Encode(code, typ)
			if err != nil {
				t.Fatal(err)
			}
			layout, err := g.vectorLayout(b, PNGFormat)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := g.Render(b, PNGFormat)
			if err != nil {
				t.Fatal(err)
			}
			with, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			labels := layout.labels
			layout.labels = nil
			raw, err = layout.raster(g.options, PNGFormat, true)
			if err != nil {
				t.Fatal(err)
			}
			without, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			for _, label := range labels {
				changed := 0
				for y := with.Bounds().Dy() - 13; y < with.Bounds().Dy(); y++ {
					for x := int(label.x); x < min(with.Bounds().Dx(), int(label.x+label.w)); x++ {
						if with.At(x, y) != without.At(x, y) {
							changed++
						}
					}
				}
				if changed == 0 {
					t.Fatalf("missing label group %q", label.text)
				}
			}
		})
	}
}
