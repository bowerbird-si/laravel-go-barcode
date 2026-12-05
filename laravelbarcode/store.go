package laravelbarcode

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/bowerbird-si/laravel-go-barcode"
	"go.laravel.com"
)

// ErrNoStore indicates that no barcode storage directory was configured.
var ErrNoStore = errors.New("barcode storage directory is not configured")

// Stored records the basename, absolute path and optional public URI of a saved barcode.
type Stored struct{ Name, Path, URI string }

// Store1D renders a linear barcode and stores it under the default slug.
func Store1D(ctx context.Context, code string, typ barcode.Type1D, f barcode.Format, opts ...barcode.Option1D) (Stored, error) {
	return StoreAs1D(ctx, "", code, typ, f, opts...)
}

// StoreAs1D renders and stores a linear barcode with an optional custom basename.
func StoreAs1D(ctx context.Context, filename, code string, typ barcode.Type1D, f barcode.Format, opts ...barcode.Option1D) (Stored, error) {
	return laravel.ServicesOf[Package](ctx).store1D(filename, code, typ, f, opts)
}

func (p Package) store1D(filename, code string, typ barcode.Type1D, f barcode.Format, opts []barcode.Option1D) (Stored, error) {
	if p.dir == "" {
		return Stored{}, ErrNoStore
	}
	ext := ".png"
	switch f {
	case barcode.PNGFormat:
	case barcode.JPEGFormat:
		ext = ".jpg"
	default:
		return Stored{}, barcode.ErrUnsupportedFormat
	}
	g, err := p.linear.With(opts...)
	if err != nil {
		return Stored{}, err
	}
	data, err := g.Generate(code, typ, f)
	if err != nil {
		return Stored{}, err
	}
	name, err := storageName(filename, code, ext)
	if err != nil {
		return Stored{}, err
	}
	return p.store(name, data)
}

// Store2D renders a matrix barcode and stores it under the default slug.
func Store2D(ctx context.Context, code string, typ barcode.Type2D, f barcode.Format, opts ...barcode.Option2D) (Stored, error) {
	return StoreAs2D(ctx, "", code, typ, f, opts...)
}

// StoreAs2D renders and stores a matrix barcode with an optional custom basename.
func StoreAs2D(ctx context.Context, filename, code string, typ barcode.Type2D, f barcode.Format, opts ...barcode.Option2D) (Stored, error) {
	return laravel.ServicesOf[Package](ctx).store2D(filename, code, typ, f, opts)
}

func (p Package) store2D(filename, code string, typ barcode.Type2D, f barcode.Format, opts []barcode.Option2D) (Stored, error) {
	if p.dir == "" {
		return Stored{}, ErrNoStore
	}
	if f != barcode.PNGFormat {
		return Stored{}, barcode.ErrUnsupportedFormat
	}
	g, err := p.matrix.With(opts...)
	if err != nil {
		return Stored{}, err
	}
	data, err := g.Generate(code, typ, f)
	if err != nil {
		return Stored{}, err
	}
	name, err := storageName(filename, code+typ.String(), ".png")
	if err != nil {
		return Stored{}, err
	}
	return p.store(name, data)
}

func (p Package) store(name string, data []byte) (Stored, error) {
	root, err := os.OpenRoot(p.dir)
	if err != nil {
		return Stored{}, err
	}
	defer root.Close()
	temp := ".barcode-" + rand.Text()
	file, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return Stored{}, err
	}
	defer root.Remove(temp)
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return Stored{}, err
	}
	if err := file.Chmod(0644); err != nil {
		return Stored{}, err
	}
	if err := file.Sync(); err != nil {
		return Stored{}, err
	}
	if err := file.Close(); err != nil {
		return Stored{}, err
	}
	if err := root.Rename(temp, name); err != nil {
		return Stored{}, err
	}
	result := Stored{Name: name, Path: filepath.Join(p.dir, name)}
	if p.base != "" {
		result.URI = strings.TrimRight(p.base, "/") + "/" + url.PathEscape(name)
	}
	return result, nil
}
