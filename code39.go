package barcode

import "strings"

const code39Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%"

// Code 39 symbol width table from Zint backend/code.c at 0ae2739546f26b93.
// BSD-3-Clause (see NOTICE). The wide modules are expressed at a 1:3 ratio.
var code39Widths = [...]string{
	"1113313111",
	"3113111131",
	"1133111131",
	"3133111111",
	"1113311131",
	"3113311111",
	"1133311111",
	"1113113131",
	"3113113111",
	"1133113111",
	"3111131131",
	"1131131131",
	"3131131111",
	"1111331131",
	"3111331111",
	"1131331111",
	"1111133131",
	"3111133111",
	"1131133111",
	"1111333111",
	"3111111331",
	"1131111331",
	"3131111311",
	"1111311331",
	"3111311311",
	"1131311311",
	"1111113331",
	"3111113311",
	"1131113311",
	"1111313311",
	"3311111131",
	"1331111131",
	"3331111111",
	"1311311131",
	"3311311111",
	"1331311111",
	"1311113131",
	"3311113111",
	"1331113111",
	"1313131111",
	"1313111311",
	"1311131311",
	"1113131311",
	"1311313111",
}

func encodeCode39(code string, typ Type1D) (Bars, error) {
	extended := typ == C39E || typ == C39EPlus
	b := Bars{typ: typ, code: code, rows: 1, elements: make([]Element, 0, 20*len(code)+30)}
	b.addWidths(code39Widths[43])
	checksum := 0
	for i := range len(code) {
		c := code[i]
		var first, second byte
		if extended {
			if c >= 128 {
				return Bars{}, invalidCode(typ, i, "expected a Full ASCII byte")
			}
			first, second = code39ASCII(c)
		} else {
			first = c
			if 'a' <= first && first <= 'z' {
				first -= 'a' - 'A'
			}
		}
		id := strings.IndexByte(code39Alphabet, first)
		if id < 0 {
			return Bars{}, invalidCode(typ, i, "character outside the Code 39 alphabet")
		}
		b.addWidths(code39Widths[id])
		checksum += id
		if second != 0 {
			id = strings.IndexByte(code39Alphabet, second)
			b.addWidths(code39Widths[id])
			checksum += id
		}
	}
	if typ == C39Plus || typ == C39EPlus {
		b.addWidths(code39Widths[checksum%43])
	}
	b.addWidths(code39Widths[43])
	return b, nil
}

func code39ASCII(c byte) (byte, byte) {
	switch {
	case c == 0:
		return '%', 'U'
	case c <= 26:
		return '$', 'A' + c - 1
	case c < 32:
		return '%', 'A' + c - 27
	case c == ' ' || c == '-' || c == '.' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z':
		return c, 0
	case c == ':':
		return '/', 'Z'
	case c <= '/':
		return '/', 'A' + c - '!'
	case c <= '?':
		return '%', 'F' + c - ';'
	case c == '@':
		return '%', 'V'
	case c <= '_':
		return '%', 'K' + c - '['
	case c == '`':
		return '%', 'W'
	case c <= 'z':
		return '+', 'A' + c - 'a'
	default:
		return '%', 'P' + c - '{'
	}
}
