package laravelbarcode

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-barcode"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestLaravelBarcodeIntegration(t *testing.T) {
	pkg, err := New(Linear(barcode.InlineSVG(false)), StoreDir(t.TempDir()), StoreURL("/barcodes"))
	if err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{pkg},
		Views: fstest.MapFS{
			"ticket.html": {Data: []byte(`{{ barcode1D "ABC" "c39" }}{{ barcode1DHTML "ABC" "c39" }}{{ barcode2D "ABC" "qrcode" }}<img src="{{ barcode2DSrc "ABC" "qrcode" }}">`)},
		},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/ticket", func(*web.Request) *web.Response { return web.View("ticket", nil) })
			router.Get("/barcode.png", func(r *web.Request) *web.Response {
				resp, err := Response1D(r.Context(), "SKU-42", barcode.C39, barcode.PNGFormat)
				if err != nil {
					return web.Fail(err)
				}
				return resp
			})
			router.Get("/stored", func(r *web.Request) *web.Response {
				stored, err := Store2D(r.Context(), "SKU-42", barcode.DataMatrix(), barcode.PNGFormat)
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(stored.URI)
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
	request := func(uri string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, uri, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", uri, response.Code, response.Body)
		}
		return response
	}
	page := request("/ticket").Body.String()
	if strings.Count(page, "<svg ") != 2 || !strings.Contains(page, "<div style=") || !strings.Contains(page, "data:image/png;base64,") || strings.Contains(page, "<?xml") {
		t.Fatalf("unexpected template output %.200q", page)
	}
	if got := request("/barcode.png").Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type %q", got)
	}
	if got := request("/stored").Body.String(); got != "/barcodes/sku-42datamatrix.png" {
		t.Fatalf("stored URI %q", got)
	}
}

func TestStoreConfig(t *testing.T) {
	for _, bad := range []string{"", "//host/path", "relative", "https://", "ftp://some.test", "https://some.test/?", "/images#fragment"} {
		if _, err := New(StoreURL(bad)); !errors.Is(err, barcode.ErrInvalidOption) {
			t.Fatalf("accepted %q: %v", bad, err)
		}
	}
	if _, err := New(StoreDir("")); !errors.Is(err, barcode.ErrInvalidOption) {
		t.Fatal(err)
	}
	if _, err := (Package{}).store1D("", "SKU-42", barcode.C39, barcode.PNGFormat, nil); !errors.Is(err, ErrNoStore) {
		t.Fatal(err)
	}
}

func FuzzStoreURL(f *testing.F) {
	for _, base := range []string{"/barcodes", "https://example.test/", "//external.test/", "/path?query"} {
		f.Add(base)
	}
	f.Fuzz(func(t *testing.T, base string) {
		p, err := New(StoreURL(base))
		if err != nil {
			if !errors.Is(err, barcode.ErrInvalidOption) {
				t.Fatal(err)
			}
			return
		}
		if p.base != base || strings.ContainsAny(base, "?#\\") || strings.HasPrefix(base, "//") {
			t.Fatalf("unexpected stored URL %q", p.base)
		}
	})
}
