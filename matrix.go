package barcode

// MaxInputBytes is the largest input accepted for matrix encoding.
const MaxInputBytes = 16384

// Matrix is an immutable encoded matrix symbol.
type Matrix struct {
	typ           Type2D
	width, height int
	modules       []bool
}

// Type returns the symbology of the matrix.
func (m Matrix) Type() Type2D { return m.typ }

// Width returns the number of columns.
func (m Matrix) Width() int { return m.width }

// Height returns the number of rows.
func (m Matrix) Height() int { return m.height }

// At reports whether the given cell is dark. Coordinates outside the matrix are clear.
func (m Matrix) At(x, y int) bool {
	return x >= 0 && x < m.width && y >= 0 && y < m.height && m.modules[y*m.width+x]
}

// Generator2D encodes matrix barcodes.
type Generator2D struct{ options renderOptions }

// Encode encodes a matrix symbol, as used by PHP's DNS2D render methods.
func (Generator2D) Encode(code string, typ Type2D) (Matrix, error) {
	switch typ.(type) {
	case qrType, dataMatrixType, pdfType:
	default:
		return Matrix{}, ErrUnsupportedType
	}
	name := typ.String()
	if len(code) > MaxInputBytes {
		return Matrix{}, &CodeError{Type: name, Offset: -1, Reason: "input exceeds the matrix byte limit", cause: ErrDataTooLong}
	}
	if code == "" {
		return Matrix{}, &CodeError{Type: name, Offset: -1, Reason: "empty input", cause: ErrInvalidCode}
	}
	switch t := typ.(type) {
	case qrType:
		return encodeQR(code, t)
	case dataMatrixType:
		return encodeDataMatrix(code, t)
	case pdfType:
		return encodePDF417(code, t)
	default:
		return Matrix{}, ErrUnsupportedType
	}
}
