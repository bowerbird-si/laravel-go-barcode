package barcode

// Each digit has two wide positions among five. The positions are the
// standard Industrial and Interleaved patterns documented in SPEC.md §2.
var twoOfFivePatterns = [...]byte{
	0b00110, 0b10001, 0b01001, 0b11000, 0b00101,
	0b10100, 0b01100, 0b00011, 0b10010, 0b01010,
}

func encodeTwoOfFive(code string, typ Type1D) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(typ, -1, "empty input")
	}
	sum := 0
	for i := range len(code) {
		digit := code[i] - '0'
		if digit > 9 {
			return Bars{}, invalidCode(typ, i, "expected a decimal digit")
		}
		sum += int(digit) * (3 - 2*(i%2))
	}
	digits := code
	if typ == I25Plus || typ == S25Plus {
		digits += string(byte('0' + (10-sum%10)%10))
	}
	if len(digits)%2 == 1 {
		digits = "0" + digits
	}
	b := Bars{typ: typ, code: code, rows: 1}
	if typ == S25 || typ == S25Plus {
		b.elements = make([]Element, 0, 10*len(digits)+11)
		b.addWidths("212111")
		for i := range len(digits) {
			pattern := twoOfFivePatterns[digits[i]-'0']
			for mask := byte(16); mask > 0; mask >>= 1 {
				b.add(twoOfFiveWidth(pattern, mask, 3), 0, 1, true)
				b.add(1, 0, 1, false)
			}
		}
		b.addWidths("21112")
		return b, nil
	}
	b.elements = make([]Element, 0, 5*len(digits)+8)
	b.addWidths("1111")
	for i := 0; i < len(digits); i += 2 {
		bars, spaces := twoOfFivePatterns[digits[i]-'0'], twoOfFivePatterns[digits[i+1]-'0']
		for mask := byte(16); mask > 0; mask >>= 1 {
			b.add(twoOfFiveWidth(bars, mask, 2), 0, 1, true)
			b.add(twoOfFiveWidth(spaces, mask, 2), 0, 1, false)
		}
	}
	b.addWidths("2111")
	return b, nil
}

func twoOfFiveWidth(pattern, mask byte, wide int) int {
	if pattern&mask != 0 {
		return wide
	}
	return 1
}

func (b *Bars) addWidths(widths string) {
	for i := range len(widths) {
		b.add(int(widths[i]-'0'), 0, 1, i%2 == 0)
	}
}
