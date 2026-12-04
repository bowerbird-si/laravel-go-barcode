package barcode

import (
	"errors"
	"testing"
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
