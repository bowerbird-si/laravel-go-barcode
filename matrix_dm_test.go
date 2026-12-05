package barcode

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
)

func TestDataMatrixRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		eci        byte
	}{
		{"ascii", "ASCII Data Matrix 42", 0},
		{"utf8", "Café 日本", 26},
		{"latin1", "\x00\xff\xa0", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := (Generator2D{}).Encode(tc.code, DataMatrix())
			if err != nil {
				t.Fatal(err)
			}
			bitmap, err := gozxing.NewBinaryBitmapFromImage(matrixTestImage(m))
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := datamatrix.NewDataMatrixReader().Decode(bitmap, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.eci == 0 {
				if decoded.GetText() != tc.code {
					t.Fatalf("decoded %q, want %q", decoded.GetText(), tc.code)
				}
				return
			}
			if !bytes.HasPrefix(decoded.GetRawBytes(), []byte{241, tc.eci + 1, 231}) {
				t.Fatalf("missing ECI %d before Base256 segment in %x", tc.eci, decoded.GetRawBytes())
			}
			segments, ok := decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
			if !ok || !bytes.Equal(bytes.Join(segments, nil), []byte(tc.code)) {
				t.Fatalf("decoded segments %x, want %x", segments, tc.code)
			}
		})
	}
}

func FuzzDataMatrixEncoding(f *testing.F) {
	for _, s := range []string{"", "42", "abcDEF", "Café 日本", "\x00\xff", strings.Repeat("x", MaxInputBytes+1)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, code string) {
		m, err := (Generator2D{}).Encode(code, DataMatrix())
		if err != nil {
			if !errors.Is(err, ErrInvalidCode) && !errors.Is(err, ErrDataTooLong) {
				t.Fatal(err)
			}
			return
		}
		if m.Width() < 10 || m.Width() > 144 || m.Width() != m.Height() {
			t.Fatalf("invalid symbol geometry %d × %d", m.Width(), m.Height())
		}
	})
}
