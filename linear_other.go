package barcode

import "strings"

// Patterns from Zint backend/codabar.c at 0ae2739546f26b93 (BSD-3-Clause, see NOTICE).
var codabarWidths = [...]string{
	"11111221",
	"11112211",
	"11121121",
	"22111111",
	"11211211",
	"21111211",
	"12111121",
	"12112111",
	"12211111",
	"21121111",
	"11122111",
	"11221111",
	"21112121",
	"21211121",
	"21212111",
	"11212121",
	"11221211",
	"12121121",
	"11121221",
	"11122211",
}

// Patterns from Zint backend/code11.c at 0ae2739546f26b93 (BSD-3-Clause, see NOTICE).
var code11Widths = [...]string{
	"111121",
	"211121",
	"121121",
	"221111",
	"112121",
	"212111",
	"122111",
	"111221",
	"211211",
	"211111",
	"112111",
	"112211",
}

// Patterns from Zint backend/postal.c at 0ae2739546f26b93 (BSD-3-Clause, see NOTICE).
var royalStates = [...]string{
	"3300",
	"3210",
	"3201",
	"2310",
	"2301",
	"2211",
	"3120",
	"3030",
	"3021",
	"2130",
	"2121",
	"2031",
	"3102",
	"3012",
	"3003",
	"2112",
	"2103",
	"2013",
	"1320",
	"1230",
	"1221",
	"0330",
	"0321",
	"0231",
	"1302",
	"1212",
	"1203",
	"0312",
	"0303",
	"0213",
	"1122",
	"1032",
	"1023",
	"0132",
	"0123",
	"0033",
}

func encodeCodabar(code string) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(Codabar, -1, "empty input")
	}
	const alphabet = "0123456789-$:/.+ABCD"
	b := Bars{typ: Codabar, code: code, rows: 1, elements: make([]Element, 0, 8*(len(code)+2))}
	for i := range len(code) {
		c := code[i]
		if c >= 'a' && c <= 'd' {
			c -= 'a' - 'A'
		}
		id := strings.IndexByte(alphabet, c)
		delimiter := id >= 16
		if id < 0 || delimiter && i > 0 && i < len(code)-1 {
			return Bars{}, invalidCode(Codabar, i, "invalid Codabar character or delimiter position")
		}
		if i == 0 && !delimiter {
			b.addWidths(codabarWidths[16])
		}
		b.addWidths(codabarWidths[id])
		if i == len(code)-1 && (!delimiter || i == 0) {
			b.addWidths(codabarWidths[16])
		}
	}
	return b, nil
}

func encodeCode11(code string) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(Code11, -1, "empty input")
	}
	values := make([]int, 0, len(code)+2)
	for i := range len(code) {
		value := strings.IndexByte("0123456789-", code[i])
		if value < 0 {
			return Bars{}, invalidCode(Code11, i, "expected a decimal digit or hyphen")
		}
		values = append(values, value)
	}
	values = append(values, code11Check(values, 10))
	if len(code) > 10 {
		values = append(values, code11Check(values, 9))
	}
	b := Bars{typ: Code11, code: code, rows: 1, elements: make([]Element, 0, 6*(len(values)+2))}
	b.addWidths(code11Widths[11])
	for _, value := range values {
		b.addWidths(code11Widths[value])
	}
	b.addWidths(code11Widths[11])
	return b, nil
}

func code11Check(values []int, cycle int) int {
	total := 0
	for i, v := range values {
		total += v * (1 + (len(values)-1-i)%cycle)
	}
	return total % 11
}

func encodeRoyalMail(code string, typ Type1D) (Bars, error) {
	if code == "" {
		return Bars{}, invalidCode(typ, -1, "empty input")
	}
	b := Bars{typ: typ, code: code, rows: 3, elements: make([]Element, 0, 8*len(code)+12)}
	if typ == RMS4CC {
		b.addPostalState('1', true)
	}
	var upper, lower int
	for i := range len(code) {
		c := code[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		index := strings.IndexByte("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ", c)
		if index < 0 {
			return Bars{}, invalidCode(typ, i, "expected an ASCII letter or digit")
		}
		for _, state := range []byte(royalStates[index]) {
			b.addPostalState(state, true)
		}
		upper += index/6 + 1
		lower += index%6 + 1
	}
	if typ == RMS4CC {
		check := 6*((upper+5)%6) + (lower+5)%6
		for _, state := range []byte(royalStates[check]) {
			b.addPostalState(state, true)
		}
		b.addPostalState('0', false)
	}
	return b, nil
}

func (b *Bars) addPostalState(state byte, gap bool) {
	const y = "0011"
	const h = "3221"
	b.add(1, int(y[state-'0']-'0'), int(h[state-'0']-'0'), true)
	if gap {
		b.add(1, 0, 3, false)
	}
}
