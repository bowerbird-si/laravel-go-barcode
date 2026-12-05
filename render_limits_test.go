package barcode

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestMarkupEscaping(t *testing.T) {
	code := `<B>&"'`
	g, err := New1D(ShowCode(true), InlineSVG(true))
	if err != nil {
		t.Fatal(err)
	}
	svg, err := g.SVG(code, C128B)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), `&lt;B&gt;&amp;"'`) || strings.Contains(string(svg), "<B>") {
		t.Fatalf("unescaped SVG label: %.140q", svg)
	}
	html, err := g.HTML(code, C128B)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "&lt;B&gt;&amp;&quot;&#039;") || strings.Contains(string(html), "<B>") {
		t.Fatalf("unescaped HTML label: %.140q", html)
	}
	if _, err := New1D(ForegroundCSS(`red;" onclick="alert(1)`)); !errors.Is(err, ErrInvalidOption) {
		t.Fatal(err)
	}
}

func TestRenderingLimits(t *testing.T) {
	for _, opt := range []Option1D{nil, Height(math.NaN()), BarWidth(math.Inf(1)), BarWidth(MaxModule + 1), FontSize(0), Padding(-1)} {
		if _, err := New1D(opt); !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("expected invalid option, got %v", err)
		}
	}
	g, err := New1D(Padding(MaxSide))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.PNG("CODE", C39); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	p, err := New2D(ModuleSize(500, 500))
	if err != nil {
		t.Fatal(err)
	}
	typ, err := QR()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.PNG("CODE", typ); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	if _, err := p.Encode(strings.Repeat("x", MaxInputBytes+1), typ); !errors.Is(err, ErrDataTooLong) {
		t.Fatal(err)
	}
}

func TestFourStateSVGLabelHeight(t *testing.T) {
	for typ, code := range map[Type1D]string{IMB: "01234567094987654321", RMS4CC: "AB12", KIX: "1234AB"} {
		t.Run(typ.String(), func(t *testing.T) {
			if _, err := (Generator1D{}).SVG(code, typ); !errors.Is(err, ErrInvalidOption) {
				t.Fatalf("default SVG: %v", err)
			}
			for _, opt := range []Option1D{ShowCode(false), Height(42)} {
				g, err := New1D(opt)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := g.SVG(code, typ); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func FuzzLinearRender(f *testing.F) {
	f.Add("AB12", int(RMS4CC), uint8(SVGFormat), 42.0, 2.0, true)
	f.Add("HELLO", int(C39), uint8(PNGFormat), 30.0, 2.0, false)
	f.Add("9638507", int(EAN8), uint8(HTMLFormat), 45.0, 1.25, true)
	f.Fuzz(func(t *testing.T, code string, typeID int, format uint8, h, w float64, show bool) {
		if len(code) > 128 {
			return
		}
		// Keep the fuzz case cheap even when the mutated options are valid.
		if w > 16 || h > 96 {
			return
		}
		g, err := New1D(Height(h), BarWidth(w), ShowCode(show))
		if errors.Is(err, ErrInvalidOption) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		_, err = g.Generate(code, Type1D(typeID), Format(format))
		if err != nil && !errors.Is(err, ErrInvalidOption) && !errors.Is(err, ErrUnsupportedType) && !errors.Is(err, ErrInvalidCode) && !errors.Is(err, ErrUnsupportedFormat) && !errors.Is(err, ErrTooLarge) {
			t.Fatal(err)
		}
	})
}

func FuzzParseType1D(f *testing.F) {
	for _, s := range []string{"", "c39", "GS1-128", "PHARMA2T", "C39 ", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		typ, err := ParseType1D(s)
		if err != nil {
			if !errors.Is(err, ErrUnsupportedType) {
				t.Fatal(err)
			}
			return
		}
		again, err := ParseType1D(typ.String())
		if err != nil || again != typ {
			t.Fatalf("noncanonical type %v", typ)
		}
	})
}

func FuzzLogoBytes(f *testing.F) {
	f.Add([]byte("not an image"))
	f.Add([]byte("GIF89a\x01\x00\x01\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			return
		}
		if _, err := New2D(LogoBytes(data, .2)); err != nil && !errors.Is(err, ErrInvalidOption) {
			t.Fatal(err)
		}
	})
}
