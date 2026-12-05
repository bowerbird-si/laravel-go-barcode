package barcode

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ericlevine/zxinggo"
	"github.com/ericlevine/zxinggo/binarizer"
	"github.com/ericlevine/zxinggo/pdf417"
)

func decodePDF417(t *testing.T, code string, typ Type2D) *zxinggo.Result {
	t.Helper()
	matrix, err := (Generator2D{}).Encode(code, typ)
	if err != nil {
		t.Fatal(err)
	}
	bitmap := zxinggo.NewBinaryBitmap(binarizer.NewGlobalHistogram(zxinggo.NewImageLuminanceSource(matrixTestImage(matrix))))
	decoded, err := pdf417.NewPDF417Reader().Decode(bitmap, &zxinggo.DecodeOptions{TryHarder: true})
	if err != nil {
		t.Fatalf("decode %d × %d: %v", matrix.Width(), matrix.Height(), err)
	}
	return decoded
}

func TestPDF417RoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		options    []PDF417Option
	}{
		{"ascii", "BOX-42", nil},
		{"utf8", "Café 日本", []PDF417Option{AspectRatio(4), PDF417ErrorCorrection(PDF417EC3)}},
		{"latin1", "\x00\xff\xa0", []PDF417Option{AspectRatio(0.5), PDF417ErrorCorrection(PDF417EC8)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typ, err := PDF417(tc.options...)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.code
			if !utf8.ValidString(want) {
				var latin1 strings.Builder
				for i := range len(want) {
					latin1.WriteRune(rune(want[i]))
				}
				want = latin1.String()
			}
			if got := decodePDF417(t, tc.code, typ).Text; got != want {
				t.Fatalf("decoded %q, want %q", got, want)
			}
		})
	}
}

func FuzzPDF417Encoding(f *testing.F) {
	for _, s := range []string{"", "42", "ABC", "hello there", "\x00\xff", "Café 日本", strings.Repeat("x", MaxInputBytes+1)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, code string) {
		typ, _ := PDF417()
		m, err := (Generator2D{}).Encode(code, typ)
		if err != nil {
			if !errors.Is(err, ErrInvalidCode) && !errors.Is(err, ErrDataTooLong) {
				t.Fatal(err)
			}
			return
		}
		if m.Width() < 86 || m.Width() > 579 || m.Height() < 9 || m.Height() > 270 {
			t.Fatalf("invalid symbol geometry %d × %d", m.Width(), m.Height())
		}
	})
}
