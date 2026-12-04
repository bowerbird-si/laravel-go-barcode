package barcode

import (
	"unicode/utf8"

	qr "github.com/krobertson/go-qr"
)

func encodeQR(code string, typ qrType) (Matrix, error) {
	segments, err := qrSegments(code)
	if err != nil {
		return Matrix{}, err
	}
	symbol, err := qr.EncodeSegments(segments, qr.Ecc(typ.level), 1, 40, -1, false)
	if err != nil {
		return Matrix{}, &CodeError{Type: "QRCODE", Offset: -1, Reason: "input exceeds QR capacity", cause: ErrDataTooLong}
	}
	size := symbol.GetSize()
	m := Matrix{typ: typ, width: size, height: size, modules: make([]bool, size*size)}
	for y := range size {
		for x := range size {
			m.modules[y*size+x] = symbol.GetModule(x, y)
		}
	}
	return m, nil
}

func qrSegments(code string) ([]*qr.QrSegment, error) {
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
	if eci == 0 {
		return qr.MakeSegments(code)
	}
	prefix, err := qr.MakeEci(eci)
	if err != nil {
		return nil, err
	}
	data, err := qr.MakeBytes([]byte(code))
	if err != nil {
		return nil, err
	}
	return []*qr.QrSegment{prefix, data}, nil
}
