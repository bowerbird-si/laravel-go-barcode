package barcode

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"image/color"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

func TestCode128SVGFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/cases/1d_core.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		ID, Method string
		Input      struct {
			Code    string
			CodeHex string `json:"code_hex"`
			Type    string
			W, H    float64
			Inline  bool
		}
		Expected struct{ Output string }
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, c := range fixtures {
		if !strings.HasPrefix(c.Input.Type, "C128") || c.Method != "getBarcodeSVG" || c.Expected.Output == "" {
			continue
		}
		t.Run(c.ID, func(t *testing.T) {
			code := c.Input.Code
			if c.Input.CodeHex != "" {
				raw, err := hex.DecodeString(c.Input.CodeHex)
				if err != nil {
					t.Fatal(err)
				}
				code = string(raw)
			}
			typ, err := ParseType1D(c.Input.Type)
			if err != nil {
				t.Fatal(err)
			}
			if c.ID == "c128-auto-svg-two-controls" {
				assertCode128Readback(t, code, typ)
				words, err := automaticCode128(nil, code)
				want := []int{104, 33, 34, 101, 67, 68, 68, 34}
				if err != nil || !slices.Equal(words, want) {
					t.Fatalf("codewords = %v, %v; want %v", words, err, want)
				}
				return
			}
			g, err := New1D(BarWidth(c.Input.W), Height(c.Input.H), InlineSVG(c.Input.Inline), ShowCode(false))
			if err != nil {
				t.Fatal(err)
			}
			got, err := g.SVG(code, typ)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.Expected.Output {
				idx := 0
				for idx < min(len(got), len(c.Expected.Output)) && got[idx] == c.Expected.Output[idx] {
					idx++
				}
				t.Fatalf("first mismatch at byte %d\ngot: %.160q\nwant: %.160q", idx, got[idx:], c.Expected.Output[idx:])
			}
		})
	}
}

func assertCode128Readback(t *testing.T, code string, typ Type1D) {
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
	decoded, err := oned.NewCode128Reader().Decode(bitmap, nil)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.GetText() != code {
		t.Fatalf("decoded bytes %x, want %x", decoded.GetText(), code)
	}
}
