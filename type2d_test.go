package barcode

import (
	"errors"
	"strconv"
	"testing"
)

func TestParseType2D(t *testing.T) {
	for input, want := range map[string]string{
		"qrcode,l": "QRCODE", "QRCODE,h": "QRCODE,H", "datamatrix": "DATAMATRIX",
		"pdf417,2,-1": "PDF417", "PDF417,2.50,3": "PDF417,2.5,3",
		"PDF417,,,2,01,009,a\xffb,2": "PDF417,,,2,1,9,a\xffb,2",
	} {
		got, err := ParseType2D(input)
		if err != nil || got.String() != want {
			t.Fatalf("%q: %v, %v, want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"QRCODE, H", "DATAMATRIX,", "PDF417,Inf", "PDF417,2p", "PDF417,0", "PDF417,,9", "PDF417,,,2,,1", "PDF417,,,,,,name", "PDF417,,,2,2,1", "PDF417,,,2,1,900", "PDF417,,,2,1,0,,3"} {
		if _, err := ParseType2D(input); !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("%q: %v", input, err)
		}
	}
	if _, err := ParseType2D(" QRCODE"); !errors.Is(err, ErrUnsupportedType) {
		t.Fatal(err)
	}
}

func FuzzParseType2D(f *testing.F) {
	for _, seed := range []string{"", "QRCODE", "QRCODE,M", "DATAMATRIX", "PDF417,2,1,2,1,5,a\xffb,2", "PDF417,NaN", "PDF417,,,,,,\x00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		typ, err := ParseType2D(input)
		if err != nil {
			return
		}
		canonical := typ.String()
		again, err := ParseType2D(canonical)
		if err != nil || again.String() != canonical {
			t.Fatalf("invalid canonical spec %q: %v", canonical, err)
		}
	})
}

func TestMacroChecksumFitsNativeInt(t *testing.T) {
	const spec = "PDF417,,,1,0,1,,,,,,,999999999999999999"
	typ, err := ParseType2D(spec)
	if strconv.IntSize == 32 {
		if !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("32-bit checksum overflow: %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := buildPDFMacro(typ.(pdfType).macro).Checksum; got == nil || int64(*got) != 999999999999999999 {
		t.Fatalf("checksum narrowed: %v", got)
	}
}
