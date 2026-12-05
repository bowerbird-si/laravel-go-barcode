package barcode

import (
	"errors"
	"testing"
)

func TestStrictEncoderInputOffsets(t *testing.T) {
	for _, c := range []struct {
		kind   Type1D
		input  string
		offset int
	}{
		{GS1128, "(10)", 4},
		{GS1128, "(10)LOT(", 7},
		{GS1128, "()LOT", 0},
		{GS1128, "(10)L\x1f", 5},
		{GS1128, "(10)L\xff", 5},
		{IMB, "05234567094987654321", 1},
		{IMB, "01234567094987654321-", -1},
		{IMB, "0123456709498765432A", 19},
		{RMS4CC, "AB!12", 2},
		{KIX, "12?AB", 2},
	} {
		t.Run(c.kind.String()+"/"+c.input, func(t *testing.T) {
			_, err := (Generator1D{}).Encode(c.input, c.kind)
			var detail *CodeError
			if !errors.Is(err, ErrInvalidCode) || !errors.As(err, &detail) || detail.Offset != c.offset {
				t.Fatalf("error %v, want invalid code at byte %d", err, c.offset)
			}
		})
	}
	if _, err := (Generator1D{}).Encode("(10)LOT)9", GS1128); err != nil {
		t.Fatalf("closing parenthesis is valid inside a value: %v", err)
	}
}
