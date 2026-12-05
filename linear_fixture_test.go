package barcode

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
)

func TestLinearEncoderFixtures(t *testing.T) {
	for _, group := range []string{"1d_industrial_retail", "1d_postal", "1d_core", "1d_deliberate_differences"} {
		data, err := os.ReadFile("testdata/conformance/cases/" + group + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var fixtures []struct {
			ID    string
			Input struct {
				Code, Type string
				W, H       float64
				ShowCode   json.RawMessage
			}
			Expected struct{ Output string }
		}
		if err := json.Unmarshal(data, &fixtures); err != nil {
			t.Fatal(err)
		}
		for _, c := range fixtures {
			switch c.Input.Type {
			case "PHARMA", "PHARMA2T", "POSTNET", "PLANET", "MSI", "MSI+", "EAN2", "EAN5", "EAN8", "EAN13", "UPCA", "UPCE", "S25", "S25+", "I25", "I25+":
			case "CODABAR":
				if c.ID != "codabar-svg-digits" {
					continue
				}
			case "CODE11", "RMS4CC", "KIX", "IMB", "GS1-128":
			default:
				continue
			}
			if !strings.HasPrefix(c.Expected.Output, "<svg ") {
				continue
			}
			t.Run(c.ID, func(t *testing.T) {
				typ, err := ParseType1D(c.Input.Type)
				if err != nil {
					t.Fatal(err)
				}
				b, err := (Generator1D{}).Encode(c.Input.Code, typ)
				switch c.ID {
				case "s25-svg-guards-only", "s25-plus-svg-empty", "i25-svg-guards-only", "i25-plus-svg-empty",
					"ean2-svg-overlong-parity", "ean13-svg-longer-keeps-first-13", "ean8-svg-longer-keeps-first-8", "upca-svg-longer-keeps-first-12", "upce-svg-long-rightmost-6":
					if !errors.Is(err, ErrInvalidCode) {
						t.Fatalf("expected invalid code, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				margin, band := 0.0, 0.0
				if string(c.Input.ShowCode) == "true" || string(c.Input.ShowCode) == "1" {
					if b.Rows() == 11 {
						margin = math.Max(10, 6*c.Input.W)
					} else {
						band = 12
					}
				}
				type rect struct {
					X      float64 `xml:"x,attr"`
					Y      float64 `xml:"y,attr"`
					Width  float64 `xml:"width,attr"`
					Height float64 `xml:"height,attr"`
				}
				var svg struct {
					Width float64 `xml:"width,attr"`
					Rects []rect  `xml:"g>rect"`
				}
				if err := xml.Unmarshal([]byte(c.Expected.Output), &svg); err != nil {
					t.Fatal(err)
				}
				if got := float64(b.Width())*c.Input.W + 2*margin; got != svg.Width {
					t.Fatalf("width = %v, want %v", got, svg.Width)
				}
				i := 0
				for e := range b.All() {
					if !e.Dark {
						continue
					}
					height := c.Input.H / float64(b.Rows())
					got := rect{float64(e.X)*c.Input.W + margin, float64(e.Y) * height, float64(e.Width) * c.Input.W, math.Round((float64(e.Height)*height-band)*1000) / 1000}
					if i >= len(svg.Rects) {
						t.Fatalf("extra rect %+v", got)
					}
					if got != svg.Rects[i] {
						t.Fatalf("rect %d = %+v, want %+v", i, got, svg.Rects[i])
					}
					i++
				}
				if i != len(svg.Rects) {
					t.Fatalf("got %d rectangles, want %d", i, len(svg.Rects))
				}
			})
		}
	}
}
