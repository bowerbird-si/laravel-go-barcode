package barcode

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

func TestTwoOfFiveRejectsInvalidInput(t *testing.T) {
	for _, typ := range []Type1D{S25, S25Plus, I25, I25Plus} {
		t.Run(typ.String(), func(t *testing.T) {
			for _, code := range []string{"", "12a", "49-3", "１２"} {
				_, err := (Generator1D{}).Encode(code, typ)
				if !errors.Is(err, ErrInvalidCode) {
					t.Fatalf("Encode(%q, %s) = %v, want ErrInvalidCode", code, typ, err)
				}
			}
		})
	}
}

func TestTwoOfFiveRejectsUnsupportedTypes(t *testing.T) {
	for _, name := range []string{"C25STANDARD", "C25IATA", "C25IND", "C25LOGIC", "ITF", "ITF-14", "DPLEIT", "DPIDENT"} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseType1D(name); !errors.Is(err, ErrUnsupportedType) {
				t.Fatalf("ParseType1D(%q) = %v, want ErrUnsupportedType", name, err)
			}
		})
	}
}

func TestInterleavedTwoOfFiveRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		typ        Type1D
		code, want string
	}{
		{I25, "123456789", "0123456789"},
		{I25Plus, "123456789", "1234567895"},
		{I25Plus, "12345678", "0123456782"},
	} {
		t.Run(tc.typ.String()+"/"+tc.code, func(t *testing.T) {
			bars, err := (Generator1D{}).Encode(tc.code, tc.typ)
			if err != nil {
				t.Fatal(err)
			}
			const module, quiet, height = 3, 12, 48
			img := image.NewGray(image.Rect(0, 0, (bars.Width()+2*quiet)*module, height))
			draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
			for e := range bars.All() {
				if e.Dark {
					left := module * (quiet + e.X)
					draw.Draw(img, image.Rect(left, 0, left+module*e.Width, height), image.NewUniform(color.Black), image.Point{}, draw.Src)
				}
			}
			bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := oned.NewITFReader().Decode(bitmap, nil)
			if err != nil {
				t.Fatal(err)
			}
			if decoded.GetText() != tc.want {
				t.Fatalf("decoded %q, want %q", decoded.GetText(), tc.want)
			}
		})
	}
}
