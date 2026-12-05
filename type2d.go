package barcode

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// MaxSpecBytes bounds a matrix symbology specification before parsing.
const MaxSpecBytes = 4096

// ErrInvalidOption indicates an invalid symbology or rendering parameter.
var ErrInvalidOption = errors.New("invalid barcode option")

// Type2D is a matrix symbology and its encoding parameters.
type Type2D interface {
	String() string
	matrixType()
}

// QRLevel identifies a QR error correction level.
type QRLevel int

const (
	// QRLow is PHP's default QR correction level (L).
	QRLow QRLevel = iota
	// QRMedium is QR correction level M.
	QRMedium
	// QRQuartile is QR correction level Q.
	QRQuartile
	// QRHigh is QR correction level H.
	QRHigh
)

type qrType struct{ level QRLevel }

func (qrType) matrixType() {}
func (q qrType) String() string {
	if q.level == QRLow {
		return "QRCODE"
	}
	return "QRCODE," + string("LMQH"[q.level])
}

// QROption configures QR encoding.
type QROption interface{ applyQR(*qrType) error }

type qrLevelOption QRLevel

func (o qrLevelOption) applyQR(q *qrType) error {
	if o < qrLevelOption(QRLow) || o > qrLevelOption(QRHigh) {
		return ErrInvalidOption
	}
	q.level = QRLevel(o)
	return nil
}

// QRErrorCorrection selects the equivalent of PHP's QRCODE level field.
func QRErrorCorrection(level QRLevel) QROption { return qrLevelOption(level) }

// QR constructs a QRCODE symbology with the supplied options.
func QR(opts ...QROption) (Type2D, error) {
	q := qrType{}
	for _, o := range opts {
		if o == nil {
			return nil, ErrInvalidOption
		}
		if err := o.applyQR(&q); err != nil {
			return nil, err
		}
	}
	return q, nil
}

type dataMatrixType struct{}

func (dataMatrixType) matrixType()    {}
func (dataMatrixType) String() string { return "DATAMATRIX" }

// DataMatrix constructs the DATAMATRIX symbology (ECC 200).
func DataMatrix() Type2D { return dataMatrixType{} }

// PDF417ECLevel selects a PDF417 error correction level.
type PDF417ECLevel int

const (
	// PDF417Auto chooses a correction level based on input size.
	PDF417Auto PDF417ECLevel = iota - 1
	// PDF417EC0 selects correction level 0.
	PDF417EC0
	// PDF417EC1 selects correction level 1.
	PDF417EC1
	// PDF417EC2 selects correction level 2.
	PDF417EC2
	// PDF417EC3 selects correction level 3.
	PDF417EC3
	// PDF417EC4 selects correction level 4.
	PDF417EC4
	// PDF417EC5 selects correction level 5.
	PDF417EC5
	// PDF417EC6 selects correction level 6.
	PDF417EC6
	// PDF417EC7 selects correction level 7.
	PDF417EC7
	// PDF417EC8 selects correction level 8.
	PDF417EC8
)

type pdfType struct {
	aspect float64
	level  PDF417ECLevel
	macro  macroPDF
}

func (pdfType) matrixType() {}
func (p pdfType) String() string {
	var fields [13]string
	fields[0] = "PDF417"
	if p.aspect != 2 {
		fields[1] = strconv.FormatFloat(p.aspect, 'f', -1, 64)
	}
	if p.level != PDF417Auto {
		fields[2] = strconv.Itoa(int(p.level))
	}
	if p.macro.total != 0 {
		fields[3] = strconv.Itoa(p.macro.total)
		fields[4] = strconv.Itoa(p.macro.index)
		fields[5] = strconv.Itoa(p.macro.fileID)
		for i, v := range p.macro.fields {
			fields[6+i] = strings.ReplaceAll(v, ",", "\xff")
		}
	}
	end := len(fields)
	for fields[end-1] == "" {
		end--
	}
	return strings.Join(fields[:end], ",")
}

// PDF417Option configures PDF417 encoding.
type PDF417Option interface{ applyPDF(*pdfType) error }
type pdfOption func(*pdfType) error

func (o pdfOption) applyPDF(p *pdfType) error { return o(p) }

// AspectRatio sets the PDF417 target width-to-height ratio.
func AspectRatio(ratio float64) PDF417Option {
	return pdfOption(func(p *pdfType) error {
		if math.IsNaN(ratio) || ratio <= 0 || ratio > 100 {
			return ErrInvalidOption
		}
		p.aspect = ratio
		return nil
	})
}

// PDF417ErrorCorrection selects the equivalent of PHP's PDF417 correction field.
func PDF417ErrorCorrection(level PDF417ECLevel) PDF417Option {
	return pdfOption(func(p *pdfType) error {
		if level < PDF417Auto || level > PDF417EC8 {
			return ErrInvalidOption
		}
		p.level = level
		return nil
	})
}

