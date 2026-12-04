package barcode

func encodePharma(code string, typ Type1D) (Bars, error) {
	minimum, maximum, base, gap, rows := 3, 131070, 2, 2, 1
	if typ == Pharma2T {
		minimum, maximum, base, gap, rows = 4, 64570080, 3, 1, 2
	}
	value := 0
	for i := range len(code) {
		d := code[i]
		if d < '0' || d > '9' {
			return Bars{}, invalidCode(typ, i, "expected a decimal digit")
		}
		value = value*10 + int(d-'0')
		if value > maximum {
			return Bars{}, invalidCode(typ, -1, "value outside the Pharmacode range")
		}
	}
	if value < minimum {
		return Bars{}, invalidCode(typ, -1, "value outside the Pharmacode range")
	}

	// The digits are bijective base 2 or 3, so each remainder is in [1, base].
	var digits [16]int
	count := 0
	for value > 0 {
		digits[count] = (value-1)%base + 1
		value = (value - 1) / base
		count++
	}
	b := Bars{typ: typ, code: code, rows: rows, elements: make([]Element, 0, 2*count-1)}
	for i := count - 1; i >= 0; i-- {
		digit := digits[i]
		switch {
		case typ == Pharma:
			b.add(2*digit-1, 0, 1, true)
		case digit == 3:
			b.add(1, 0, 2, true)
		default:
			b.add(1, 2-digit, 1, true)
		}
		if i > 0 {
			b.add(gap, 0, rows, false)
		}
	}
	return b, nil
}
