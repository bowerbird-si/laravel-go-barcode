package barcode

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func TestSupplementaryLinearReadback(t *testing.T) {
	for _, c := range []struct {
		kind        Type1D
		input, want string
		decode      func(*testing.T, Bars) string
	}{
		{S25, "12345", "012345", readStandardTwoOfFive},
		{S25Plus, "12345", "123457", readStandardTwoOfFive},
		{MSI, "0129AF", "0129AF", readMSI},
		{MSIPlus, "6", "610", readMSI},
		{POSTNET, "90210", "902108", readPostnet},
		{PLANET, "90210", "902108", readPostnet},
		{RMS4CC, "AB12", "AB12X", readRoyalMail},
		{KIX, "AB12", "AB12", readRoyalMail},
		{IMB, "01234567094987654321-01234567891", "01234567094987654321-01234567891", readIntelligentMail},
		{Code11, "123-4567890", "123-456789000", readCode11},
		{EAN2, "24", "24", readEANAddon},
		{EAN5, "12345", "12345", readEANAddon},
	} {
		t.Run(c.kind.String(), func(t *testing.T) {
			bars, err := (Generator1D{}).Encode(c.input, c.kind)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.decode(t, bars); got != c.want {
				t.Fatalf("decoded %q, want %q", got, c.want)
			}
		})
	}
}

func readStandardTwoOfFive(t *testing.T, b Bars) string {
	t.Helper()
	var result strings.Builder
	const alphabet = "0123456789"
	patterns := []string{"11331", "31113", "13113", "33111", "11313", "31311", "13311", "11133", "31131", "13131"}
	for start := 6; start < b.Len()-5; start += 10 {
		var widths [5]byte
		for i := range widths {
			widths[i] = byte(b.Element(start+i*2).Width) + '0'
		}
		value := -1
		for i, p := range patterns {
			if p == string(widths[:]) {
				value = i
				break
			}
		}
		if value < 0 {
			t.Fatalf("unknown Industrial 2 of 5 digit %s", widths)
		}
		result.WriteByte(alphabet[value])
	}
	return result.String()
}

func readMSI(t *testing.T, b Bars) string {
	t.Helper()
	const alphabet = "0123456789ABCDEF"
	var result strings.Builder
	for index := 2; index < b.Len()-3; index += 8 {
		n := 0
		for bit := range 4 {
			dark, light := b.Element(index+bit*2), b.Element(index+bit*2+1)
			if dark.Width+light.Width != 3 || !dark.Dark || light.Dark {
				t.Fatal("invalid MSI pair")
			}
			n = n*2 + (dark.Width - 1)
		}
		result.WriteByte(alphabet[n])
	}
	return result.String()
}

func readPostnet(t *testing.T, b Bars) string {
	t.Helper()
	var out strings.Builder
	weights := [5]int{7, 4, 2, 1, 0}
	for start := 2; start < b.Len()-1; start += 10 {
		n, selected := 0, 0
		for i, w := range weights {
			if (b.Element(start+i*2).Height == 2) != (b.typ == PLANET) {
				n += w
				selected++
			}
		}
		if selected != 2 {
			t.Fatal("postal digit must have two selected bars")
		}
		if n == 11 {
			n = 0
		}
		if n > 9 {
			t.Fatalf("invalid postal digit %d", n)
		}
		out.WriteByte(byte(n) + '0')
	}
	return out.String()
}

func readRoyalMail(t *testing.T, b Bars) string {
	t.Helper()
	var out strings.Builder
	first, last := 0, b.Len()
	if b.typ == RMS4CC {
		first, last = 2, last-1
	}
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	rank := map[int]int{3: 0, 5: 1, 6: 2, 9: 3, 10: 4, 12: 5}
	for i := first; i < last; i += 8 {
		upper, lower := 0, 0
		for j := range 4 {
			e := b.Element(i + 2*j)
			upper *= 2
			lower *= 2
			if e.Y == 0 {
				upper++
			}
			if e.Y+e.Height == 3 {
				lower++
			}
		}
		u, ok1 := rank[upper]
		l, ok2 := rank[lower]
		if !ok1 || !ok2 {
			t.Fatal("invalid four-state character")
		}
		out.WriteByte(alphabet[u*6+l])
	}
	return out.String()
}

func readCode11(t *testing.T, b Bars) string {
	t.Helper()
	var out strings.Builder
	table := map[int]byte{11112: '0', 21112: '1', 12112: '2', 22111: '3', 11212: '4', 21211: '5', 12211: '6', 11122: '7', 21121: '8', 21111: '9', 11211: '-'}
	for start := 6; start < b.Len()-6; start += 6 {
		key := 0
		for j := range 5 {
			key = key*10 + b.Element(start+j).Width
		}
		digit, ok := table[key]
		if !ok {
			t.Fatalf("invalid Code 11 symbol %d", key)
		}
		out.WriteByte(digit)
	}
	return out.String()
}

