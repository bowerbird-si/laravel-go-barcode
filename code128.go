package barcode

// Code 128 widths from Zint backend/code128.c at 0ae2739546f26b93.
// BSD-3-Clause (see NOTICE).
var code128Widths = [...]string{
	"212222",
	"222122",
	"222221",
	"121223",
	"121322",
	"131222",
	"122213",
	"122312",
	"132212",
	"221213",
	"221312",
	"231212",
	"112232",
	"122132",
	"122231",
	"113222",
	"123122",
	"123221",
	"223211",
	"221132",
	"221231",
	"213212",
	"223112",
	"312131",
	"311222",
	"321122",
	"321221",
	"312212",
	"322112",
	"322211",
	"212123",
	"212321",
	"232121",
	"111323",
	"131123",
	"131321",
	"112313",
	"132113",
	"132311",
	"211313",
	"231113",
	"231311",
	"112133",
	"112331",
	"132131",
	"113123",
	"113321",
	"133121",
	"313121",
	"211331",
	"231131",
	"213113",
	"213311",
	"213131",
	"311123",
	"311321",
	"331121",
	"312113",
	"312311",
	"332111",
	"314111",
	"221411",
	"431111",
	"111224",
	"111422",
	"121124",
	"121421",
	"141122",
	"141221",
	"112214",
	"112412",
	"122114",
	"122411",
	"142112",
	"142211",
	"241211",
	"221114",
	"413111",
	"241112",
	"134111",
	"111242",
	"121142",
	"121241",
	"114212",
	"124112",
	"124211",
	"411212",
	"421112",
	"421211",
	"212141",
	"214121",
	"412121",
	"111143",
	"111341",
	"131141",
	"114113",
	"114311",
	"411113",
	"411311",
	"113141",
	"114131",
	"311141",
	"411131",
	"211412",
	"211214",
	"211232",
}

type code128Subset uint8

const (
	subsetA code128Subset = iota
	subsetB
	subsetC
)

func (s code128Subset) start() int { return 103 + int(s) }
func (s code128Subset) latch() int { return 101 - int(s) }

func encodeCode128(code string, typ Type1D) (Bars, error) {
	words := make([]int, 0, len(code)*2+1)
	switch typ {
	case C128A, C128B:
		s := subsetA
		if typ == C128B {
			s = subsetB
		}
		words = append(words, s.start())
		for i := range len(code) {
			value, ok := code128Value(code[i], s)
			if !ok {
				return Bars{}, invalidCode(typ, i, "byte outside the selected Code 128 subset")
			}
			words = append(words, value)
		}
	case C128C:
		words = append(words, subsetC.start())
		i := 0
		if len(code) > 0 && code[0] == 0xf1 {
			words = append(words, 102)
			i++
		}
		for j := i; j < len(code); j++ {
			if !asciiDigit(code[j]) {
				return Bars{}, invalidCode(typ, j, "expected a decimal digit")
			}
		}
		if (len(code)-i)%2 != 0 {
			return Bars{}, invalidCode(typ, -1, "expected an even number of digits")
		}
		words = appendCode128Pairs(words, code[i:])
	default:
		for i := range len(code) {
			c := code[i]
			if c >= 128 && (c < 0xf1 || c > 0xf4) {
				return Bars{}, invalidCode(typ, i, "byte outside the Code 128 alphabet")
			}
		}
		var err error
		words, err = automaticCode128(words, code)
		if err != nil {
			return Bars{}, err
		}
	}
	return code128Symbol(words, code, typ), nil
}

func asciiDigit(c byte) bool { return c >= '0' && c <= '9' }
func digitRun(code string, i int) int {
	j := i
	for j < len(code) && asciiDigit(code[j]) {
		j++
	}
	return j - i
}
func appendCode128Pairs(words []int, digits string) []int {
	for i := 0; i < len(digits); i += 2 {
		words = append(words, int(digits[i]-'0')*10+int(digits[i+1]-'0'))
	}
	return words
}

func code128Value(c byte, s code128Subset) (int, bool) {
	switch c {
	case 0xf1:
		return 102, true
	case 0xf2:
		return 97, true
	case 0xf3:
		return 96, true
	case 0xf4:
		return s.latch(), true
	}
	if s == subsetA && c < 0x20 {
		return int(c) + 64, true
	}
	if c >= 0x20 && ((s == subsetA && c <= 0x5f) || (s == subsetB && c <= 0x7f)) {
		return int(c) - 32, true
	}
	return 0, false
}

func automaticCode128(words []int, code string) ([]int, error) {
	active := subsetB
	latched := false
	i := 0
	switch {
	case digitRun(code, 0) >= 4:
		active = subsetC
	case len(code) > 0 && code[0] < 32:
		active = subsetA
	case len(code) > 0 && code[0] >= 0xf1 && code[0] <= 0xf4 && digitRun(code, 1) >= 4:
		if code[0] != 0xf1 {
			return nil, invalidCode(C128, 0, "only FNC1 may precede a leading digit run")
		}
		active = subsetC
		i++
	}
	words = append(words, active.start())
	if i == 1 {
		words = append(words, 102)
	}
	for i < len(code) {
		if count := digitRun(code, i); count >= 4 {
			if active != subsetC {
				words = append(words, subsetC.latch())
				active = subsetC
				latched = false
			}
			end := i + count - count%2
			words = appendCode128Pairs(words, code[i:end])
			i = end
			continue
		}
		subsetFor := func(c byte) code128Subset {
			if c < 32 {
				return subsetA
			}
			if latched && active == subsetA && (c <= 0x5f || c >= 0xf1 && c <= 0xf4) {
				return subsetA
			}
			return subsetB
		}
		target := subsetFor(code[i])
		end := i + 1
		for end < len(code) && subsetFor(code[end]) == target && digitRun(code, end) < 4 {
			end++
		}

		if target != active {
			if active != subsetC && end == i+1 {
				words = append(words, 98)
			} else {
				words = append(words, target.latch())
				latched = latched || (active == subsetB && target == subsetA)
				active = target
			}
		}
		for ; i < end; i++ {
			value, _ := code128Value(code[i], target)
			words = append(words, value)
		}
	}
	return words, nil
}

func code128Symbol(words []int, code string, typ Type1D) Bars {
	b := Bars{typ: typ, code: code, rows: 1, elements: make([]Element, 0, 6*(len(words)+1)+11)}
	sum := 0
	for i, word := range words {
		b.addWidths(code128Widths[word])
		sum += max(1, i) * word
	}
	b.addWidths(code128Widths[sum%103])
	b.addWidths("23311120000")
	return b
}
