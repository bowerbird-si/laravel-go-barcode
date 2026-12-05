package barcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type barcodeRect struct{ x, y, w, h float64 }
type barcodeLabel struct {
	x, w        float64
	align, text string
}
type vectorLayout struct {
	width, height, padding, baseline float64
	rects                            []barcodeRect
	labels                           []barcodeLabel
	fontSize                         int
}

func (g Generator1D) vectorLayout(b Bars, f Format) (vectorLayout, error) {
	if b.Rows() == 0 {
		return vectorLayout{}, ErrInvalidCode
	}
	o := g.options
	if o.barWidth == 0 {
		o.barWidth = 2
	}
	if o.height == 0 {
		o.height = 30
	}
	if o.fontSize == 0 {
		o.fontSize = 12
	}
	show := f == SVGFormat
	if o.showCode != nil {
		show = *o.showCode
	}
	pad := float64(o.padding)
	content := roundThree(float64(b.Width()) * o.barWidth)
	layout := vectorLayout{width: content + 2*pad, height: o.height + 2*pad, padding: pad, baseline: o.height + pad, fontSize: o.fontSize}
	band, margin := 0.0, 0.0
	if show {
		if b.retailDigits != "" && f != JPEGFormat {
			minimum := 31.0
			if f == PNGFormat {
				minimum = 39
			}
			if f == HTMLFormat {
				minimum = math.Ceil(11 * float64(o.fontSize) / 4)
			}
			if o.height < minimum {
				return vectorLayout{}, ErrInvalidOption
			}
			margin = math.Max(10, 6*o.barWidth)
			layout.width += 2 * margin
			layout.baseline -= 2
			layout.labels = retailLabels(b, pad, margin, o.barWidth, content)
		} else {
			band = 12
			if f == PNGFormat || f == JPEGFormat {
				band = 13
			}
			if f == HTMLFormat {
				band += float64(o.fontSize)
			}
			minHeight := o.height / float64(b.Rows())
			if f == JPEGFormat && b.retailDigits != "" {
				minHeight = 7 * o.height / 11
			}
			if minHeight-band < 1 {
				return vectorLayout{}, ErrInvalidOption
			}
			layout.labels = []barcodeLabel{{pad, content, "center", b.Code()}}
		}
	}
	if o.height < 1 {
		return vectorLayout{}, ErrInvalidOption
	}
	if err := checkCanvas(layout.width, layout.height); err != nil {
		return vectorLayout{}, err
	}
	horizontal := pad + margin
	scale := o.height / float64(b.Rows())
	for e := range b.All() {
		width := roundThree(float64(e.Width) * o.barWidth)
		if e.Dark {
			layout.rects = append(layout.rects, barcodeRect{horizontal, pad + roundThree(float64(e.Y)*scale), width, roundThree(float64(e.Height)*scale - band)})
		}
		horizontal += width
	}
	return layout, nil
}

func retailLabels(b Bars, pad, margin, unit, content float64) []barcodeLabel {
	start := pad + margin
	digits := b.retailDigits
	lead := func(text string) barcodeLabel { return barcodeLabel{pad, margin - 4, "right", text} }
	end := func(text string) barcodeLabel { return barcodeLabel{start + content + 4, margin - 4, "left", text} }
	zone := func(x, w float64, text string) barcodeLabel {
		return barcodeLabel{start + x*unit, w * unit, "center", text}
	}
	switch b.typ {
	case EAN8:
		return []barcodeLabel{zone(3, 28, digits[:4]), zone(36, 28, digits[4:])}
	case EAN13:
		return []barcodeLabel{lead(digits[:1]), zone(3, 42, digits[1:7]), zone(50, 42, digits[7:])}
	case UPCA:
		return []barcodeLabel{lead(digits[:1]), end(digits[11:]), zone(3, 42, digits[1:6]), zone(50, 42, digits[6:11])}
	default:
		return []barcodeLabel{lead(digits[:1]), end(digits[7:]), zone(0, 51, digits[1:7])}
	}
}

func (g Generator2D) vectorLayout(m Matrix, f Format) (vectorLayout, error) {
	if m.Width() == 0 || m.Height() == 0 {
		return vectorLayout{}, ErrInvalidCode
	}
	o := g.options
	w, h := o.moduleWidth, o.moduleHeight
	if w == 0 {
		w = 3
		if f == HTMLFormat {
			w = 10
		}
		h = w
	}
	pad := float64(o.padding)
	layout := vectorLayout{width: float64(m.Width())*w + 2*pad, height: float64(m.Height())*h + 2*pad}
	if f == SVGFormat {
		layout.width, layout.height = roundThree(layout.width), roundThree(layout.height)
	}
	if err := checkCanvas(layout.width, layout.height); err != nil {
		return vectorLayout{}, err
	}
	for y := range m.Height() {
		for x := range m.Width() {
			if m.At(x, y) {
				layout.rects = append(layout.rects, barcodeRect{pad + float64(x)*w, pad + float64(y)*h, w, h})
			}
		}
	}
	return layout, nil
}

