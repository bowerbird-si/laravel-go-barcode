package barcode

import "strings"

// Code 93 symbol widths from Zint backend/code.c at 0ae2739546f26b93.
// BSD-3-Clause (see NOTICE).
var code93Widths = [...]string{
	"131112",
	"111213",
	"111312",
	"111411",
	"121113",
	"121212",
	"121311",
	"111114",
	"131211",
	"141111",
	"211113",
	"211212",
	"211311",
	"221112",
	"221211",
	"231111",
	"112113",
	"112212",
	"112311",
	"122112",
	"132111",
	"111123",
	"111222",
	"111321",
	"121122",
	"131121",
	"212112",
	"212211",
	"211122",
	"211221",
	"221121",
	"222111",
	"112122",
	"112221",
	"122121",
	"123111",
	"121131",
	"311112",
	"311211",
	"321111",
	"112131",
	"113121",
	"211131",
	"121221",
	"312111",
	"311121",
	"122211",
}

func encodeCode93(code string) (Bars, error) {
	values := make([]int, 0, 2*len(code)+2)
	for i := range len(code) {
		c := code[i]
		if c >= 128 {
			return Bars{}, invalidCode(C93, i, "expected a Full ASCII byte")
		}
		first, second := code39ASCII(c)
		if second == 0 {
			values = append(values, strings.IndexByte(code39Alphabet, first))
			continue
		}
		values = append(values, 43+strings.IndexByte("$%/+", first), strings.IndexByte(code39Alphabet, second))
	}
	values = append(values, code93Check(values, 20))
	values = append(values, code93Check(values, 15))
	b := Bars{typ: C93, code: code, rows: 1, elements: make([]Element, 0, 6*len(values)+13)}
	b.addWidths("111141")
	for _, value := range values {
		b.addWidths(code93Widths[value])
	}
	b.addWidths("1111411")
	return b, nil
}
func code93Check(values []int, cycle int) int {
	sum := 0
	for i, value := range values {
		sum += value * (1 + (len(values)-1-i)%cycle)
	}
	return sum % 47
}
