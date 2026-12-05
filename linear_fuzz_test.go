package barcode

import (
	"errors"
	"strings"
	"testing"
)

func FuzzLinearEncoding(f *testing.F) {
	for _, seed := range []struct {
		code string
		typ  Type1D
	}{
		{"AB-42", C39}, {"abc", C39Plus}, {"a\x0b", C39E}, {"x!@#", C39EPlus},
		{"Hello!", C93}, {"12345", S25}, {"0", S25Plus}, {"1234567890", I25}, {"001", I25Plus},
		{"A12345B", C128}, {"A\x01", C128A}, {"Hello!", C128B}, {"\xf10123", C128C},
		{"(01)09501101530003(10)LOT", GS1128},
		{"01", EAN2}, {"12345", EAN5}, {"9638507", EAN8}, {"590123412345", EAN13},
		{"04210000526", UPCA}, {"123453", UPCE},
		{"", MSI}, {"0129AF", MSI}, {"1234", MSIPlus},
		{"12345-6789", POSTNET}, {"40123456789", PLANET}, {" - ", POSTNET}, {"\xff", PLANET},
		{"AB12", RMS4CC}, {"1234AB", KIX}, {"01234567094987654321-01234567891", IMB},
		{"A1234B", Codabar}, {"123-4567890", Code11}, {"3", Pharma}, {"64570080", Pharma2T},
		{strings.Repeat("0", MaxLinearInputBytes+1), MSI}, {"3", 0},
	} {
		f.Add(seed.code, int(seed.typ))
	}
	f.Fuzz(func(t *testing.T, code string, typeID int) {
		b, err := (Generator1D{}).Encode(code, Type1D(typeID))
		if err != nil {
			if !errors.Is(err, ErrInvalidCode) && !errors.Is(err, ErrUnsupportedType) && !errors.Is(err, ErrDataTooLong) {
				t.Fatal(err)
			}
			return
		}
		if b.Code() != code || b.Rows() <= 0 || b.Width() <= 0 {
			t.Fatal("invalid symbol")
		}
		x := 0
		for e := range b.All() {
			if e.X != x || e.Width < 0 || e.Y < 0 || e.Height <= 0 || e.Y+e.Height > b.Rows() {
				t.Fatalf("invalid element %+v at x=%d", e, x)
			}
			x += e.Width
		}
		if x != b.Width() {
			t.Fatal("width does not match elements")
		}
	})
}
