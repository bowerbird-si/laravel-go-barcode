package laravelbarcode_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-barcode"
	"github.com/bowerbird-si/laravel-go-barcode/laravelbarcode"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// The recipes of docs/cookbook.md for Laravel for Go, compiled and run.

// barcodeFailure answers a request whose code the symbology cannot take with 422, and anything else
// as the server error it is.
func barcodeFailure(err error) *web.Response {
	if errors.Is(err, barcode.ErrInvalidCode) || errors.Is(err, barcode.ErrDataTooLong) {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	return web.Fail(err)
}

// Recipe 5: routes that return a PNG and a retail SVG, and an order page with both barcodes.

const orderPage = `<h1>Order {{ .Reference }}</h1>
<div class="label">{{ barcode1D .Reference "C128" }}</div>
<div class="qr">{{ barcode2D .URL "QRCODE,M" }}</div>
<img src="{{ barcode1DSrc .Reference "C128" }}" alt="">`

func newApp(t *testing.T, store string) *laravel.App {
	t.Helper()
	pkg, err := laravelbarcode.New(
		laravelbarcode.Linear(barcode.BarWidth(2), barcode.Height(40)),
		laravelbarcode.Matrix(barcode.ModuleSize(4, 4), barcode.Padding(16)),
		laravelbarcode.StoreDir(store),
		laravelbarcode.StoreURL("/storage/barcodes"),
	)
	if err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{pkg},
		Views:    fstest.MapFS{"order.html": {Data: []byte(orderPage)}},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/labels/{reference}/png", func(r *web.Request) *web.Response {
				resp, err := laravelbarcode.Response1D(
					r.Context(), r.PathValue("reference"), barcode.C128, barcode.PNGFormat,
					barcode.Height(80), barcode.Padding(10),
				)
				if err != nil {
					return barcodeFailure(err)
				}
				resp.Header.Set("Cache-Control", "private, max-age=3600")
				return resp
			})
			router.Get("/retail/{code}/svg", func(r *web.Request) *web.Response {
				resp, err := laravelbarcode.Response1D(r.Context(), r.PathValue("code"), barcode.EAN13, barcode.SVGFormat)
				if err != nil {
					return barcodeFailure(err)
				}
				return resp
			})
			router.Get("/orders/{reference}", func(r *web.Request) *web.Response {
				return web.View("order", map[string]any{
					"Reference": r.PathValue("reference"),
					"URL":       "https://example.test/o/" + r.PathValue("reference"),
				})
			})
			router.Get("/stored/{order}", func(r *web.Request) *web.Response {
				// The file name is the order number the application generated. The barcode's
				// data is separate, and can be anything the symbology takes.
				stored, err := laravelbarcode.StoreAs1D(
					r.Context(), "order-"+r.PathValue("order"), "SHIP "+r.PathValue("order"), barcode.C128, barcode.PNGFormat,
				)
				if err != nil {
					return barcodeFailure(err)
				}
				return web.Text(stored.URI)
			})
			router.Get("/stored-as/{name}", func(r *web.Request) *web.Response {
				stored, err := laravelbarcode.StoreAs2D(
					r.Context(), r.URL.Query().Get("name"), "https://example.test", barcode.DataMatrix(), barcode.PNGFormat,
				)
				if err != nil {
					return barcodeFailure(err)
				}
				return web.Text(stored.Name)
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func get(app *laravel.App, uri string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, uri, nil))
	return response
}

