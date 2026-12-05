package barcode

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	zxing "github.com/ericlevine/zxinggo"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func TestMatrixFixturePayloads(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/cases/2d.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		ID    string
		Input struct {
			Code, Type string
			CodeHex    string `json:"code_hex"`
		}
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Input.Type == "" {
			continue
		}
		t.Run(entry.ID, func(t *testing.T) {
			code := entry.Input.Code
			if h := entry.Input.CodeHex; h != "" {
				raw, err := hex.DecodeString(h)
				if err != nil {
					t.Fatal(err)
				}
				code = string(raw)
			}
			typ, err := ParseType2D(entry.Input.Type)
			if err != nil {
				t.Fatal(err)
			}
			fields := strings.Split(entry.Input.Type, ",")
			switch strings.ToUpper(fields[0]) {
			case "PDF417":
				res := decodePDF417(t, code, typ)
				if res.Text != expectedMatrixReaderText(code) {
					t.Fatalf("payload = %q, want %q", res.Text, code)
				}
				// The automatic fixture messages fit the level-2 recommendation.
				wantECC := "2"
				if len(fields) > 2 && fields[2] != "" && fields[2] != "-1" {
					wantECC = fields[2]
				}
				if got := fmt.Sprint(res.Metadata[zxing.MetadataErrorCorrectionLevel]); got != wantECC {
					t.Fatalf("ECC = %q, want %q", got, wantECC)
				}
			case "QRCODE":
				decoded := decodeGoZXingMatrix(t, code, typ, qrcode.NewQRCodeReader())
				if decoded.GetText() != expectedMatrixReaderText(code) {
					t.Fatalf("payload = %q, want %q", decoded.GetText(), code)
				}
				wantECC := "L"
				if len(fields) > 1 && fields[1] != "" {
					wantECC = strings.ToUpper(fields[1])
				}
				if got := fmt.Sprint(decoded.GetResultMetadata()[gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL]); got != wantECC {
					t.Fatalf("ECC = %q, want %q", got, wantECC)
				}
				if segments, ok := decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte); ok && !bytes.Equal(bytes.Join(segments, nil), []byte(code)) {
					t.Fatalf("QR byte payload = %x, want %x", segments, code)
				}
			case "DATAMATRIX":
				decoded := decodeGoZXingMatrix(t, code, typ, datamatrix.NewDataMatrixReader())
				eci := byte(0)
				for i := range len(code) {
					if code[i] >= 128 {
						eci = 3
						if utf8.ValidString(code) {
							eci = 26
						}
						break
					}
				}
				if eci == 0 {
					if decoded.GetText() != code {
						t.Fatalf("payload = %q, want %q", decoded.GetText(), code)
					}
					return
				}
				segments, ok := decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
				if !bytes.HasPrefix(decoded.GetRawBytes(), []byte{241, eci + 1, 231}) || !ok || !bytes.Equal(bytes.Join(segments, nil), []byte(code)) {
					t.Fatalf("incorrect ECI or byte payload for assignment %d", eci)
				}
			default:
				t.Fatalf("unexpected fixture type %q", fields[0])
			}
		})
	}
}

func decodeGoZXingMatrix(t *testing.T, code string, typ Type2D, reader gozxing.Reader) *gozxing.Result {
	t.Helper()
	matrix, err := (Generator2D{}).Encode(code, typ)
	if err != nil {
		t.Fatal(err)
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(matrixTestImage(matrix))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := reader.Decode(bmp, nil)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func expectedMatrixReaderText(code string) string {
	if utf8.ValidString(code) {
		return code
	}
	var out strings.Builder
	for i := range len(code) {
		out.WriteRune(rune(code[i]))
	}
	return out.String()
}
