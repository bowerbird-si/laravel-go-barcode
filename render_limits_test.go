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
