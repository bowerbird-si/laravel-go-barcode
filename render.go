package barcode

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Generate encodes and renders a linear barcode.
func (g Generator1D) Generate(code string, t Type1D, f Format) ([]byte, error) {
	b, err := g.Encode(code, t)
	if err != nil {
		return nil, err
	}
	return g.Render(b, f)
}

// Generate encodes and renders a matrix barcode.
func (g Generator2D) Generate(code string, t Type2D, f Format) ([]byte, error) {
	m, err := g.Encode(code, t)
	if err != nil {
		return nil, err
	}
	return g.Render(m, f)
}

// Render converts an encoded linear barcode to the given format.
func (g Generator1D) Render(b Bars, f Format) ([]byte, error) {
	if f.ContentType() == "" {
		return nil, ErrUnsupportedFormat
	}
	l, err := g.vectorLayout(b, f)
	if err != nil {
		return nil, err
	}
	switch f {
	case SVGFormat:
		return l.svg(g.options, "bars", b.retailDigits != ""), nil
	case HTMLFormat:
		return l.html(g.options, b.retailDigits != ""), nil
	default:
		return l.raster(g.options, f, true)
	}
}

// Render converts an encoded matrix barcode to SVG, HTML or PNG.
func (g Generator2D) Render(m Matrix, f Format) ([]byte, error) {
	if f.ContentType() == "" || f == JPEGFormat || (g.options.logo.pixels != nil && f != PNGFormat) {
		return nil, ErrUnsupportedFormat
	}
	l, err := g.vectorLayout(m, f)
	if err != nil {
		return nil, err
	}
	switch f {
	case SVGFormat:
		return l.svg(g.options, "elements", false), nil
	case HTMLFormat:
		return l.html(g.options, false), nil
	default:
		return l.raster(g.options, f, false)
	}
}

func (l vectorLayout) raster(o renderOptions, f Format, linear bool) ([]byte, error) {
	w, h := int(l.width), int(l.height)
	if w == 0 || h == 0 || int64(w)*int64(h) > MaxPixels {
		return nil, ErrTooLarge
	}
	foreground := o.foreground
	if o.css == "" {
		foreground = color.NRGBA{A: 255}
	}
	if foreground.A != 255 {
		return nil, ErrInvalidOption
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	bg := o.background
	if f == JPEGFormat {
		bg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	if bg.A == 0 {
		// Keep the unassociated RGB of the transparent white PHP canvas.
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 255, 255, 255
		}
	} else {
		draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	}
	ink := image.NewUniform(foreground)
	for _, r := range l.rects {
		bottom := int(r.y + r.h)
		if linear {
			bottom++
		}
		rect := image.Rectangle{Min: image.Pt(int(r.x), int(r.y)), Max: image.Pt(int(r.x+r.w), bottom)}
		draw.Draw(img, rect.Intersect(img.Bounds()), ink, image.Point{}, draw.Src)
	}
	for _, label := range l.labels {
		d := font.Drawer{Dst: img, Src: ink, Face: basicfont.Face7x13}
		labelWidth := d.MeasureString(label.text).Ceil()
		x := int(label.x)
		switch label.align {
		case "center":
			x += (int(label.w) - labelWidth) / 2
		case "right":
			x += int(label.w) - labelWidth
		}
		d.Dot = fixed.P(x, h-int(l.padding)-basicfont.Face7x13.Descent)
		d.DrawString(label.text)
	}
	if o.logo.pixels != nil {
		o.logo.overlay(img)
	}
	var out bytes.Buffer
	if f == JPEGFormat {
		if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 100}); err != nil {
			return nil, err
		}
	} else if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func encodeString(data []byte, err error, prefix string) (string, error) {
	if err != nil {
		return "", err
	}
	return prefix + base64.StdEncoding.EncodeToString(data), nil
}

func writeBarcode(w io.Writer, data []byte, err error) error {
	if err != nil {
		return err
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func saveBarcode(path string, data []byte, err error) error {
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".barcode-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := writeBarcode(tmp, data, nil); err != nil {
		return err
	}
	if err := tmp.Chmod(0644); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// SVG encodes and renders a SVG barcode.
func (g Generator1D) SVG(code string, t Type1D) ([]byte, error) {
	return g.Generate(code, t, SVGFormat)
}

// HTML encodes and renders a HTML barcode.
func (g Generator1D) HTML(code string, t Type1D) ([]byte, error) {
	return g.Generate(code, t, HTMLFormat)
}

// PNG encodes and renders a PNG barcode.
func (g Generator1D) PNG(code string, t Type1D) ([]byte, error) {
	return g.Generate(code, t, PNGFormat)
}

// JPEG encodes and renders a JPEG barcode.
func (g Generator1D) JPEG(code string, t Type1D) ([]byte, error) {
	return g.Generate(code, t, JPEGFormat)
}

// Base64 returns the base64 encoding of a raster barcode.
func (g Generator1D) Base64(code string, t Type1D, f Format) (string, error) {
	if f != PNGFormat && f != JPEGFormat {
		return "", ErrUnsupportedFormat
	}
	data, err := g.Generate(code, t, f)
	return encodeString(data, err, "")
}

// DataURI returns a base64 data URI with the rendered barcode.
func (g Generator1D) DataURI(code string, t Type1D, f Format) (string, error) {
	data, err := g.Generate(code, t, f)
	return encodeString(data, err, "data:"+f.ContentType()+";base64,")
}

// WriteTo writes the rendered barcode to w.
func (g Generator1D) WriteTo(w io.Writer, code string, t Type1D, f Format) error {
	data, err := g.Generate(code, t, f)
	return writeBarcode(w, data, err)
}

// Save atomically writes a barcode to a file in an existing directory.
func (g Generator1D) Save(path, code string, t Type1D, f Format) error {
	data, err := g.Generate(code, t, f)
	return saveBarcode(path, data, err)
}

// SVG encodes and renders a SVG barcode.
func (g Generator2D) SVG(code string, t Type2D) ([]byte, error) {
	return g.Generate(code, t, SVGFormat)
}

// HTML encodes and renders a HTML barcode.
func (g Generator2D) HTML(code string, t Type2D) ([]byte, error) {
	return g.Generate(code, t, HTMLFormat)
}

// PNG encodes and renders a PNG barcode.
func (g Generator2D) PNG(code string, t Type2D) ([]byte, error) {
	return g.Generate(code, t, PNGFormat)
}

// Base64 returns the base64 encoding of a raster barcode.
func (g Generator2D) Base64(code string, t Type2D, f Format) (string, error) {
	if f != PNGFormat && f != JPEGFormat {
		return "", ErrUnsupportedFormat
	}
	data, err := g.Generate(code, t, f)
	return encodeString(data, err, "")
}

// DataURI returns a base64 data URI with the rendered barcode.
func (g Generator2D) DataURI(code string, t Type2D, f Format) (string, error) {
	data, err := g.Generate(code, t, f)
	return encodeString(data, err, "data:"+f.ContentType()+";base64,")
}

// WriteTo writes the rendered barcode to w.
func (g Generator2D) WriteTo(w io.Writer, code string, t Type2D, f Format) error {
	data, err := g.Generate(code, t, f)
	return writeBarcode(w, data, err)
}

// Save atomically writes a barcode to a file in an existing directory.
func (g Generator2D) Save(path, code string, t Type2D, f Format) error {
	data, err := g.Generate(code, t, f)
	return saveBarcode(path, data, err)
}
