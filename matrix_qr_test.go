package barcode

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func TestQRCodeRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		byteMode   bool
	}{
		{"numeric", "0123456789012345678901234567890123456789", false},
		{"alphanumeric", "HELLO WORLD 123", false},
		{"mixed", "https://example.test/barcode", true},
		{"utf8", "Café ✓日本", true},
		{"controls", "\x00\x01\x7f", true},
		{"latin1", "\x00\xff\xa0", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, level := range []QRLevel{QRLow, QRMedium, QRQuartile, QRHigh} {
				typ, err := QR(QRErrorCorrection(level))
				if err != nil {
					t.Fatal(err)
				}
				matrix, err := (Generator2D{}).Encode(tc.code, typ)
				if err != nil {
					t.Fatal(err)
				}
				bmp, err := gozxing.NewBinaryBitmapFromImage(matrixTestImage(matrix))
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := qrcode.NewQRCodeReader().Decode(bmp, nil)
				if err != nil {
					t.Fatal(err)
				}
				text := tc.code
				if !utf8.ValidString(text) {
					var latin1 strings.Builder
					for i := range len(text) {
						latin1.WriteRune(rune(text[i]))
					}
					text = latin1.String()
				}
				if decoded.GetText() != text {
					t.Fatalf("decoded %q, want %q", decoded.GetText(), text)
				}
				if tc.byteMode {
					raw, ok := decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
					if !ok || !bytes.Equal(bytes.Join(raw, nil), []byte(tc.code)) {
						t.Fatalf("decoded bytes %x, want %x", raw, tc.code)
					}
				}
			}
		})
	}
}

func matrixTestImage(m Matrix) image.Image {
	const scale, border = 4, 4
	img := image.NewGray(image.Rect(0, 0, (m.Width()+2*border)*scale, (m.Height()+2*border)*scale))
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if !m.At(x/scale-border, y/scale-border) {
				img.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	return img
}

func FuzzMatrixEncoding(f *testing.F) {
	for _, s := range []string{"", "42", "ABC", "hello there", "\x00\xff", "Café ✓日本", strings.Repeat("x", MaxInputBytes+1)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, code string) {
		typ, _ := QR()
		m, err := (Generator2D{}).Encode(code, typ)
		if err != nil {
			if !errors.Is(err, ErrInvalidCode) && !errors.Is(err, ErrDataTooLong) {
				t.Fatal(err)
			}
			return
		}
		if m.Width() < 21 || m.Width() > 177 || m.Height() != m.Width() || m.At(-1, 0) || m.At(m.Width(), 0) {
			t.Fatal("invalid QR geometry")
		}
	})
}