// PDF417 constructs a PDF417 symbology with the supplied options.
func PDF417(opts ...PDF417Option) (Type2D, error) {
	p := pdfType{aspect: 2, level: PDF417Auto}
	for _, o := range opts {
		if o == nil {
			return nil, ErrInvalidOption
		}
		if err := o.applyPDF(&p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

type macroPDF struct {
	total, index, fileID int
	fields               [7]string
}

// MacroField is an optional PDF417 Macro metadata field.
type MacroField interface{ value() macroField }
type macroField struct {
	slot int
	text string
}

func (f macroField) value() macroField { return f }

// FileName sets the Macro file name.
func FileName(v string) MacroField { return macroField{0, v} }

// SegmentCount sets the optional Macro segment count.
func SegmentCount(v int) MacroField { return macroField{1, strconv.Itoa(v)} }

// TimeStamp sets the Macro timestamp.
func TimeStamp(v int64) MacroField { return macroField{2, strconv.FormatInt(v, 10)} }

// Sender sets the Macro sender.
func Sender(v string) MacroField { return macroField{3, v} }

// Addressee sets the Macro addressee.
func Addressee(v string) MacroField { return macroField{4, v} }

// FileSize sets the Macro file size.
func FileSize(v int64) MacroField { return macroField{5, strconv.FormatInt(v, 10)} }

// Checksum sets the Macro checksum.
func Checksum(v int) MacroField { return macroField{6, strconv.Itoa(v)} }

// Macro sets the PDF417 segment identifiers and optional metadata.
func Macro(total, index, fileID int, fields ...MacroField) PDF417Option {
	m := macroPDF{total: total, index: index, fileID: fileID}
	invalid := total < 1 || total > 99999 || index < 0 || index >= total || fileID < 0 || fileID > 899
	for _, field := range fields {
		if field == nil {
			invalid = true
			break
		}
		f := field.value()
		if m.fields[f.slot] != "" || !validMacroField(f.slot, f.text, total) {
			invalid = true
			break
		}
		m.fields[f.slot] = f.text
	}
	return pdfOption(func(p *pdfType) error {
		if invalid {
			return ErrInvalidOption
		}
		p.macro = m
		return nil
	})
}

func validMacroField(slot int, text string, total int) bool {
	switch slot {
	case 0, 3, 4:
		if len(text) == 0 || len(text) > 255 {
			return false
		}
		for i := range len(text) {
			if text[i] < 32 || text[i] > 126 {
				return false
			}
		}
		return true
	default:
		maxLength := [7]int{0, 5, 10, 0, 0, 18, 18}[slot]
		n, ok := unsignedField(text, maxLength)
		return ok && (slot != 1 || n == int64(total)) && (slot != 6 || n == int64(int(n)))
	}
}

func unsignedField(s string, maxLength int) (int64, bool) {
	if len(s) == 0 || len(s) > maxLength {
		return 0, false
	}
	var n int64
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		digit := int64(s[i] - '0')
		if n > (math.MaxInt64-digit)/10 {
			return 0, false
		}
		n = n*10 + digit
	}
	return n, true
}

// ParseType2D parses a PHP matrix symbology specification.
func ParseType2D(spec string) (Type2D, error) {
	if len(spec) > MaxSpecBytes {
		return nil, ErrInvalidOption
	}
	fields := strings.SplitN(spec, ",", 14)
	if len(fields) > 13 {
		return nil, ErrInvalidOption
	}
	switch asciiUpper(fields[0]) {
	case "QRCODE":
		if len(fields) == 1 || (len(fields) == 2 && fields[1] == "") {
			return QR()
		}
		if len(fields) != 2 || len(fields[1]) != 1 {
			return nil, ErrInvalidOption
		}
		return QR(QRErrorCorrection(QRLevel(strings.Index("LMQH", asciiUpper(fields[1])))))
	case "DATAMATRIX":
		if len(fields) != 1 {
			return nil, ErrInvalidOption
		}
		return DataMatrix(), nil
	case "PDF417":
		return parsePDF(fields)
	default:
		return nil, ErrUnsupportedType
	}
}

func asciiUpper(s string) string {
	for i := range len(s) {
		if s[i] >= 128 {
			return s
		}
	}
	return strings.ToUpper(s)
}

func parsePDF(fields []string) (Type2D, error) {
	var f [13]string
	copy(f[:], fields)
	options := make([]PDF417Option, 0, 3)
	if f[1] != "" {
		for i := range len(f[1]) {
			c := f[1][i]
			if (c < '0' || c > '9') && c != '.' {
				return nil, ErrInvalidOption
			}
		}
		aspect, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			return nil, ErrInvalidOption
		}
		options = append(options, AspectRatio(aspect))
	}
	if f[2] != "" && f[2] != "-1" {
		level, ok := unsignedField(f[2], MaxSpecBytes)
		if !ok || level > 8 {
			return nil, ErrInvalidOption
		}
		options = append(options, PDF417ErrorCorrection(PDF417ECLevel(level)))
	}
	if strings.Join(f[3:], "") == "" {
		return PDF417(options...)
	}
	total, okTotal := unsignedField(f[3], MaxSpecBytes)
	index, okIndex := unsignedField(f[4], MaxSpecBytes)
	fileID, okID := unsignedField(f[5], MaxSpecBytes)
	if !okTotal || !okIndex || !okID || total > 99999 || index >= total || fileID > 899 {
		return nil, ErrInvalidOption
	}
	optional := make([]MacroField, 0, 7)
	for slot, raw := range f[6:] {
		if raw == "" {
			continue
		}
		v := strings.ReplaceAll(raw, "\xff", ",")
		if !validMacroField(slot, v, int(total)) {
			return nil, ErrInvalidOption
		}
		if slot != 0 && slot != 3 && slot != 4 {
			n, _ := unsignedField(v, 18)
			v = strconv.FormatInt(n, 10)
		}
		optional = append(optional, macroField{slot, v})
	}
	return PDF417(append(options, Macro(int(total), int(index), int(fileID), optional...))...)
}
