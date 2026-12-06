package barcode_test

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-barcode"
)

// The recipes of docs/cookbook.md, compiled and run. Each test is the code of one recipe, with the
// assertions that show what it does.

// Recipe 1: EAN-13 and UPC-A shelf labels.

// shelfLabel renders an EAN-13 label as SVG. A wrong check digit comes back as a message a
// stock clerk can act on.
func shelfLabel(code string) ([]byte, error) {
	gen, err := barcode.New1D(barcode.Height(40), barcode.Padding(10))
	if err != nil {
		return nil, err
	}
	svg, err := gen.SVG(code, barcode.EAN13)
	var wrong *barcode.CheckDigitError
	if errors.As(err, &wrong) {
		return nil, fmt.Errorf("check digit should be %d, but the code ends in %d", wrong.Expected, wrong.Supplied)
	}
	return svg, err
}

func TestCookbookShelfLabels(t *testing.T) {
	// Twelve digits: the check digit is added, and the digits print in groups under the bars.
	svg, err := shelfLabel("400638133393")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{`<svg width="234" height="60" `, ">4<", ">006381<", ">333931<"} {
		if !strings.Contains(string(svg), text) {
			t.Fatalf("missing %q in %.300s", text, svg)
		}
	}

	// Thirteen digits that include the right check digit make the same symbol.
	full, err := shelfLabel("4006381333931")
	if err != nil || !bytes.Equal(full, svg) {
		t.Fatalf("13 digits: %v", err)
	}

	// A wrong check digit names both digits.
	if _, err := shelfLabel("4006381333932"); err == nil || err.Error() != "check digit should be 1, but the code ends in 2" {
		t.Fatalf("wrong check digit: %v", err)
	}

	// With the default height of 30 the digits do not fit under the bars.
	_, err = (barcode.Generator1D{}).SVG("400638133393", barcode.EAN13)
	if !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatalf("default height: %v", err)
	}
	// ShowCode(false) removes the digits instead.
	bare, err := barcode.New1D(barcode.ShowCode(false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bare.SVG("400638133393", barcode.EAN13); err != nil {
		t.Fatal(err)
	}

	// UPC-A takes 11 or 12 digits. Both symbologies are 95 modules wide.
	gen, err := barcode.New1D(barcode.Height(40), barcode.Padding(10))
	if err != nil {
		t.Fatal(err)
	}
	bars, err := gen.Encode("03600029145", barcode.UPCA)
	if err != nil {
		t.Fatal(err)
	}
	if bars.Width() != 95 || bars.Code() != "03600029145" {
		t.Fatalf("UPC-A: width %d, code %q", bars.Width(), bars.Code())
	}

	// Retail input that is too long is rejected rather than cut.
	if _, err := gen.Encode("40063813339311", barcode.EAN13); !errors.Is(err, barcode.ErrInvalidCode) {
		t.Fatalf("too long: %v", err)
	}
}

// Recipe 2: a Code 128 shipping label, encoded once and rendered twice.

func shippingLabel(reference string) (svg, pngBytes []byte, err error) {
	gen, err := barcode.New1D(
		barcode.BarWidth(2),
		barcode.Height(80),
		barcode.Padding(10),
		barcode.ForegroundCSS("#1a1a1a"),
	)
	if err != nil {
		return nil, nil, err
	}
	bars, err := gen.Encode(reference, barcode.C128)
	if err != nil {
		return nil, nil, err
	}
	if svg, err = gen.Render(bars, barcode.SVGFormat); err != nil {
		return nil, nil, err
	}
	pngBytes, err = gen.Render(bars, barcode.PNGFormat)
	return svg, pngBytes, err
}

func TestCookbookShippingLabel(t *testing.T) {
	svg, pngBytes, err := shippingLabel("SHIP-1042")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(svg), "<?xml") || !strings.Contains(string(svg), `fill="#1a1a1a"`) || !strings.Contains(string(svg), ">SHIP-1042</text>") {
		t.Fatalf("unexpected SVG %.400s", svg)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	// 123 modules of 2 px, 10 px of padding on each side, and 80 + 20 px high.
	if got := img.Bounds(); got.Dx() != 123*2+20 || got.Dy() != 100 {
		t.Fatalf("PNG size %v", got)
	}

	// A JPEG is always on white and takes the same generator.
	gen, err := barcode.New1D(barcode.Height(80))
	if err != nil {
		t.Fatal(err)
	}
	jpeg, err := gen.JPEG("SHIP-1042", barcode.C128)
	if err != nil || !bytes.HasPrefix(jpeg, []byte{0xff, 0xd8}) {
		t.Fatalf("JPEG: %v", err)
	}
	if got := barcode.JPEGFormat.ContentType(); got != "image/jpeg" {
		t.Fatalf("content type %q", got)
	}

	// An opaque RGB foreground and a white background, for a printer that wants no transparency.
	solid, err := barcode.New1D(
		barcode.Height(80),
		barcode.Foreground(color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}),
		barcode.Background(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := solid.PNG("SHIP-1042", barcode.C128); err != nil {
		t.Fatal(err)
	}
	// A background with transparency is refused when the generator is built.
	if _, err := barcode.New1D(barcode.Background(color.NRGBA{A: 0x80})); !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatalf("translucent background: %v", err)
	}

	// GS1-128 takes application identifiers in parentheses; C128 takes plain text.
	gs1 := "(01)09501101530003(17)261231(10)LOT42"
	if _, err := gen.Encode(gs1, barcode.GS1128); err != nil {
		t.Fatal(err)
	}
	if _, err := gen.Encode("0950110153000", barcode.GS1128); !errors.Is(err, barcode.ErrInvalidCode) {
		t.Fatalf("GS1-128 without parentheses: %v", err)
	}
}

// Recipe 3: a QR label with a logo. The logo is a PNG made here; an application reads its own file.

func logoPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0xc0, A: 0xff})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func qrLabel(url string, logo []byte) (svg, pngBytes []byte, err error) {
	qr, err := barcode.QR(barcode.QRErrorCorrection(barcode.QRHigh))
	if err != nil {
		return nil, nil, err
	}
	// 4 px modules and 16 px of padding: a four-module quiet zone on every side.
	gen, err := barcode.New2D(barcode.ModuleSize(4, 4), barcode.Padding(16))
	if err != nil {
		return nil, nil, err
	}
	if svg, err = gen.SVG(url, qr); err != nil {
		return nil, nil, err
	}
	// The logo applies to the PNG only, so the SVG uses the generator without it.
	withLogo, err := gen.With(barcode.LogoBytes(logo, 0.2))
	if err != nil {
		return nil, nil, err
	}
	pngBytes, err = withLogo.PNG(url, qr)
	return svg, pngBytes, err
}

