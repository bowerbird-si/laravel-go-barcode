package barcode

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"os"
	"testing"

	"github.com/ericlevine/zxinggo"
	pdfdecoder "github.com/ericlevine/zxinggo/pdf417/decoder"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

type verdictInput struct {
	Padding int
	W, H    float64
	Code    string
	Type    string
	TypeHex string `json:"type_hex"`
}

func TestAlignedBarcodeVerdicts(t *testing.T) {
	for _, filename := range []string{"files_and_errors", "2d", "1d_core"} {
		data, err := os.ReadFile("testdata/conformance/cases/" + filename + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var cases []struct {
			ID    string
			Input verdictInput
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		inputs := make(map[string]verdictInput, len(cases))
		for _, c := range cases {
			inputs[c.ID] = c.Input
		}
		var checks map[string]func(*testing.T, verdictInput)
		switch filename {
		case "files_and_errors":
			checks = map[string]func(*testing.T, verdictInput){
				"err-wrong-check-digit-nonzero": checkFixtureDigit(1),
				"err-wrong-check-digit-zero":    checkFixtureDigit(0),
				"err-qr-literal-backslash-zero": checkFixtureQRBytes,
			}
		case "1d_core":
			checks = map[string]func(*testing.T, verdictInput){
				"c39-svg-negative-padding":     checkNegativeFixturePadding,
				"upca-jpg-showcode-non-retail": checkUPCJPEGFixture,
			}
		case "2d":
			checks = map[string]func(*testing.T, verdictInput){
				"pdf417-macro-svg-segment-0":         checkFixtureMacro(0, [7]string{"doc.txt", "2", "1700000000", "Alice", "Bob", "512", "99"}),
				"pdf417-macro-svg-final-segment":     checkFixtureMacro(1, [7]string{}),
				"pdf417-macro-svg-comma-escape-0xff": checkFixtureMacroInvalid,
			}
		}
		for id, check := range checks {
			t.Run(id, func(t *testing.T) {
				input, ok := inputs[id]
				if !ok {
					t.Fatalf("missing fixture %s", id)
				}
				check(t, input)
			})
		}
	}
}

func checkFixtureDigit(supplied int) func(*testing.T, verdictInput) {
	return func(t *testing.T, in verdictInput) {
		typ, err := ParseType1D(in.Type)
		if err != nil {
			t.Fatal(err)
		}
		_, err = (Generator1D{}).Encode(in.Code, typ)
		var mismatch *CheckDigitError
		if !errors.As(err, &mismatch) || !errors.Is(err, ErrCheckDigit) || !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("expected a typed check-digit mismatch, got %v", err)
		}
		if mismatch.Expected != 7 || mismatch.Supplied != supplied || mismatch.Type != in.Type {
			t.Fatalf("check-digit mismatch = %+v, want expected 7, supplied %d, type %s", *mismatch, supplied, in.Type)
		}
	}
}

func checkFixtureQRBytes(t *testing.T, in verdictInput) {
	typ, err := ParseType2D(in.Type)
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := (Generator2D{}).Encode(in.Code, typ)
	if err != nil {
		t.Fatal(err)
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(matrixTestImage(matrix))
	if err != nil {
		t.Fatal(err)
	}
	result, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
	if err != nil {
		t.Fatal(err)
	}
	const want = `\0`
	raw, ok := result.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
	if result.GetText() != want || !ok || !bytes.Equal(bytes.Join(raw, nil), []byte(want)) {
		t.Fatalf("decoded text %q and bytes %x, want %q and %x", result.GetText(), raw, want, want)
	}
}

func checkFixtureMacro(index int, fields [7]string) func(*testing.T, verdictInput) {
	return func(t *testing.T, in verdictInput) {
		typ, err := ParseType2D(in.Type)
		if err != nil {
			t.Fatal(err)
		}
		p, ok := typ.(pdfType)
		if !ok || p.macro != (macroPDF{total: 2, index: index, fileID: 1, fields: fields}) {
			t.Fatalf("unexpected PDF417 parameters %+v", typ)
		}
		decoded := decodePDF417(t, in.Code, typ)
		if decoded.Text != in.Code {
			t.Fatalf("decoded payload %q, want %q", decoded.Text, in.Code)
		}
		macro, ok := decoded.Metadata[zxinggo.MetadataPDF417ExtraMetadata].(*pdfdecoder.PDF417ResultMetadata)
		if !ok || macro.FileID != "001" || macro.SegmentIndex != index || macro.LastSegment != (index == 1) {
			t.Fatalf("unexpected decoded macro: %+v", macro)
		}
		if index == 0 && (macro.FileName != "doc.txt" || macro.SegmentCount != 2 || macro.Timestamp != 1700000000 || macro.Sender != "Alice" || macro.Addressee != "Bob" || macro.FileSize != 512 || macro.Checksum != 99) {
			t.Fatalf("unexpected decoded optional fields: %+v", macro)
		}
	}
}

func checkFixtureMacroInvalid(t *testing.T, in verdictInput) {
	spec, err := hex.DecodeString(in.TypeHex)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseType2D(string(spec)); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
}

func checkNegativeFixturePadding(t *testing.T, in verdictInput) {
	if _, err := New1D(Padding(in.Padding)); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
}

func checkUPCJPEGFixture(t *testing.T, in verdictInput) {
	typ, err := ParseType1D(in.Type)
	if err != nil {
		t.Fatal(err)
	}
	g, err := New1D(BarWidth(in.W), Height(in.H), ShowCode(true))
	if err != nil {
		t.Fatal(err)
	}
	data, err := g.JPEG(in.Code, typ)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 190 || img.Bounds().Dy() != 44 {
		t.Fatalf("JPEG bounds = %v, want 190 × 44", img.Bounds())
	}
	left, right := 190, -1
	for y := 33; y < 44; y++ {
		for x := 0; x < 190; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				left = min(left, x)
				right = max(right, x)
			}
		}
	}
	if right-left < 70 || left+right < 185 || left+right > 195 {
		t.Fatalf("expected a single centered label, got dark pixels from %d to %d", left, right)
	}
}
