package barcode

import (
	"fmt"
	"strings"
)

// ErrCheckDigit indicates a supplied digit that does not match the computed digit.
var ErrCheckDigit = fmt.Errorf("wrong barcode check digit: %w", ErrInvalidCode)

// CheckDigitError reports the expected and supplied retail check digits.
type CheckDigitError struct {
	Type               string
	Expected, Supplied int
}

func (e *CheckDigitError) Error() string {
	return fmt.Sprintf("%s: check digit %d, expected %d", e.Type, e.Supplied, e.Expected)
}

// Unwrap returns ErrCheckDigit.
func (e *CheckDigitError) Unwrap() error { return ErrCheckDigit }

var retailA = [...]string{"0001101", "0011001", "0010011", "0111101", "0100011", "0110001", "0101111", "0111011", "0110111", "0001011"}
var retailEAN13Parity = [...]string{"AAAAAA", "AABABB", "AABBAB", "AABBBA", "ABAABB", "ABBAAB", "ABBBAA", "ABABAB", "ABABBA", "ABBABA"}
var retailEAN5Parity = [...]string{"BBAAA", "BABAA", "BAABA", "BAAAB", "ABBAA", "AABBA", "AAABB", "ABABA", "ABAAB", "AABAB"}
var retailUPCEParity = [...]string{"BBBAAA", "BBABAA", "BBAABA", "BBAAAB", "BABBAA", "BAABBA", "BAAABB", "BABABA", "BABAAB", "BAABAB"}

func encodeRetail(code string, typ Type1D) (Bars, error) {
	maxLength := 0
	switch typ {
	case EAN2:
		maxLength = 2
	case EAN5:
		maxLength = 5
	case EAN8:
		maxLength = 8
	case EAN13:
		maxLength = 13
	case UPCA:
		maxLength = 12
	case UPCE:
		maxLength = 6
	}
	if len(code) == 0 || len(code) > maxLength {
		return Bars{}, invalidCode(typ, -1, "invalid retail code length")
	}
	for i := range len(code) {
		if code[i] < '0' || code[i] > '9' {
			return Bars{}, invalidCode(typ, i, "expected a decimal digit")
		}
	}
	b := Bars{typ: typ, code: code, rows: 11}
	switch typ {
	case EAN2, EAN5:
		b.rows = 1
		digits := strings.Repeat("0", maxLength-len(code)) + code
		var parity string
		if typ == EAN2 {
			number := 10*int(digits[0]-'0') + int(digits[1]-'0')
			parity = [...]string{"AA", "AB", "BA", "BB"}[number%4]
		} else {
			sum := 0
			for i := range len(digits) {
				sum += int(digits[i]-'0') * (3 + 6*(i%2))
			}
			parity = retailEAN5Parity[sum%10]
		}
		b.addRetailBits("1011", false)
		for i := range len(digits) {
			if i > 0 {
				b.addRetailBits("01", false)
			}
			b.addRetailDigit(digits[i], parity[i])
		}
	case UPCE:
		digits := strings.Repeat("0", 6-len(code)) + code
		check := retailCheck(expandUPCE(digits))
		b.retailDigits = "0" + digits + string(byte('0'+check))
		b.addRetailBits("101", true)
		for i := range len(digits) {
			b.addRetailDigit(digits[i], retailUPCEParity[check][i])
		}
		b.addRetailBits("010101", true)
	default:
		digits := code
		if len(code) == maxLength {
			digits = code[:len(code)-1]
		}
		digits = strings.Repeat("0", maxLength-1-len(digits)) + digits
		check := retailCheck(digits)
		if len(code) == maxLength && int(code[len(code)-1]-'0') != check {
			return Bars{}, &CheckDigitError{Type: typ.String(), Expected: check, Supplied: int(code[len(code)-1] - '0')}
		}
		digits += string(byte('0' + check))
		b.retailDigits = digits
		parity := "AAAA"
		if typ == UPCA {
			digits = "0" + digits
		}
		if typ != EAN8 {
			parity = retailEAN13Parity[digits[0]-'0']
			digits = digits[1:]
		}
		b.addRetailBits("101", true)
		for i := range len(parity) {
			b.addRetailDigit(digits[i], parity[i])
		}
		b.addRetailBits("01010", true)
		for i := len(parity); i < len(digits); i++ {
			b.addRetailDigit(digits[i], 'C')
		}
		b.addRetailBits("101", true)
	}
	return b, nil
}

func retailCheck(digits string) int {
	sum := 0
	for i := range len(digits) {
		sum += int(digits[i]-'0') * (3 - 2*((len(digits)-1-i)%2))
	}
	return (10 - sum%10) % 10
}

func expandUPCE(digits string) string {
	switch digits[5] {
	case '0', '1', '2':
		return "0" + digits[:2] + digits[5:] + "0000" + digits[2:5]
	case '3':
		return "0" + digits[:3] + "00000" + digits[3:5]
	case '4':
		return "0" + digits[:4] + "00000" + digits[4:5]
	default:
		return "0" + digits[:5] + "0000" + digits[5:]
	}
}

func (b *Bars) addRetailDigit(digit, parity byte) {
	pattern := retailA[digit-'0']
	if parity == 'A' {
		b.addRetailBits(pattern, false)
		return
	}
	var bits [7]byte
	for i := range bits {
		j := i
		if parity == 'B' {
			j = len(bits) - 1 - i
		}
		bits[i] = '0' + '1' - pattern[j]
	}
	b.addRetailBits(string(bits[:]), false)
}

func (b *Bars) addRetailBits(bits string, guard bool) {
	height := b.rows
	if !guard && b.rows == 11 {
		height = 7
	}
	for start := 0; start < len(bits); {
		end := start + 1
		for end < len(bits) && bits[end] == bits[start] {
			end++
		}
		dark := bits[start] == '1'
		b.add(end-start, 0, height, dark)
		b.elements[len(b.elements)-1].Guard = guard && dark
		start = end
	}
}
