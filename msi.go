package barcode

import "strings"

func encodeMSI(code string, typ Type1D) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(typ, -1, "empty input")
	}
	const alphabet = "0123456789ABCDEF"
	values := make([]int, 0, len(code)+2)
	for i := range len(code) {
		value := strings.IndexByte(alphabet, code[i])
		if value < 0 {
			return Bars{}, invalidCode(typ, i, "expected an uppercase hexadecimal digit")
		}
		values = append(values, value)
	}
	if typ == MSIPlus {
		sum := 0
		for i, value := range values {
			sum += value * (2 + (len(values)-1-i)%6)
		}
		check := (11 - sum%11) % 11
		if check == 10 {
			values = append(values, 1, 0)
		} else {
			values = append(values, check)
		}
	}
	b := Bars{typ: typ, code: code, rows: 1, elements: make([]Element, 0, 8*len(values)+5)}
	b.add(2, 0, 1, true)
	b.add(1, 0, 1, false)
	for _, value := range values {
		for bit := 8; bit > 0; bit >>= 1 {
			if value&bit != 0 {
				b.add(2, 0, 1, true)
				b.add(1, 0, 1, false)
			} else {
				b.add(1, 0, 1, true)
				b.add(2, 0, 1, false)
			}
		}
	}
	b.add(1, 0, 1, true)
	b.add(2, 0, 1, false)
	b.add(1, 0, 1, true)
	return b, nil
}