func TestCookbookRoutesAndTemplates(t *testing.T) {
	app := newApp(t, t.TempDir())

	png := get(app, "/labels/SHIP-1042/png")
	if png.Code != http.StatusOK || png.Header().Get("Content-Type") != "image/png" ||
		png.Header().Get("Cache-Control") != "private, max-age=3600" || !strings.HasPrefix(png.Body.String(), "\x89PNG") {
		t.Fatalf("PNG route: %d %v", png.Code, png.Header())
	}

	svg := get(app, "/retail/4006381333931/svg")
	// The application's linear height is 40, so the digits fit under the bars.
	if svg.Code != http.StatusOK || svg.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(svg.Body.String(), ">006381<") {
		t.Fatalf("SVG route: %d %.200s", svg.Code, svg.Body)
	}

	// A wrong check digit, a letter in an EAN-13 and an over-long code are 422, not 500.
	for _, uri := range []string{"/retail/4006381333930/svg", "/retail/abc/svg", "/labels/" + strings.Repeat("A", 1025) + "/png"} {
		if got := get(app, uri).Code; got != http.StatusUnprocessableEntity {
			t.Fatalf("%.40s returned %d", uri, got)
		}
	}

	// A page with two inline SVGs and a PNG data URI. The label text is escaped by the package.
	page := get(app, "/orders/SHIP-1042").Body.String()
	if strings.Count(page, "<svg ") != 2 || !strings.Contains(page, `src="data:image/png;base64,`) || strings.Contains(page, "<?xml") {
		t.Fatalf("order page %.300s", page)
	}
	hostile := get(app, "/orders/%3Cscript%3E").Body.String()
	if strings.Contains(hostile, "<script>") || !strings.Contains(hostile, "&lt;script&gt;") {
		t.Fatalf("hostile page %.600s", hostile)
	}
}

// Recipe 6: storing label files without trusting the barcode's data for the file name.

func TestCookbookStoredLabels(t *testing.T) {
	dir := t.TempDir()
	app := newApp(t, dir)

	response := get(app, "/stored/1042")
	if response.Code != http.StatusOK || response.Body.String() != "/storage/barcodes/order-1042.png" {
		t.Fatalf("stored: %d %q", response.Code, response.Body)
	}
	data, err := os.ReadFile(filepath.Join(dir, "order-1042.png"))
	if err != nil || !strings.HasPrefix(string(data), "\x89PNG") {
		t.Fatalf("stored file: %v", err)
	}

	// A custom name keeps only its last path segment and takes the format's extension.
	for name, want := range map[string]string{
		"../../escape.png": "escape.png",
		"labels/item-7":    "item-7.png",
		"a%2Fb%5Cc":        "c.png",
	} {
		response := get(app, "/stored-as/x?name="+name)
		if response.Code != http.StatusOK || response.Body.String() != want {
			t.Fatalf("%q: %d %q, want %q", name, response.Code, response.Body, want)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape.png")); !os.IsNotExist(err) {
		t.Fatalf("a file left the store directory: %v", err)
	}
	// Names Windows reserves are refused.
	if got := get(app, "/stored-as/x?name=CON").Code; got != http.StatusInternalServerError {
		t.Fatalf("CON returned %d", got)
	}

	// The same name overwrites the same file.
	get(app, "/stored/1042")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != "c.png,escape.png,item-7.png,order-1042.png" {
		t.Fatalf("store directory holds %v", names)
	}
}

func TestCookbookStoreNeedsADirectory(t *testing.T) {
	pkg, err := laravelbarcode.New()
	if err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/stored", func(r *web.Request) *web.Response {
				if _, err := laravelbarcode.Store1D(r.Context(), "SKU-1", barcode.C128, barcode.PNGFormat); !errors.Is(err, laravelbarcode.ErrNoStore) {
					return web.Fail(err)
				}
				return web.Text("no store")
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if body := get(app, "/stored").Body.String(); body != "no store" {
		t.Fatalf("got %q", body)
	}

	// StoreDir must name a directory that exists, and StoreURL a root-relative path or an HTTP(S) URL.
	if _, err := laravelbarcode.New(laravelbarcode.StoreDir(filepath.Join(t.TempDir(), "missing"))); !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatalf("missing directory: %v", err)
	}
	for _, bad := range []string{"barcodes", "//cdn.test/barcodes", "ftp://files.test/", "/barcodes?x=1"} {
		if _, err := laravelbarcode.New(laravelbarcode.StoreURL(bad)); !errors.Is(err, barcode.ErrInvalidOption) {
			t.Fatalf("StoreURL(%q): %v", bad, err)
		}
	}
}
