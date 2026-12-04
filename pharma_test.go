package barcode

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestPharmacode(t *testing.T) {
	for _, tc := range []struct {
		typ      Type1D
		min, max int
	}{
		{Pharma, 3, 131070}, {Pharma2T, 4, 64570080},
	} {
		t.Run(tc.typ.String(), func(t *testing.T) {
			for _, value := range []int{tc.min, tc.min + 1, 16, 42, tc.max} {
				code := "000" + strconv.Itoa(value)
				bars, err := (Generator1D{}).Encode(code, tc.typ)
				if err != nil {
					t.Fatal(err)
				}
				if bars.Code() != code {
					t.Fatalf("Code() = %q", bars.Code())
				}
				decoded := 0
				for bar := range bars.All() {
					if !bar.Dark {
						continue
					}
					if tc.typ == Pharma {
						decoded *= 2
						switch bar.Width {
						case 1:
							decoded++
						case 3:
							decoded += 2
						default:
							t.Fatalf("invalid bar %+v", bar)
						}
						continue
					}
					decoded *= 3
					switch {
					case bar.Height == 1 && bar.Y == 1:
						decoded++
					case bar.Height == 1 && bar.Y == 0:
						decoded += 2
					case bar.Height == 2 && bar.Y == 0:
						decoded += 3
					default:
						t.Fatalf("invalid bar %+v", bar)
					}
				}
				if decoded != value {
					t.Fatalf("decoded %d, want %d", decoded, value)
				}
			}
			for _, code := range []string{"", "+3", "12x", strconv.Itoa(tc.min - 1), strconv.Itoa(tc.max + 1)} {
				if _, err := (Generator1D{}).Encode(code, tc.typ); !errors.Is(err, ErrInvalidCode) {
					t.Fatalf("%q: %v", code, err)
				}
			}
			if _, err := (Generator1D{}).Encode(strings.Repeat("0", MaxLinearInputBytes+1), tc.typ); !errors.Is(err, ErrDataTooLong) {
				t.Fatal(err)
			}
		})
	}
}

func FuzzPharmacode(f *testing.F) {
	for _, seed := range []string{"", "0", "03", "5", "131070", "64570080", "123x", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, code string) {
		for _, typ := range []Type1D{Pharma, Pharma2T} {
			bars, err := (Generator1D{}).Encode(code, typ)
			if err == nil && (bars.Code() != code || bars.Width() <= 0 || bars.Len() > 31) {
				t.Fatal("invalid symbol")
			}
		}
	})
}