func checkCanvas(w, h float64) error {
	if !validSize(w, MaxSide) || !validSize(h, MaxSide) {
		return ErrTooLarge
	}
	return nil
}

func roundThree(v float64) float64 {
	scaled := v * 1000
	return math.Round(math.Nextafter(scaled, math.Inf(1))) / 1000
}

func renderNumber(v float64) string {
	result := strconv.FormatFloat(v, 'g', 14, 64)
	if v >= 0.0001 && strings.Contains(result, "e") {
		rounded, _ := strconv.ParseFloat(result, 64)
		return strconv.FormatFloat(rounded, 'f', -1, 64)
	}
	return result
}

func (o renderOptions) foregroundCSS() string {
	if o.css == "" {
		return "black"
	}
	return o.css
}

func (l vectorLayout) svg(o renderOptions, group string, retail bool) []byte {
	var out strings.Builder
	css := o.foregroundCSS()
	if !o.inline {
		out.WriteString("<?xml version=\"1.0\" standalone=\"no\"?>\n<!DOCTYPE svg PUBLIC \"-//W3C//DTD SVG 1.1//EN\" \"http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd\">\n")
	}
	fmt.Fprintf(&out, "<svg width=\"%s\" height=\"%s\" version=\"1.1\" xmlns=\"http://www.w3.org/2000/svg\" shape-rendering=\"crispEdges\">\n\t<g id=\"%s\" fill=\"%s\" stroke=\"none\">\n", renderNumber(l.width), renderNumber(l.height), group, css)
	for _, r := range l.rects {
		fmt.Fprintf(&out, "\t\t<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" />\n", renderNumber(r.x), renderNumber(r.y), renderNumber(r.w), renderNumber(r.h))
	}
	for _, label := range l.labels {
		x := label.x + label.w/2
		text := escapeLabel(label.text, false)
		if !retail {
			fmt.Fprintf(&out, "\t<text x=\"%s\" text-anchor=\"middle\"  y=\"%s\" id=\"code\" fill=\"%s\" font-size =\"12px\" >%s</text>\n", renderNumber(x), renderNumber(l.baseline), css, text)
			continue
		}
		anchor := "middle"
		switch label.align {
		case "left":
			x, anchor = label.x, "start"
		case "right":
			x, anchor = label.x+label.w, "end"
		}
		fmt.Fprintf(&out, "\t<text x=\"%s\" y=\"%s\" text-anchor=\"%s\" fill=\"%s\" font-size=\"12px\">%s</text>\n", renderNumber(x), renderNumber(l.baseline), anchor, css, text)
	}
	out.WriteString("\t</g>\n</svg>\n")
	return []byte(out.String())
}

func (l vectorLayout) html(o renderOptions, retail bool) []byte {
	var out strings.Builder
	css := o.foregroundCSS()
	fmt.Fprintf(&out, "<div style=\"font-size:0;position:relative;width:%spx;height:%spx;\">\n", renderNumber(l.width), renderNumber(l.height))
	for _, r := range l.rects {
		fmt.Fprintf(&out, "<div style=\"background-color:%s;width:%spx;height:%spx;position:absolute;left:%spx;top:%spx;\">&nbsp;</div>\n", css, renderNumber(r.w), renderNumber(r.h), renderNumber(r.x), renderNumber(r.y))
	}
	for _, label := range l.labels {
		text := escapeLabel(label.text, true)
		if !retail {
			fmt.Fprintf(&out, "<div style=\"position:absolute;bottom:%spx;left:%spx; text-align:center;color:%s; width:%spx;  font-size: %dpx;\">%s</div>", renderNumber(l.padding), renderNumber(label.x), css, renderNumber(label.w), l.fontSize, text)
			continue
		}
		fmt.Fprintf(&out, "<div style=\"position:absolute;bottom:%spx;color:%s;font-size:%dpx;line-height:1;", renderNumber(l.padding), css, l.fontSize)
		if label.x == 0 && label.align == "right" {
			out.WriteString("left:0;")
		} else {
			fmt.Fprintf(&out, "left:%spx;", renderNumber(label.x))
		}
		if label.align != "left" {
			fmt.Fprintf(&out, "width:%spx;", renderNumber(label.w))
		}
		fmt.Fprintf(&out, "text-align:%s;\">%s</div>\n", label.align, text)
	}
	out.WriteString("</div>\n")
	return []byte(out.String())
}

var svgTextEscapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
var htmlTextEscapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&#039;", "\"", "&quot;")

func escapeLabel(text string, html bool) string {
	var clean strings.Builder
	for i := range len(text) {
		c := text[i]
		if (c < 32 && c != '\t' && c != '\n' && c != '\r') || (c >= 0xf1 && c <= 0xf4) {
			continue
		}
		clean.WriteByte(c)
	}
	valid := strings.ToValidUTF8(clean.String(), "\uFFFD")
	if html {
		return htmlTextEscapes.Replace(valid)
	}
	return svgTextEscapes.Replace(valid)
}
