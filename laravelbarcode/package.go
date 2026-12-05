// Package laravelbarcode integrates barcode generators and storage with Laravel for Go.
package laravelbarcode

import (
	"context"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/bowerbird-si/laravel-go-barcode"
	"go.laravel.com"
	"go.laravel.com/web"
)

// Package installs barcode generators and view helpers. Its zero value uses default settings.
type Package struct {
	linear    barcode.Generator1D
	matrix    barcode.Generator2D
	dir, base string
}

// Option configures the Laravel barcode package.
type Option interface{ apply(*Package) error }
type packageOption func(*Package) error

func (o packageOption) apply(p *Package) error { return o(p) }

// New prepares application-wide generators and storage settings.
func New(opts ...Option) (Package, error) {
	var p Package
	for _, o := range opts {
		if o == nil {
			return Package{}, barcode.ErrInvalidOption
		}
		if err := o.apply(&p); err != nil {
			return Package{}, err
		}
	}
	return p, nil
}

// Linear applies defaults to linear barcode rendering.
func Linear(opts ...barcode.Option1D) Option {
	frozen := append([]barcode.Option1D(nil), opts...)
	return packageOption(func(p *Package) error {
		g, err := p.linear.With(frozen...)
		if err != nil {
			return err
		}
		p.linear = g
		return nil
	})
}

// Matrix applies defaults to matrix barcode rendering.
func Matrix(opts ...barcode.Option2D) Option {
	frozen := append([]barcode.Option2D(nil), opts...)
	return packageOption(func(p *Package) error {
		g, err := p.matrix.With(frozen...)
		if err != nil {
			return err
		}
		p.matrix = g
		return nil
	})
}

// StoreDir configures the existing directory used by file stores.
func StoreDir(dir string) Option {
	return packageOption(func(p *Package) error {
		if dir == "" {
			return barcode.ErrInvalidOption
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return barcode.ErrInvalidOption
		}
		st, err := os.Stat(abs)
		if err != nil || !st.IsDir() {
			return barcode.ErrInvalidOption
		}
		p.dir = abs
		return nil
	})
}

// StoreURL configures an absolute HTTP(S) URL or a root-relative public path.
func StoreURL(base string) Option {
	return packageOption(func(p *Package) error {
		u, err := url.Parse(base)
		if err != nil || strings.ContainsAny(base, "?#\\") || u.Opaque != "" || u.User != nil {
			return barcode.ErrInvalidOption
		}
		if u.IsAbs() {
			if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
				return barcode.ErrInvalidOption
			}
		} else if !strings.HasPrefix(base, "/") || strings.HasPrefix(base, "//") {
			return barcode.ErrInvalidOption
		}
		p.base = base
		return nil
	})
}

// Register installs generators and the SVG, HTML, and PNG source view helpers.
func (p Package) Register(app *laravel.Registrar) error {
	app.Services(p)
	app.ViewFuncs(func(context.Context) template.FuncMap {
		return template.FuncMap{
			"barcode1D": p.inline1D, "barcode2D": p.inline2D,
			"barcode1DHTML": p.html1D, "barcode2DHTML": p.html2D,
			"barcode1DSrc": p.src1D, "barcode2DSrc": p.src2D,
		}
	})
	return nil
}

func response(body []byte, err error, f barcode.Format) (*web.Response, error) {
	if err != nil {
		return nil, err
	}
	header := make(http.Header)
	header.Set("Content-Type", f.ContentType())
	return &web.Response{Status: http.StatusOK, Header: header, Body: body}, nil
}

// From1D returns the generator installed on the current Laravel application.
func From1D(ctx context.Context) barcode.Generator1D { return laravel.ServicesOf[Package](ctx).linear }

// Response1D renders a barcode response with the selected format's content type.
func Response1D(ctx context.Context, code string, typ barcode.Type1D, f barcode.Format, opts ...barcode.Option1D) (*web.Response, error) {
	g, err := From1D(ctx).With(opts...)
	if err != nil {
		return nil, err
	}
	body, err := g.Generate(code, typ, f)
	return response(body, err, f)
}

func (p Package) inline1D(code, spec string, opts ...barcode.Option1D) (template.HTML, error) {
	g, typ, err := p.prepare1D(spec, opts)
	if err != nil {
		return "", err
	}
	g, err = g.With(barcode.InlineSVG(true))
	if err != nil {
		return "", err
	}
	out, err := g.SVG(code, typ)
	return template.HTML(out), err
}

func (p Package) html1D(code, spec string, opts ...barcode.Option1D) (template.HTML, error) {
	g, typ, err := p.prepare1D(spec, opts)
	if err != nil {
		return "", err
	}
	out, err := g.HTML(code, typ)
	return template.HTML(out), err
}

func (p Package) src1D(code, spec string, opts ...barcode.Option1D) (template.URL, error) {
	g, typ, err := p.prepare1D(spec, opts)
	if err != nil {
		return "", err
	}
	out, err := g.DataURI(code, typ, barcode.PNGFormat)
	return template.URL(out), err
}

func (p Package) prepare1D(spec string, opts []barcode.Option1D) (barcode.Generator1D, barcode.Type1D, error) {
	typ, err := barcode.ParseType1D(spec)
	if err != nil {
		return barcode.Generator1D{}, typ, err
	}
	g, err := p.linear.With(opts...)
	return g, typ, err
}

// From2D returns the generator installed on the current Laravel application.
func From2D(ctx context.Context) barcode.Generator2D { return laravel.ServicesOf[Package](ctx).matrix }

// Response2D renders a barcode response with the selected format's content type.
func Response2D(ctx context.Context, code string, typ barcode.Type2D, f barcode.Format, opts ...barcode.Option2D) (*web.Response, error) {
	g, err := From2D(ctx).With(opts...)
	if err != nil {
		return nil, err
	}
	body, err := g.Generate(code, typ, f)
	return response(body, err, f)
}

func (p Package) inline2D(code, spec string, opts ...barcode.Option2D) (template.HTML, error) {
	g, typ, err := p.prepare2D(spec, opts)
	if err != nil {
		return "", err
	}
	g, err = g.With(barcode.InlineSVG(true))
	if err != nil {
		return "", err
	}
	out, err := g.SVG(code, typ)
	return template.HTML(out), err
}

func (p Package) html2D(code, spec string, opts ...barcode.Option2D) (template.HTML, error) {
	g, typ, err := p.prepare2D(spec, opts)
	if err != nil {
		return "", err
	}
	out, err := g.HTML(code, typ)
	return template.HTML(out), err
}

func (p Package) src2D(code, spec string, opts ...barcode.Option2D) (template.URL, error) {
	g, typ, err := p.prepare2D(spec, opts)
	if err != nil {
		return "", err
	}
	out, err := g.DataURI(code, typ, barcode.PNGFormat)
	return template.URL(out), err
}

func (p Package) prepare2D(spec string, opts []barcode.Option2D) (barcode.Generator2D, barcode.Type2D, error) {
	typ, err := barcode.ParseType2D(spec)
	if err != nil {
		return barcode.Generator2D{}, typ, err
	}
	g, err := p.matrix.With(opts...)
	return g, typ, err
}
