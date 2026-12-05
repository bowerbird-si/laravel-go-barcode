package barcode

import (
	"fmt"
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/faustbrian/go-barcode/pdf417"
)

const pdfRowHeight = 3

func encodePDF417(code string, typ pdfType) (Matrix, error) {
	data := []byte(code)
	opts := pdf417.Options{QuietZone: 1, Macro: buildPDFMacro(typ.macro)}
	for _, c := range data {
		if c < 32 || c > 126 {
			opts.Compaction = pdf417.Byte
		}
		if c >= 128 {
			opts.ECI = 3
		}
	}
	if opts.ECI != 0 && utf8.ValidString(code) {
		opts.ECI = 26
	}
	if typ.level == PDF417Auto {
		opts.ErrorCorrection = pdfAutomaticLevel(data, opts)
	} else {
		opts.ErrorCorrection = pdf417.ErrorCorrection(typ.level + 1)
	}
	if _, err := pdf417.Encode(data, opts); err != nil {
		return Matrix{}, pdfCapacityError()
	}
	cols, rows := pdfDimensions(data, opts, typ.aspect)
	if cols == 0 {
		return Matrix{}, pdfCapacityError()
	}
	opts.MinColumns, opts.MaxColumns = cols, cols
	opts.MinRows, opts.MaxRows = rows, rows
	symbol, err := pdf417.Encode(data, opts)
	if err != nil {
		return Matrix{}, pdfCapacityError()
	}
	src := symbol.Logical().Matrix()
	width, height := src.Width()-2, rows*pdfRowHeight
	m := Matrix{typ: typ, width: width, height: height, modules: make([]bool, width*height)}
	for y := range height {
		sourceY := y/pdfRowHeight*4 + 1
		for x := range width {
			m.modules[y*width+x] = src.At(x+1, sourceY)
		}
	}
	return m, nil
}

func pdfCapacityError() *CodeError {
	return &CodeError{Type: "PDF417", Offset: -1, Reason: "input exceeds PDF417 capacity", cause: ErrDataTooLong}
}

func pdfAutomaticLevel(data []byte, opts pdf417.Options) pdf417.ErrorCorrection {
	// Probe exact data-word thresholds with rectangles whose cell counts are
	// the threshold plus the symbol length descriptor and probe ECC words.
	for _, probe := range []struct {
		cols, rows           int
		correction, selected pdf417.ErrorCorrection
	}{
		{1, 43, pdf417.Level0, pdf417.Level2},
		{13, 13, pdf417.Level2, pdf417.Level3},
		{17, 19, pdf417.Level0, pdf417.Level4},
	} {
		opts.MinColumns, opts.MaxColumns = probe.cols, probe.cols
		opts.MinRows, opts.MaxRows = probe.rows, probe.rows
		opts.ErrorCorrection = probe.correction
		if _, err := pdf417.Encode(data, opts); err == nil {
			return probe.selected
		}
	}
	return pdf417.Level5
}

func pdfDimensions(data []byte, opts pdf417.Options, aspect float64) (bestCols, bestRows int) {
	bestDistance := math.Inf(1)
	for cols := 1; cols <= 30; cols++ {
		maxRows := min(90, 928/cols)
		opts.MinColumns, opts.MaxColumns = cols, cols
		opts.MinRows, opts.MaxRows = 3, maxRows
		probe, err := pdf417.Encode(data, opts)
		if err != nil {
			continue
		}
		m := probe.Logical().Matrix()
		minRows := (m.Height() - 2) / 4
		width := float64(m.Width() - 2)
		ideal := width / (aspect * pdfRowHeight)
		center := min(maxRows, max(minRows, int(math.Floor(min(ideal, float64(maxRows))))))
		for _, rows := range []int{center, min(center+1, maxRows)} {
			distance := math.Abs(width/float64(rows*pdfRowHeight) - aspect)
			if distance < bestDistance || (distance == bestDistance && cols*rows < bestCols*bestRows) {
				bestCols, bestRows, bestDistance = cols, rows, distance
			}
		}
	}
	return
}

func buildPDFMacro(m macroPDF) *pdf417.Macro {
	if m.total == 0 {
		return nil
	}
	segment := &pdf417.Macro{
		SegmentIndex: m.index, FileID: fmt.Sprintf("%03d", m.fileID), LastSegment: m.index == m.total-1,
		FileName: m.fields[0], Sender: m.fields[3], Addressee: m.fields[4],
	}
	if n := pdfInt64(m.fields[1]); n != nil {
		value := int(*n)
		segment.SegmentCount = &value
	}
	segment.Timestamp = pdfInt64(m.fields[2])
	segment.FileSize = pdfInt64(m.fields[5])
	if n := pdfInt64(m.fields[6]); n != nil {
		value := int(*n)
		segment.Checksum = &value
	}
	return segment
}

func pdfInt64(s string) *int64 {
	if s == "" {
		return nil
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return &n
}
