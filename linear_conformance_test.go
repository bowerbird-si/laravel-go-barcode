package barcode

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
)

type linearOracle struct {
	ID, Surface, Method, Notes string
	Input                      struct {
		Code, Type string
		CodeHex    string `json:"code_hex"`
		W, H       float64
		Padding    int
		Inline     *bool
		ShowCode   json.RawMessage
		Color      json.RawMessage
		BgColor    []byte
	}
	Expected struct {
		Output        string
		ErrorClass    string `json:"error_class"`
		ErrorMessage  string `json:"error_message"`
		Width, Height int
		Background    [4]uint8 `json:"background_rgba"`
		Bar           [4]uint8 `json:"bar_rgba"`
		BarBounds     []int    `json:"bar_bbox"`
		HRIBand       []int    `json:"hri_band"`
		BarPixels     int      `json:"bar_pixel_count"`
		Scanlines     map[string]struct {
			Y    int
			Runs [][2]int
		}
	}
}

func TestLinearConformance(t *testing.T) {
	for _, group := range []string{"1d_core", "1d_industrial_retail", "1d_postal", "1d_deliberate_differences", "files_and_errors"} {
		data, err := os.ReadFile("testdata/conformance/cases/" + group + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var cases []linearOracle
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		for _, c := range cases {
			if c.Surface == "2d" || strings.HasSuffix(c.Method, "Path") || strings.HasSuffix(c.Method, "Uri") {
				continue
			}
			t.Run(c.ID, func(t *testing.T) { checkLinearOracle(t, c) })
		}
	}
}

func checkLinearOracle(t *testing.T, c linearOracle) {
	input := c.Input
	code := input.Code
	if input.CodeHex != "" {
		data, err := hex.DecodeString(input.CodeHex)
		if err != nil {
			t.Fatal(err)
		}
		code = string(data)
	}
	typ, err := ParseType1D(input.Type)
	if strings.HasPrefix(c.Expected.ErrorMessage, "Unsupported barcode type:") {
		if !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("expected unsupported type, got %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	opts := []Option1D{Padding(input.Padding)}
	if input.W != 0 {
		opts = append(opts, BarWidth(input.W))
	}
	if input.H != 0 {
		opts = append(opts, Height(input.H))
	}
	if input.Inline != nil {
		opts = append(opts, InlineSVG(*input.Inline))
	}
	if len(input.Color) > 0 {
		var css string
		if err := json.Unmarshal(input.Color, &css); err == nil {
			opts = append(opts, ForegroundCSS(css))
		} else {
			var rgb [3]uint8
			if err := json.Unmarshal(input.Color, &rgb); err != nil {
				t.Fatal(err)
			}
			opts = append(opts, Foreground(color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}))
		}
	}
	if rgb := input.BgColor; len(rgb) == 3 {
		opts = append(opts, Background(color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}))
	}
	if len(input.ShowCode) > 0 {
		var show bool
		if err := json.Unmarshal(input.ShowCode, &show); err == nil {
			opts = append(opts, ShowCode(show))
		} else {
			var size int
			if err := json.Unmarshal(input.ShowCode, &size); err != nil {
				t.Fatal(err)
			}
			opts = append(opts, ShowCode(size > 0))
			if size > 0 {
				opts = append(opts, FontSize(size))
			}
		}
	}
	g, err := New1D(opts...)
	if c.ID == "c39-svg-negative-padding" {
		if !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("expected invalid option, got %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	switch c.ID {
	case "s25-svg-guards-only", "s25-plus-svg-empty", "i25-svg-guards-only", "i25-plus-svg-empty",
		"ean2-svg-overlong-parity", "ean8-svg-longer-keeps-first-8", "ean13-svg-longer-keeps-first-13",
		"upca-svg-longer-keeps-first-12", "upce-svg-long-rightmost-6", "codabar-svg-interior-letters":
		if _, err := g.Encode(code, typ); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("expected invalid code, got %v", err)
		}
		return
	case "c128-auto-svg-two-controls":
		assertCode128Readback(t, code, typ)
		return
	case "err-c39e-vt-byte", "err-c39e-plus-vt-byte", "err-c93-vt-byte":
		assertExtendedReadback(t, code, typ)
		return
	}
	if c.Expected.ErrorClass != "" {
		sentinel := ErrInvalidCode
		if strings.HasSuffix(c.Expected.ErrorClass, "WrongCheckDigitException") {
			sentinel = ErrCheckDigit
		}
		if _, err := g.Encode(code, typ); !errors.Is(err, sentinel) {
			t.Fatalf("expected %v, got %v", sentinel, err)
		}
		return
	}
	if strings.HasPrefix(c.Notes, "ADR 0001.") {
		if typ == Codabar {
			assertCodabarDelimiters(t, code)
		} else {
			assertExtendedReadback(t, code, typ)
		}
		return
	}
	format := SVGFormat
	switch c.Method {
	case "getBarcodeHTML":
		format = HTMLFormat
	case "getBarcodePNG":
		format = PNGFormat
	case "getBarcodeJPG":
		format = JPEGFormat
	case "getBarcodeSVG":
	default:
		t.Fatalf("unhandled method %q", c.Method)
	}
	out, err := g.Generate(code, typ, format)
	if err != nil {
		t.Fatal(err)
	}
	if format == PNGFormat || format == JPEGFormat {
		checkLinearRaster(t, c, out, format)
	} else if string(out) != c.Expected.Output {
		idx := 0
		for idx < min(len(out), len(c.Expected.Output)) && out[idx] == c.Expected.Output[idx] {
			idx++
		}
		t.Fatalf("first mismatch at byte %d\ngot: %.130q\nwant: %.130q", idx, out[idx:], c.Expected.Output[idx:])
	}
}

func checkLinearRaster(t *testing.T, c linearOracle, data []byte, format Format) {
	t.Helper()
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Dx() != c.Expected.Width || im.Bounds().Dy() != c.Expected.Height {
		t.Fatalf("dimensions %v, want %d × %d", im.Bounds(), c.Expected.Width, c.Expected.Height)
	}
	if band := c.Expected.HRIBand; len(band) == 2 {
		end := im.Bounds().Dy() - c.Input.Padding
		if band[0] != end-13 || band[1] != end-1 {
			t.Fatalf("label band = %d–%d, want %v", end-13, end-1, band)
		}
	}
	hasLabel := len(c.Expected.HRIBand) != 0
	// EAN-8 label groups lie entirely between its full-height outside guards.
	if (!hasLabel || c.ID == "ean8-png-retail-hri") && len(c.Expected.BarBounds) == 4 {
		bounds := [4]int{im.Bounds().Dx(), im.Bounds().Dy(), -1, -1}
		count, tolerance := 0, 0
		if format == JPEGFormat {
			tolerance = 24
		}
		for y := 0; y < im.Bounds().Dy(); y++ {
			for x := 0; x < im.Bounds().Dx(); x++ {
				px := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
				isBar := true
				for i, v := range [4]uint8{px.R, px.G, px.B, px.A} {
					if delta := int(v) - int(c.Expected.Bar[i]); delta < -tolerance || delta > tolerance {
						isBar = false
					}
				}
				if isBar {
					bounds = [4]int{min(bounds[0], x), min(bounds[1], y), max(bounds[2], x), max(bounds[3], y)}
					count++
				}
			}
		}
		for i, v := range bounds {
			delta := v - c.Expected.BarBounds[i]
			if delta != 0 && (format != JPEGFormat || delta < -1 || delta > 1) {
				t.Fatalf("bar bounds = %v, want %v", bounds, c.Expected.BarBounds)
			}
		}
		if format == PNGFormat && !hasLabel && count != c.Expected.BarPixels {
			t.Fatalf("bar pixel count = %d, want %d", count, c.Expected.BarPixels)
		}
	}
	for _, line := range c.Expected.Scanlines {
		x := 0
		for _, run := range line.Runs {
			want := c.Expected.Background
			if run[0] == 1 {
				want = c.Expected.Bar
			}
			for i := range run[1] {
				tolerance := 0
				if format == JPEGFormat {
					if i != run[1]/2 {
						continue
					}
					tolerance = 24
				}
				px := color.NRGBAModel.Convert(im.At(x+i, line.Y)).(color.NRGBA)
				got := [4]uint8{px.R, px.G, px.B, px.A}
				for k := range got {
					delta := int(got[k]) - int(want[k])
					if delta > tolerance || delta < -tolerance {
						t.Fatalf("pixel (%d,%d) = %v, want %v", x+i, line.Y, got, want)
					}
				}
			}
			x += run[1]
		}
	}
}

func assertCodabarDelimiters(t *testing.T, code string) {
	t.Helper()
	b, err := (Generator1D{}).Encode(code, Codabar)
	if err != nil {
		t.Fatal(err)
	}
	first, last := byte('A'), byte('A')
	if code[0] >= 'A' && code[0] <= 'D' {
		first = code[0]
	}
	if len(code) > 1 && code[len(code)-1] >= 'A' && code[len(code)-1] <= 'D' {
		last = code[len(code)-1]
	}
	decodeDelimiter := func(start int) byte {
		var run [8]byte
		for i := range run {
			run[i] = byte(b.Element(start+i).Width) + '0'
		}
		for i := 16; i < 20; i++ {
			if codabarWidths[i] == string(run[:]) {
				return byte(i-16) + 'A'
			}
		}
		return 0
	}
	if decodeDelimiter(0) != first || decodeDelimiter(b.Len()-8) != last {
		t.Fatalf("did not preserve delimiters %c and %c", first, last)
	}
}
