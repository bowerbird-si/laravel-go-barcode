package barcode

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"
)

// MaxSide is the maximum canvas width or height.
const MaxSide = 16384

// MaxPixels is the maximum area of a raster canvas.
const MaxPixels = 67108864

// MaxModule is the maximum module or font size.
const MaxModule = 1024

// ErrTooLarge indicates that the render canvas exceeds a size limit.
var ErrTooLarge = errors.New("barcode canvas too large")

// ErrUnsupportedFormat indicates that the format cannot carry the requested output.
var ErrUnsupportedFormat = errors.New("unsupported barcode format")

// Format identifies an output format.
type Format uint8

const (
	// SVGFormat renders scalable vector markup.
	SVGFormat Format = iota
	// HTMLFormat renders positioned HTML elements.
	HTMLFormat
	// PNGFormat renders a PNG image.
	PNGFormat
	// JPEGFormat renders a JPEG image.
	JPEGFormat
)

// ContentType returns the MIME type for a supported format.
func (f Format) ContentType() string {
	switch f {
	case SVGFormat:
		return "image/svg+xml"
	case HTMLFormat:
		return "text/html; charset=utf-8"
	case PNGFormat:
		return "image/png"
	case JPEGFormat:
		return "image/jpeg"
	default:
		return ""
	}
}

type renderOptions struct {
	logo                                        barcodeLogo
	padding                                     int
	inline                                      bool
	foreground                                  color.NRGBA
	css                                         string
	background                                  color.NRGBA
	barWidth, height, moduleWidth, moduleHeight float64
	showCode                                    *bool
	fontSize                                    int
}

// Option1D configures a linear generator.
type Option1D interface{ apply1D(*renderOptions) error }

// Option2D configures a matrix generator.
type Option2D interface{ apply2D(*renderOptions) error }

// Option configures either kind of generator.
type Option interface {
	Option1D
	Option2D
}

type sharedOption func(*renderOptions) error

func (f sharedOption) apply1D(o *renderOptions) error { return f(o) }
func (f sharedOption) apply2D(o *renderOptions) error { return f(o) }

type linearOption func(*renderOptions) error

func (f linearOption) apply1D(o *renderOptions) error { return f(o) }

type matrixOption func(*renderOptions) error

func (f matrixOption) apply2D(o *renderOptions) error { return f(o) }

// New1D creates a linear generator with the supplied render options.
func New1D(opts ...Option1D) (Generator1D, error) { return Generator1D{}.With(opts...) }

// New2D creates a matrix generator with the supplied render options.
func New2D(opts ...Option2D) (Generator2D, error) { return Generator2D{}.With(opts...) }

// With returns a copy with the supplied render options applied in order.
func (g Generator1D) With(opts ...Option1D) (Generator1D, error) {
	for _, opt := range opts {
		if opt == nil {
			return Generator1D{}, ErrInvalidOption
		}
		if err := opt.apply1D(&g.options); err != nil {
			return Generator1D{}, err
		}
	}
	return g, nil
}

// With returns a copy with the supplied render options applied in order.
func (g Generator2D) With(opts ...Option2D) (Generator2D, error) {
	for _, opt := range opts {
		if opt == nil {
			return Generator2D{}, ErrInvalidOption
		}
		if err := opt.apply2D(&g.options); err != nil {
			return Generator2D{}, err
		}
	}
	return g, nil
}

// Padding sets the blank margin around the barcode in pixels.
func Padding(p int) Option {
	return sharedOption(func(o *renderOptions) error {
		if p < 0 {
			return ErrInvalidOption
		}
		o.padding = p
		return nil
	})
}

// InlineSVG omits the XML declaration and doctype when enabled.
func InlineSVG(inline bool) Option {
	return sharedOption(func(o *renderOptions) error { o.inline = inline; return nil })
}

