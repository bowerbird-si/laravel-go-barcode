package barcode

import (
	"errors"
	"fmt"
	"iter"
)

// MaxLinearInputBytes is the largest input accepted by Encode for a linear symbol.
const MaxLinearInputBytes = 1024

var (
	// ErrUnsupportedType indicates an unknown symbology.
	ErrUnsupportedType = errors.New("unsupported barcode type")
	// ErrInvalidCode indicates data that cannot be encoded in the selected symbology.
	ErrInvalidCode = errors.New("invalid barcode data")
	// ErrDataTooLong indicates data beyond the input limit or symbol capacity.
	ErrDataTooLong = errors.New("barcode data too long")
)

// CodeError describes an encoding failure without retaining the caller's data.
type CodeError struct {
	Type   string
	Offset int
	Reason string
	cause  error
}

func (e *CodeError) Error() string {
	if e.Offset >= 0 {
		return fmt.Sprintf("%s: %s at byte %d", e.Type, e.Reason, e.Offset)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Reason)
}

// Unwrap returns the encoding error category.
func (e *CodeError) Unwrap() error { return e.cause }

func invalidCode(typ Type1D, offset int, reason string) *CodeError {
	return &CodeError{Type: typ.String(), Offset: offset, Reason: reason, cause: ErrInvalidCode}
}

// Element is a bar or space in a linear symbol, measured in modules.
type Element struct {
	X, Width    int
	Y, Height   int
	Dark, Guard bool
}

// Bars is an immutable encoded linear symbol.
type Bars struct {
	typ          Type1D
	code         string
	width, rows  int
	elements     []Element
	retailDigits string
}

// Code returns the original input.
func (b Bars) Code() string { return b.code }

// Width returns the symbol width in modules.
func (b Bars) Width() int { return b.width }

// Rows returns the symbol's vertical scale.
func (b Bars) Rows() int { return b.rows }

// Len returns the number of elements, including spaces.
func (b Bars) Len() int { return len(b.elements) }

// Element returns the indexed element. It panics for an out-of-range index.
func (b Bars) Element(i int) Element { return b.elements[i] }

// All iterates over the elements from left to right.
func (b Bars) All() iter.Seq[Element] {
	return func(yield func(Element) bool) {
		for _, e := range b.elements {
			if !yield(e) {
				return
			}
		}
	}
}

func (b *Bars) add(width, y, height int, dark bool) {
	b.elements = append(b.elements, Element{X: b.width, Width: width, Y: y, Height: height, Dark: dark})
	b.width += width
}

// Generator1D encodes linear barcodes.
type Generator1D struct{ options renderOptions }

// Encode encodes a linear symbol, as used by PHP's DNS1D render methods.
func (Generator1D) Encode(code string, typ Type1D) (Bars, error) {
	if typ.String() == "" {
		return Bars{}, ErrUnsupportedType
	}
	if len(code) > MaxLinearInputBytes {
		return Bars{}, &CodeError{Type: typ.String(), Offset: -1, Reason: "input exceeds the linear byte limit", cause: ErrDataTooLong}
	}
	switch typ {
	case C39, C39Plus, C39E, C39EPlus:
		return encodeCode39(code, typ)
	case C93:
		return encodeCode93(code)
	case Codabar:
		return encodeCodabar(code)
	case Code11:
		return encodeCode11(code)
	case RMS4CC, KIX:
		return encodeRoyalMail(code, typ)
	case IMB:
		return encodeIMB(code)
	case C128, C128A, C128B, C128C:
		return encodeCode128(code, typ)
	case GS1128:
		return encodeGS1(code)
	case Pharma, Pharma2T:
		return encodePharma(code, typ)
	case MSI, MSIPlus:
		return encodeMSI(code, typ)
	case POSTNET, PLANET:
		return encodePostnet(code, typ)
	case S25, S25Plus, I25, I25Plus:
		return encodeTwoOfFive(code, typ)
	case EAN2, EAN5, EAN8, EAN13, UPCA, UPCE:
		return encodeRetail(code, typ)
	default:
		return Bars{}, ErrUnsupportedType
	}
}
