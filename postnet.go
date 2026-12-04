package barcode

func encodePostnet(code string, typ Type1D) (Bars, error) {
	digits := make([]byte, 0, len(code)+1)
	sum := 0
	for i := range len(code) {
		d := code[i]
		switch {
		case d == '-' || d == ' ':
			continue
		case d < '0' || d > '9':
			return Bars{}, invalidCode(typ, i, "expected a decimal digit, hyphen or space")
		}
		digits = append(digits, d-'0')
		sum += int(d - '0')
	}
	if len(digits) == 0 {
		return Bars{}, invalidCode(typ, -1, "empty postal data")
	}
	digits = append(digits, byte((10-sum%10)%10))
	// USPS POSTNET: 7, 4, 2, 1, 0 are the values of the five positions.
	// Two tall bars represent their digit by addition, except 7 + 4 represents zero.
	patterns := [10]byte{0b11000, 0b00011, 0b00101, 0b00110, 0b01001, 0b01010, 0b01100, 0b10001, 0b10010, 0b10100}
	b := Bars{typ: typ, code: code, rows: 2, elements: make([]Element, 0, 10*len(digits)+3)}
	b.add(1, 0, 2, true)
	b.add(1, 0, 2, false)
	for _, d := range digits {
		for mask := byte(16); mask > 0; mask >>= 1 {
			tall := (patterns[d]&mask != 0) != (typ == PLANET)
			if tall {
				b.add(1, 0, 2, true)
			} else {
				b.add(1, 1, 1, true)
			}
			b.add(1, 0, 2, false)
		}
	}
	b.add(1, 0, 2, true)
	return b, nil
}
