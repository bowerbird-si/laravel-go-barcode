package barcode

import (
	"unicode/utf8"

	"github.com/faustbrian/go-barcode/datamatrix"
)

func encodeDataMatrix(code string, typ dataMatrixType) (Matrix, error) {
	eci := 0
	for i := range len(code) {
		if code[i] >= 128 {
			eci = 3
			if utf8.ValidString(code) {
				eci = 26
			}
			break
		}
	}
	encoded, err := datamatrix.Encode([]byte(code), datamatrix.Options{Shape: datamatrix.Square, QuietZone: 1, ECI: eci})
	if err != nil {
		return Matrix{}, &CodeError{Type: "DATAMATRIX", Offset: -1, Reason: "input exceeds Data Matrix capacity", cause: ErrDataTooLong}
	}
	source := encoded.Logical().Matrix()
	side := source.Width() - 2
	m := Matrix{typ: typ, width: side, height: side, modules: make([]bool, side*side)}
	for y := range side {
		for x := range side {
			m.modules[y*side+x] = source.At(x+1, y+1)
		}
	}
	return m, nil
}