func TestCookbookQRLabelWithLogo(t *testing.T) {
	const url = "https://example.test/item/7"
	svg, pngBytes, err := qrLabel(url, logoPNG(t))
	if err != nil {
		t.Fatal(err)
	}

	qr, err := barcode.QR(barcode.QRErrorCorrection(barcode.QRHigh))
	if err != nil {
		t.Fatal(err)
	}
	if qr.String() != "QRCODE,H" {
		t.Fatalf("type %q", qr)
	}
	matrix, err := (barcode.Generator2D{}).Encode(url, qr)
	if err != nil {
		t.Fatal(err)
	}
	if matrix.Width() != 33 {
		t.Fatalf("QR Code width %d, want 33", matrix.Width())
	}
	side := matrix.Width()*4 + 32
	if matrix.Width() != matrix.Height() || !matrix.At(0, 0) || matrix.At(-1, 0) || matrix.At(matrix.Width(), 0) {
		t.Fatalf("grid %dx%d", matrix.Width(), matrix.Height())
	}
	if !strings.Contains(string(svg), fmt.Sprintf(`<svg width="%d" height="%d" `, side, side)) {
		t.Fatalf("unexpected SVG %.300s", svg)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds(); got.Dx() != side || got.Dy() != side {
		t.Fatalf("PNG size %v, want %d", got, side)
	}

	// A logo needs PNG: markup and JPEG have no place for it.
	gen, err := barcode.New2D(barcode.LogoBytes(logoPNG(t), 0.2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gen.SVG(url, qr); !errors.Is(err, barcode.ErrUnsupportedFormat) {
		t.Fatalf("logo with SVG: %v", err)
	}
	if _, err := (barcode.Generator2D{}).Generate(url, qr, barcode.JPEGFormat); !errors.Is(err, barcode.ErrUnsupportedFormat) {
		t.Fatalf("matrix JPEG: %v", err)
	}
	// The fraction is a share of the width, above 0 and at most 1; bytes that are not an image are refused.
	for _, bad := range []barcode.Option2D{barcode.LogoBytes(logoPNG(t), 0), barcode.LogoBytes(logoPNG(t), 1.5), barcode.LogoBytes([]byte("not an image"), 0.2)} {
		if _, err := barcode.New2D(bad); !errors.Is(err, barcode.ErrInvalidOption) {
			t.Fatalf("bad logo: %v", err)
		}
	}
}

// Recipe 4: a manifest split over PDF417 symbols, and a Data Matrix part label.

func manifestSymbols(parts []string, fileID int) ([]barcode.Matrix, error) {
	var symbols []barcode.Matrix
	for index, part := range parts {
		typ, err := barcode.PDF417(
			barcode.Macro(len(parts), index, fileID, barcode.FileName("manifest.txt")),
		)
		if err != nil {
			return nil, err
		}
		matrix, err := (barcode.Generator2D{}).Encode(part, typ)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, matrix)
	}
	return symbols, nil
}

func TestCookbookManifestAndPartLabel(t *testing.T) {
	symbols, err := manifestSymbols([]string{"PALLET 1: 40 CARTONS", "PALLET 2: 12 CARTONS"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(symbols) != 2 {
		t.Fatalf("%d symbols", len(symbols))
	}
	for index, want := range []string{"PDF417,,,2,0,1,manifest.txt", "PDF417,,,2,1,1,manifest.txt"} {
		if got := symbols[index].Type().String(); got != want {
			t.Fatalf("segment %d type %q, want %q", index, got, want)
		}
	}

	// The index must be below the total and the file ID is 0 to 899.
	if _, err := barcode.PDF417(barcode.Macro(2, 2, 1)); !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatalf("index 2 of 2: %v", err)
	}
	if _, err := barcode.PDF417(barcode.Macro(2, 0, 900)); !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatalf("file ID 900: %v", err)
	}

	// PDF417 takes PHP's type string too.
	typ, err := barcode.ParseType2D("pdf417,3,5")
	if err != nil || typ.String() != "PDF417,3,5" {
		t.Fatalf("parsed %v: %v", typ, err)
	}

	// Data Matrix is square. Padding of one module is the minimum quiet zone.
	gen, err := barcode.New2D(barcode.ModuleSize(3, 3), barcode.Padding(3))
	if err != nil {
		t.Fatal(err)
	}
	label, err := gen.Encode("LOT-2026-12-A", barcode.DataMatrix())
	if err != nil {
		t.Fatal(err)
	}
	if label.Width() != 16 || label.Height() != 16 {
		t.Fatalf("Data Matrix %dx%d", label.Width(), label.Height())
	}
	if _, err := gen.SVG("LOT-2026-12-A", barcode.DataMatrix()); err != nil {
		t.Fatal(err)
	}
}
