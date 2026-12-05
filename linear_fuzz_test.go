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
		{"", MSI}, {"0129AF", MSI}, {"1234", MSIPlus}, {"12345-6789", POSTNET},
		{"1234567890", I25}, {"001", I25Plus}, {"12345", S25}, {"0", S25Plus}, {"AB-42", C39}, {"abc", C39Plus}, {"a\x0b", C39E}, {"x!@#", C39EPlus}, {"40123456789", PLANET}, {" - ", POSTNET}, {"\xff", PLANET},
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
