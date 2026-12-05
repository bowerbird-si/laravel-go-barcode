package barcode

import (
	"bytes"
	"encoding/json"
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

func TestCode39AndRetailVectorFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/cases/1d_core.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Method string
		Input      struct {
			Code, Type string
			W, H       float64
			Inline     bool
		}
		Expected struct{ Output string }
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		switch c.ID {
		case "c39-svg-default", "c39-html-bool-hri", "upca-html-retail-hri", "ean13-svg-12-digit-auto-check":
		default:
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			typ, err := ParseType1D(c.Input.Type)
			if err != nil {
				t.Fatal(err)
			}
			opts := []Option1D{InlineSVG(c.Input.Inline), ShowCode(true)}
			if c.Input.W != 0 {
				opts = append(opts, BarWidth(c.Input.W))
			}
			if c.Input.H != 0 {
				opts = append(opts, Height(c.Input.H))
			}
			g, err := New1D(opts...)
			if err != nil {
				t.Fatal(err)
			}
			format := SVGFormat
			if c.Method == "getBarcodeHTML" {
				format = HTMLFormat
			}
			out, err := g.Generate(c.Input.Code, typ, format)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.Expected.Output {
				idx := 0
				for idx < min(len(out), len(c.Expected.Output)) && out[idx] == c.Expected.Output[idx] {
					idx++
				}
				t.Fatalf("first mismatch at byte %d\ngot: %.160q\nwant: %.160q", idx, out[idx:], c.Expected.Output[idx:])
			}
		})
	}
}

func TestCode39And93FullASCIIRoundTrip(t *testing.T) {
	for _, typ := range []Type1D{C39E, C39EPlus, C93} {
		t.Run(typ.String(), func(t *testing.T) {
			assertExtendedReadback(t, "aZ\x0b!@:/+$%", typ)
		})
	}
}

func assertExtendedReadback(t *testing.T, code string, typ Type1D) {
	t.Helper()
	g, err := New1D(Padding(24), Background(color.NRGBA{R: 255, G: 255, B: 255, A: 255}))
	if err != nil {
		t.Fatal(err)
	}
	data, err := g.PNG(code, typ)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatal(err)
	}
	var reader gozxing.Reader = oned.NewCode39ReaderWithFlags(typ == C39EPlus, true)
	if typ == C93 {
		reader = oned.NewCode93Reader()
	}
	result, err := reader.Decode(bitmap, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.GetText() != code {
		t.Fatalf("decoded %q, want %q", result.GetText(), code)
	}
}