func readEANAddon(t *testing.T, b Bars) string {
	t.Helper()
	var bits strings.Builder
	for e := range b.All() {
		c := "0"
		if e.Dark {
			c = "1"
		}
		bits.WriteString(strings.Repeat(c, e.Width))
	}
	s := bits.String()
	table := map[int]int{13: 0, 25: 1, 19: 2, 61: 3, 35: 4, 49: 5, 47: 6, 59: 7, 55: 8, 11: 9}
	var out strings.Builder
	parity, weighted := 0, 0
	for x := 4; x+7 <= len(s); x += 9 {
		n, _ := strconv.ParseUint(s[x:x+7], 2, 8)
		digit, ok := table[int(n)]
		parity *= 2
		if !ok {
			var reversed int
			for j := range 7 {
				reversed = reversed*2 + int(1-(n>>uint(j))&1)
			}
			digit, ok = table[reversed]
			parity++
		}
		if !ok {
			t.Fatalf("invalid add-on digit at %d", x)
		}
		weight := 3
		if out.Len()%2 != 0 {
			weight = 9
		}
		weighted += digit * weight
		out.WriteByte(byte(digit) + '0')
	}
	wantParity := 0
	if b.typ == EAN2 {
		n, _ := strconv.Atoi(out.String())
		wantParity = n % 4
	} else {
		wantParity = [10]int{24, 20, 18, 17, 12, 6, 3, 10, 9, 5}[weighted%10]
	}
	if parity != wantParity {
		t.Fatalf("supplement parity = %b, want %b", parity, wantParity)
	}
	return out.String()
}

// Appendix D of USPS-B-3200, indexed by bar half-position rather than character bit.
var postalInversePositions = [...]byte{
	93, 23, 129, 70, 113, 1, 31, 56, 81, 48, 76, 109, 127,
	92, 45, 3, 82, 14, 101, 52, 80, 115, 125, 32, 66, 25,
	94, 73, 58, 43, 108, 102, 78, 6, 27, 74, 63, 122, 42,
	7, 16, 88, 111, 37, 8, 54, 75, 120, 83, 99, 65, 29,
	90, 50, 112, 69, 18, 118, 107, 91, 59, 12, 35, 86, 49,
	55, 0, 34, 89, 40, 77, 21, 128, 114, 97, 17, 38, 2,
	85, 61, 110, 33, 126, 67, 47, 4, 13, 51, 98, 62, 87,
	104, 124, 36, 5, 72, 22, 123, 60, 41, 116, 79, 95, 15,
	26, 53, 44, 121, 71, 103, 105, 39, 9, 30, 20, 57, 10,
	119, 19, 100, 11, 28, 64, 84, 46, 96, 24, 117, 68, 106,
}

func readIntelligentMail(t *testing.T, b Bars) string {
	t.Helper()
	var chars [10]uint16
	for half, idx := range postalInversePositions {
		e := b.Element(2 * (half % 65))
		if (half < 65 && e.Y+e.Height == 3) || (half >= 65 && e.Y == 0) {
			chars[idx/13] |= 1 << (idx % 13)
		}
	}
	table := postalReferenceCharacters()
	words := [10]int{}
	frame := 0
	for i, ch := range chars {
		var ok bool
		if words[i], ok = table[ch]; !ok {
			frame |= 1 << i
			words[i], ok = table[ch^8191]
			if !ok {
				t.Fatalf("invalid Intelligent Mail character %x", ch)
			}
		}
	}
	if words[0] >= 659 {
		words[0] -= 659
		frame |= 1024
	}
	if words[9]%2 != 0 {
		t.Fatal("invalid Intelligent Mail final codeword")
	}
	value := big.NewInt(int64(words[0]))
	for i := 1; i <= 9; i++ {
		multiplier := int64(1365)
		word := words[i]
		if i == 9 {
			multiplier = 636
			word /= 2
		}
		value.Mul(value, big.NewInt(multiplier)).Add(value, big.NewInt(int64(word)))
	}
	check := 2047
	raw := value.FillBytes(make([]byte, 13))
	for i := 2; i < 104; i++ {
		incoming := int(raw[i/8] >> uint(7-i%8) & 1)
		top := check >> 10
		check = (check << 1) & 2047
		if top != incoming {
			check ^= 0x735
		}
	}
	if check != frame {
		t.Fatalf("frame check %d, want %d", check, frame)
	}
	var tracking [20]byte
	for i := 19; i >= 0; i-- {
		radix := int64(10)
		if i == 1 {
			radix = 5
		}
		var n big.Int
		value.QuoRem(value, big.NewInt(radix), &n)
		tracking[i] = '0' + byte(n.Int64())
	}
	routing := value.Int64()
	switch {
	case routing >= 1000100001:
		return fmt.Sprintf("%s-%011d", tracking, routing-1000100001)
	case routing >= 100001:
		return fmt.Sprintf("%s-%09d", tracking, routing-100001)
	case routing > 0:
		return fmt.Sprintf("%s-%05d", tracking, routing-1)
	default:
		return string(tracking[:])
	}
}

func postalReferenceCharacters() map[uint16]int {
	result := make(map[uint16]int, 1365)
	start := 0
	for _, spec := range []struct{ ones, entries int }{{5, 1287}, {2, 78}} {
		front, back := start, start+spec.entries-1
		for candidate := 0; candidate < 8192; candidate++ {
			pattern := fmt.Sprintf("%013b", candidate)
			if strings.Count(pattern, "1") != spec.ones {
				continue
			}
			var reverse int
			for i := 12; i >= 0; i-- {
				reverse = 2*reverse + int(pattern[i]-'0')
			}
			switch {
			case candidate == reverse:
				result[uint16(candidate)] = back
				back--
			case candidate < reverse:
				result[uint16(candidate)] = front
				result[uint16(reverse)] = front + 1
				front += 2
			}
		}
		start += spec.entries
	}
	return result
}
