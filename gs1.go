package barcode

import "strings"

func encodeGS1(code string) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(GS1128, -1, "empty input")
	}
	words := []int{subsetC.start(), 102}
	active := subsetC
	for offset := 0; offset < len(code); {
		if code[offset] != '(' {
			return Bars{}, invalidCode(GS1128, offset, "expected an application identifier")
		}
		close := strings.IndexByte(code[offset+1:], ')')
		if close <= 0 {
			return Bars{}, invalidCode(GS1128, offset, "malformed application identifier")
		}
		close += offset + 1
		ai := code[offset+1 : close]
		for i := range len(ai) {
			if !asciiDigit(ai[i]) {
				return Bars{}, invalidCode(GS1128, offset+1+i, "expected a decimal digit in the application identifier")
			}
		}
		size, ok := gs1Lengths[ai]
		if !ok {
			return Bars{}, invalidCode(GS1128, offset+1, "unknown application identifier")
		}
		end := len(code)
		if next := strings.IndexByte(code[close+1:], '('); next >= 0 {
			end = close + 1 + next
		}
		value := code[close+1 : end]
		if len(value) < size.low || len(value) > size.high {
			return Bars{}, invalidCode(GS1128, close+1, "application identifier value has the wrong length")
		}
		for i := range len(value) {
			if value[i] < 32 || value[i] > 126 {
				return Bars{}, invalidCode(GS1128, close+1+i, "expected printable ASCII")
			}
		}
		plain := ai + value
		for i := 0; i < len(plain); i += 2 {
			piece := plain[i:min(len(plain), i+2)]
			target := subsetB
			if len(piece) == 2 && asciiDigit(piece[0]) && asciiDigit(piece[1]) {
				target = subsetC
			}
			if target != active {
				words = append(words, target.latch())
				active = target
			}
			if target == subsetC {
				words = appendCode128Pairs(words, piece)
			} else {
				for j := range len(piece) {
					words = append(words, int(piece[j])-32)
				}
			}
		}
		if size.variable && end < len(code) {
			words = append(words, 102)
		}
		offset = end
	}
	return code128Symbol(words, code, GS1128), nil
}