// Foreground sets the bar or cell color.
func Foreground(c color.NRGBA) Option {
	return sharedOption(func(o *renderOptions) error {
		o.foreground = c
		if c.A == 255 {
			o.css = fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
		} else {
			alpha := strings.TrimRight(strings.TrimRight(strconv.FormatFloat(float64(c.A)/255, 'f', 3, 64), "0"), ".")
			o.css = fmt.Sprintf("rgba(%d,%d,%d,%s)", c.R, c.G, c.B, alpha)
		}
		return nil
	})
}

// Background fills PNG's otherwise transparent canvas with an opaque color.
func Background(c color.NRGBA) Option {
	return sharedOption(func(o *renderOptions) error {
		if c.A != 255 {
			return ErrInvalidOption
		}
		o.background = c
		return nil
	})
}

func validSize(n, limit float64) bool { return n > 0 && n <= limit && !math.IsNaN(n) }

// BarWidth sets the width of one linear module in pixels.
func BarWidth(w float64) Option1D {
	return linearOption(func(o *renderOptions) error {
		if !validSize(w, MaxModule) {
			return ErrInvalidOption
		}
		o.barWidth = w
		return nil
	})
}

// Height sets the linear content height in pixels.
func Height(h float64) Option1D {
	return linearOption(func(o *renderOptions) error {
		if !validSize(h, MaxSide) {
			return ErrInvalidOption
		}
		o.height = h
		return nil
	})
}

// ShowCode controls whether the human-readable label is drawn.
func ShowCode(show bool) Option1D {
	return linearOption(func(o *renderOptions) error { o.showCode = &show; return nil })
}

// FontSize sets the font size of the HTML label.
func FontSize(size int) Option1D {
	return linearOption(func(o *renderOptions) error {
		if size < 1 || size > MaxModule {
			return ErrInvalidOption
		}
		o.fontSize = size
		return nil
	})
}

// ModuleSize sets the matrix column width and row height in pixels.
func ModuleSize(w, h float64) Option2D {
	return matrixOption(func(o *renderOptions) error {
		if !validSize(w, MaxModule) || !validSize(h, MaxModule) {
			return ErrInvalidOption
		}
		o.moduleWidth, o.moduleHeight = w, h
		return nil
	})
}

// ForegroundCSS sets a named, hexadecimal, or rgb() foreground color.
func ForegroundCSS(value string) Option {
	return sharedOption(func(o *renderOptions) error {
		if len(value) > 64 {
			return ErrInvalidOption
		}
		c, ok := parseCSSColor(value)
		if !ok {
			return ErrInvalidOption
		}
		o.css, o.foreground = value, c
		return nil
	})
}

func parseCSSColor(value string) (color.NRGBA, bool) {
	if c, ok := colornames.Map[strings.ToLower(value)]; ok {
		return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}, true
	}
	if (len(value) == 4 || len(value) == 7) && value[0] == '#' {
		n, err := strconv.ParseUint(value[1:], 16, 24)
		for _, c := range value[1:] {
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				return color.NRGBA{}, false
			}
		}
		if err != nil {
			return color.NRGBA{}, false
		}
		if len(value) == 4 {
			return color.NRGBA{R: byte(n>>8) * 17, G: byte(n>>4&15) * 17, B: byte(n&15) * 17, A: 255}, true
		}
		return color.NRGBA{R: byte(n >> 16), G: byte(n >> 8), B: byte(n), A: 255}, true
	}
	if strings.HasPrefix(value, "rgb(") && strings.HasSuffix(value, ")") {
		fields := strings.Split(value[4:len(value)-1], ",")
		if len(fields) != 3 {
			return color.NRGBA{}, false
		}
		var rgb [3]byte
		for i, s := range fields {
			s = strings.Trim(s, " ")
			for _, c := range s {
				if c < '0' || c > '9' {
					return color.NRGBA{}, false
				}
			}
			n, err := strconv.ParseUint(s, 10, 8)
			if err != nil {
				return color.NRGBA{}, false
			}
			rgb[i] = byte(n)
		}
		return color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, true
	}
	return color.NRGBA{}, false
}
