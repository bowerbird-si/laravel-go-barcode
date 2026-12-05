package laravelbarcode

import (
	"errors"
	"github.com/bowerbird-si/laravel-go-barcode"
	"strings"
	"testing"
)

func TestStorageSlug(t *testing.T) {
	for input, want := range map[string]string{
		"SKU 1042":                          "sku-1042",
		"https://example.test/item/7QRCODE": "httpsexampletestitem7qrcode",
		"A@@B___C":                          "a-at-at-b-c",
		"Café / SKU.42":                     "cafe-sku42",
		"Straße_Øresund":                    "strasse-oresund",
		"Łódź Æsir Œuvre":                   "lodz-aesir-oeuvre",
		"İstanbul Đorđe Þór":                "istanbul-dorde-thor",
		"abc界Ж123":                          "abc123",
	} {
		t.Run(input, func(t *testing.T) {
			if got := storageSlug(input); got != want {
				t.Fatalf("slug = %q, want %q", got, want)
			}
		})
	}
}

func TestStorageNames(t *testing.T) {
	for _, tc := range []struct{ custom, defaultText, ext, want string }{
		{"", "SKU 1042", ".png", "sku-1042.png"},
		{"../x/label-42.png", "x", ".png", "label-42.png"},
		{`outside\card-9.jpeg`, "x", ".jpg", "card-9.jpg"},
		{".png", "fallback", ".jpg", "fallback.jpg"},
		{"Mixed Case.JPG", "x", ".png", "Mixed Case.png"},
	} {
		name, err := storageName(tc.custom, tc.defaultText, tc.ext)
		if err != nil || name != tc.want {
			t.Fatalf("storage name = %q, %v; want %q", name, err, tc.want)
		}
	}
	for _, custom := range []string{".", "..", "a\x00b", "file:stream", "CON.jpeg"} {
		if _, err := storageName(custom, "fallback", ".png"); err == nil {
			t.Fatalf("accepted unsafe name %q", custom)
		}
	}
}

func FuzzStorageName(f *testing.F) {
	f.Add("../label-42.PNG", "SKU 1042")
	f.Add(`nested\card-9.jpeg`, "Straße")
	f.Add("", "Café / SKU.42")
	f.Fuzz(func(t *testing.T, custom, code string) {
		if len(custom)+len(code) > 4096 {
			return
		}
		name, err := storageName(custom, code, ".png")
		if err != nil {
			if !errors.Is(err, barcode.ErrInvalidOption) {
				t.Fatal(err)
			}
			return
		}
		if name == ".png" || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".png") || len(name) > 255 {
			t.Fatalf("unusable storage name %q", name)
		}
	})
}
