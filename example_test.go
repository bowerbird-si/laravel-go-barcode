package barcode_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-barcode"
)

func Example() {
	generator, err := barcode.New1D(barcode.InlineSVG(true), barcode.Padding(10))
	if err != nil {
		panic(err)
	}
	svg, err := generator.SVG("SKU-1042", barcode.C128)
	if err != nil {
		panic(err)
	}
	qr, err := barcode.QR(barcode.QRErrorCorrection(barcode.QRHigh))
	if err != nil {
		panic(err)
	}
	uri, err := (barcode.Generator2D{}).DataURI("https://example.test/item/7", qr, barcode.PNGFormat)
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.HasPrefix(string(svg), "<svg "))
	fmt.Println(strings.HasPrefix(uri, "data:image/png;base64,"))
	// Output:
	// true
	// true
}
