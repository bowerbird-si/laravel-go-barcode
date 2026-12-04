package barcode

import (
	"fmt"
	"strings"
)

// Type1D identifies a linear symbology.
type Type1D int

const (
	_ Type1D = iota
	// C39 selects the PHP C39 symbology.
	C39
	// C39Plus selects the PHP C39+ symbology.
	C39Plus
	// C39E selects the PHP C39E symbology.
	C39E
	// C39EPlus selects the PHP C39E+ symbology.
	C39EPlus
	// C93 selects the PHP C93 symbology.
	C93
	// S25 selects the PHP S25 symbology.
	S25
	// S25Plus selects the PHP S25+ symbology.
	S25Plus
	// I25 selects the PHP I25 symbology.
	I25
	// I25Plus selects the PHP I25+ symbology.
	I25Plus
	// C128 selects the PHP C128 symbology.
	C128
	// C128A selects the PHP C128A symbology.
	C128A
	// C128B selects the PHP C128B symbology.
	C128B
	// C128C selects the PHP C128C symbology.
	C128C
	// GS1128 selects the PHP GS1-128 symbology.
	GS1128
	// EAN2 selects the PHP EAN2 symbology.
	EAN2
	// EAN5 selects the PHP EAN5 symbology.
	EAN5
	// EAN8 selects the PHP EAN8 symbology.
	EAN8
	// EAN13 selects the PHP EAN13 symbology.
	EAN13
	// UPCA selects the PHP UPCA symbology.
	UPCA
	// UPCE selects the PHP UPCE symbology.
	UPCE
	// MSI selects the PHP MSI symbology.
	MSI
	// MSIPlus selects the PHP MSI+ symbology.
	MSIPlus
	// POSTNET selects the PHP POSTNET symbology.
	POSTNET
	// PLANET selects the PHP PLANET symbology.
	PLANET
	// RMS4CC selects the PHP RMS4CC symbology.
	RMS4CC
	// KIX selects the PHP KIX symbology.
	KIX
	// IMB selects the PHP IMB symbology.
	IMB
	// Codabar selects the PHP CODABAR symbology.
	Codabar
	// Code11 selects the PHP CODE11 symbology.
	Code11
	// Pharma selects the PHP PHARMA symbology.
	Pharma
	// Pharma2T selects the PHP PHARMA2T symbology.
	Pharma2T
)

var linearNames = [...]string{
	C39:      "C39",
	C39Plus:  "C39+",
	C39E:     "C39E",
	C39EPlus: "C39E+",
	C93:      "C93",
	S25:      "S25",
	S25Plus:  "S25+",
	I25:      "I25",
	I25Plus:  "I25+",
	C128:     "C128",
	C128A:    "C128A",
	C128B:    "C128B",
	C128C:    "C128C",
	GS1128:   "GS1-128",
	EAN2:     "EAN2",
	EAN5:     "EAN5",
	EAN8:     "EAN8",
	EAN13:    "EAN13",
	UPCA:     "UPCA",
	UPCE:     "UPCE",
	MSI:      "MSI",
	MSIPlus:  "MSI+",
	POSTNET:  "POSTNET",
	PLANET:   "PLANET",
	RMS4CC:   "RMS4CC",
	KIX:      "KIX",
	IMB:      "IMB",
	Codabar:  "CODABAR",
	Code11:   "CODE11",
	Pharma:   "PHARMA",
	Pharma2T: "PHARMA2T",
}

// String returns the PHP symbology name, or an empty string for an invalid value.
func (t Type1D) String() string {
	if t <= 0 || int(t) >= len(linearNames) {
		return ""
	}
	return linearNames[t]
}

// ParseType1D parses a PHP symbology name, ignoring ASCII letter case.
func ParseType1D(name string) (Type1D, error) {
	if len(name) <= len("PHARMA2T") {
		ascii := true
		for i := range len(name) {
			if name[i] >= 128 {
				ascii = false
				break
			}
		}
		if ascii && name != "" {
			nameUpper := strings.ToUpper(name)
			for typ, canonical := range linearNames {
				if nameUpper == canonical {
					return Type1D(typ), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnsupportedType, name)
}
