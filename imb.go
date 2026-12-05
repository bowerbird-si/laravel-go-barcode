package barcode

import (
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// USPS-B-3200 Appendix D mapping via Zint backend/imail.c at 0ae2739546f26b93.
// BSD-3-Clause (see NOTICE).
var imbBarPositions = [...]uint8{
	67, 6, 78, 16, 86, 95, 34, 40, 45, 113,
	117, 121, 62, 87, 18, 104, 41, 76, 57, 119,
	115, 72, 97, 2, 127, 26, 105, 35, 122, 52,
	114, 7, 24, 82, 68, 63, 94, 44, 77, 112,
	70, 100, 39, 30, 107, 15, 125, 85, 10, 65,
	54, 88, 20, 106, 46, 66, 8, 116, 29, 61,
	99, 80, 90, 37, 123, 51, 25, 84, 129, 56,
	4, 109, 96, 28, 36, 47, 11, 71, 33, 102,
	21, 9, 17, 49, 124, 79, 64, 91, 42, 69,
	53, 60, 14, 1, 27, 103, 126, 75, 89, 50,
	120, 19, 32, 110, 92, 111, 130, 59, 31, 12,
	81, 43, 55, 5, 74, 22, 101, 128, 58, 118,
	48, 108, 38, 98, 93, 23, 83, 13, 73, 3,
}

var imbCharacters = append(imbCharacterTable(5), imbCharacterTable(2)...)

func imbCharacterTable(bitCount int) []uint16 {
	var pairs, palindromes []uint16
	for value := uint16(0); value < 8192; value++ {
		if bits.OnesCount16(value) != bitCount {
			continue
		}
		reverse := bits.Reverse16(value) >> 3
		switch {
		case value < reverse:
			pairs = append(pairs, value, reverse)
		case value == reverse:
			palindromes = append(palindromes, value)
		}
	}
	for i := len(palindromes) - 1; i >= 0; i-- {
		pairs = append(pairs, palindromes[i])
	}
	return pairs
}

func encodeIMB(code string) (Bars, error) {
	tracking, route, separator := strings.Cut(code, "-")
	if len(tracking) != 20 {
		return Bars{}, invalidCode(IMB, -1, "expected 20 tracking digits")
	}
	if separator && len(route) != 5 && len(route) != 9 && len(route) != 11 {
		return Bars{}, invalidCode(IMB, -1, "expected 5, 9 or 11 routing digits")
	}
	for i := range len(code) {
		if separator && i == 20 {
			continue
		}
		if !asciiDigit(code[i]) {
			return Bars{}, invalidCode(IMB, i, "expected a decimal digit")
		}
	}
	if tracking[1] > '4' {
		return Bars{}, invalidCode(IMB, 1, "barcode identifier digit exceeds 4")
	}
	var zipOffset int64
	switch len(route) {
	case 5:
		zipOffset = 1
	case 9:
		zipOffset = 100001
	case 11:
		zipOffset = 1000100001
	}
	zip, _ := strconv.ParseInt(route, 10, 64)
	value := big.NewInt(zip + zipOffset)
	var factor, digit big.Int
	for i := range len(tracking) {
		base := int64(10)
		if i == 1 {
			base = 5
		}
		value.Mul(value, factor.SetInt64(base))
		value.Add(value, digit.SetInt64(int64(tracking[i]-'0')))
	}
	frame := imbCRC(value)
	var words [10]int
	for i := len(words) - 1; i > 0; i-- {
		base := int64(1365)
		if i == 9 {
			base = 636
		}
		value.QuoRem(value, factor.SetInt64(base), &digit)
		words[i] = int(digit.Int64())
	}
	words[0] = int(value.Int64()) + int(frame>>10)*659
	words[9] *= 2
	var mapped [130]bool
	for i, word := range words {
		ch := imbCharacters[word]
		if frame&(1<<i) != 0 {
			ch ^= 0x1fff
		}
		for bit := range 13 {
			mapped[imbBarPositions[i*13+bit]-1] = ch&(1<<bit) != 0
		}
	}
	b := Bars{typ: IMB, code: code, rows: 3, elements: make([]Element, 0, 130)}
	for i := range 65 {
		state := byte('0')
		if !mapped[i] {
			state++
		}
		if !mapped[i+65] {
			state += 2
		}
		b.addPostalState(state, i < 64)
	}
	return b, nil
}

func imbCRC(value *big.Int) uint16 {
	const polynomial = 0xf35
	crc := uint16(0x7ff)
	for i := 101; i >= 0; i-- {
		feedback := uint16(value.Bit(i)) ^ ((crc >> 10) & 1)
		crc = ((crc << 1) ^ (feedback * polynomial)) & 0x7ff
	}
	return crc
}
