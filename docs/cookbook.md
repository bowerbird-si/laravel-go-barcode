# Cookbook

Tested Go recipes for retail labels, Code 128 shipping labels, QR Code with a logo, PDF417 manifests, routes, templates and stored files.

The runnable recipes are verified by the tests in `cookbook_test.go` and `laravelbarcode/cookbook_test.go`, which compile and run them against this package's API. The shelf label, shipping label, QR Code and PDF417 recipes use only the `barcode` package. The route, template and stored file recipes use `laravelbarcode` in a Laravel for Go application.

## Print an EAN-13 or UPC-A shelf label {#retail}

Build a generator with a height that leaves room for the digits, render the SVG, and turn a wrong check digit into a message the person scanning can use. Give the encoder 12 digits and it adds the check digit; give it 13 and it checks yours.

```go
import (
	"errors"
	"fmt"

	"github.com/bowerbird-si/laravel-go-barcode"
)

func shelfLabel(code string) ([]byte, error) {
	gen, err := barcode.New1D(barcode.Height(40), barcode.Padding(10))
	if err != nil {
		return nil, err
	}
	svg, err := gen.SVG(code, barcode.EAN13)
	var wrong *barcode.CheckDigitError
	if errors.As(err, &wrong) {
		return nil, fmt.Errorf("check digit should be %d, but the code ends in %d", wrong.Expected, wrong.Supplied)
	}
	return svg, err
}
```

`shelfLabel("400638133393")` and `shelfLabel("4006381333931")` return the same SVG: 234 px wide and 60 px high, with the first digit to the left of the bars and the other twelve in two groups below them. `shelfLabel("4006381333932")` returns `check digit should be 1, but the code ends in 2`. `*CheckDigitError` always names both digits, and it matches `ErrCheckDigit` and `ErrInvalidCode` with `errors.Is`.

UPC-A takes 11 or 12 digits the same way: `gen.Encode("03600029145", barcode.UPCA)` makes `036000291452`. Both retail symbologies are 95 modules wide, which `bars.Width()` reports.

The default height of 30 pixels is too small for the digits in SVG, so `barcode.Generator1D{}` returns `ErrInvalidOption` for `EAN13`. Set `Height(40)`, or `ShowCode(false)` to leave the digits out. PNG, JPEG and HTML hide the digits unless you call `ShowCode(true)`, as PHP does; see [Troubleshooting](troubleshooting.md#heights) for the heights each format needs.

Retail input shorter than the symbol is padded on the left, and input that is too long, such as 14 digits for `EAN13`, is `ErrInvalidCode`. A dropped leading digit still makes a valid barcode, so check the length yourself when the application must catch it.

## Make a Code 128 shipping label {#shipping}

Encode the reference once with `Encode`, then render the same `Bars` in the formats you need. Set the module width, height, padding and colour on the generator.

```go
import (
	"github.com/bowerbird-si/laravel-go-barcode"
)

func shippingLabel(reference string) (svg, png []byte, err error) {
	gen, err := barcode.New1D(
		barcode.BarWidth(2),
		barcode.Height(80),
		barcode.Padding(10),
		barcode.ForegroundCSS("#1a1a1a"),
	)
	if err != nil {
		return nil, nil, err
	}
	bars, err := gen.Encode(reference, barcode.C128)
	if err != nil {
		return nil, nil, err
	}
	if svg, err = gen.Render(bars, barcode.SVGFormat); err != nil {
		return nil, nil, err
	}
	png, err = gen.Render(bars, barcode.PNGFormat)
	return svg, png, err
}
```

`C128` chooses the code subsets itself. For `SHIP-1042` the symbol is 123 modules wide, so the PNG is `123 × 2 + 2 × 10 = 266` px wide and `80 + 2 × 10 = 100` px high, and the SVG draws `SHIP-1042` under the bars. `bars.Code()` returns the original text.

`ForegroundCSS` writes the colour into SVG and HTML as you give it, and uses its RGB value for PNG and JPEG. `Foreground(color.NRGBA{...})` and `Background(color.NRGBA{...})` take colours as values; the PNG foreground must be opaque, and so must the background, so a translucent `Background` is `ErrInvalidOption` when you build the generator. A PNG is transparent unless you set a background. `gen.JPEG(reference, barcode.C128)` always draws on white.

Use `GS1128` only when the data is GS1 application identifiers. Each identifier goes in parentheses: `(01)09501101530003(17)261231(10)LOT42`. A string without them, such as `0950110153000`, is `ErrInvalidCode`, and the `*CodeError` names the byte where parsing stopped. Plain text belongs in `C128`.

## Print a QR Code with a logo {#qr}

Pick the error-correction level with `QRErrorCorrection`, give the generator the padding that makes the quiet zone, and add the logo for the PNG only. The logo is read by your code; the package never opens a path or URL.

```go
import (
	"github.com/bowerbird-si/laravel-go-barcode"
)

func qrLabel(url string, logo []byte) (svg, png []byte, err error) {
	qr, err := barcode.QR(barcode.QRErrorCorrection(barcode.QRHigh))
	if err != nil {
		return nil, nil, err
	}
	// 4 px modules and 16 px of padding: a four-module quiet zone on every side.
	gen, err := barcode.New2D(barcode.ModuleSize(4, 4), barcode.Padding(16))
	if err != nil {
		return nil, nil, err
	}
	if svg, err = gen.SVG(url, qr); err != nil {
		return nil, nil, err
	}
	// The logo applies to the PNG only, so the SVG uses the generator without it.
	withLogo, err := gen.With(barcode.LogoBytes(logo, 0.2))
	if err != nil {
		return nil, nil, err
	}
	png, err = withLogo.PNG(url, qr)
	return svg, png, err
}
```

For `https://example.test/item/7` at level H the grid is 33 modules square, so both outputs are `33 × 4 + 2 × 16 = 164` px on each side. `gen.Encode(url, qr)` returns a `Matrix`: `Width()` and `Height()` are in modules and `At(x, y)` reads one module, false outside the grid. The padding is the quiet zone: the grid itself has none, and without `Padding` a QR Code on a dark or busy page often fails to scan.

The logo needs a PNG: `SVG` and `HTML` with a logo return `ErrUnsupportedFormat`, and so does JPEG for any matrix symbol. The fraction is the logo's share of the width, above 0 and at most 1, clamped to 5 to 35 per cent. Use `QRHigh` with a logo so the covered modules can be recovered, and scan a printed sample before you print a run. `QRLow` is the default level.

## Split a manifest over PDF417 symbols {#pdf417}

A Macro PDF417 symbol carries one segment of a larger payload. `Macro(total, index, fileID, fields...)` sets the segment: the index is zero-based and below the total, and the file ID is the same in every segment.

```go
import (
	"github.com/bowerbird-si/laravel-go-barcode"
)

func manifestSymbols(parts []string, fileID int) ([]barcode.Matrix, error) {
	var symbols []barcode.Matrix
	for index, part := range parts {
		typ, err := barcode.PDF417(
			barcode.Macro(len(parts), index, fileID, barcode.FileName("manifest.txt")),
		)
		if err != nil {
			return nil, err
		}
		matrix, err := (barcode.Generator2D{}).Encode(part, typ)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, matrix)
	}
	return symbols, nil
}
```

For two parts and file ID 1, the types print as PHP's type strings, `PDF417,,,2,0,1,manifest.txt` and `PDF417,,,2,1,1,manifest.txt`; `typ.String()` writes them and `ParseType2D` reads them back. The last segment carries the final-segment marker. An index equal to the total, or a file ID of 900 or more, is `ErrInvalidOption`. Render each `Matrix` with `gen.Render(matrix, barcode.SVGFormat)` or ask the generator for `PNG` directly. A reader assembles the segments, so scan-test the full set.

For one inventory label, Data Matrix is smaller than QR Code. `Encode("LOT-2026-12-A", barcode.DataMatrix())` gives a square grid, 16 by 16 modules, and `Padding` of one module is the minimum quiet zone.

## Serve a barcode from a route {#routes}

`laravelbarcode.Response1D` renders with the application's defaults plus options for one call, and returns a response with status 200 and the format's content type. Map a code the symbology can't take to 422, so bad input doesn't look like a server fault.

```go
import (
	"errors"
	"net/http"

	"github.com/bowerbird-si/laravel-go-barcode"
	"github.com/bowerbird-si/laravel-go-barcode/laravelbarcode"
	"go.laravel.com/web"
)

func barcodeFailure(err error) *web.Response {
	if errors.Is(err, barcode.ErrInvalidCode) || errors.Is(err, barcode.ErrDataTooLong) {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	return web.Fail(err)
}

// In the routes:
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
```

The package options of `laravelbarcode.New` are the defaults; the tested application configures `Height(40)` for linear symbols, because the default height of 30 is too small for an EAN-13 label in SVG and returns `ErrInvalidOption`. The trailing options of each call change them for that call only. A request for `/labels/SHIP-1042/png` returns `image/png`. A route that renders `barcode.EAN13` answers 422 for a wrong check digit or a letter in the code, and the label route answers 422 for a reference of more than 1024 bytes. The code comes from the request, so keep your own limits as well: the linear limit is 1024 bytes, and the package refuses canvases above `MaxSide` and `MaxPixels` before it allocates them.

The same barcode never changes for the same code, so cache it.

## Show barcodes in a template {#templates}

Registering `laravelbarcode.New(...)` adds six template functions. They take the code and a PHP type string and return markup that is marked safe, so the template doesn't escape it again.

```html
<h1>Order {{ .Reference }}</h1>
<div class="label">{{ barcode1D .Reference "C128" }}</div>
<div class="qr">{{ barcode2D .URL "QRCODE,M" }}</div>
<img src="{{ barcode1DSrc .Reference "C128" }}" alt="">
```

`barcode1D` and `barcode2D` return inline SVG without the XML declaration. `barcode1DHTML` and `barcode2DHTML` return HTML, and `barcode1DSrc` and `barcode2DSrc` return a PNG data URI for `<img src>`. The generators use the defaults you gave `laravelbarcode.Linear` and `laravelbarcode.Matrix`. The label text is escaped by the package, so a reference such as `<script>` shows as text. A code or type the package can't render makes the template fail with the same error as the Go call.

## Store label files {#store}

`StoreAs1D` and `StoreAs2D` render a PNG or JPEG into the store directory. Choose the file name in application code, from an order number you generated, and keep the barcode's data separate. Untrusted text in a name is how files overwrite each other.

```go
router.Get("/stored/{order}", func(r *web.Request) *web.Response {
	stored, err := laravelbarcode.StoreAs1D(
		r.Context(), "order-"+r.PathValue("order"), "SHIP "+r.PathValue("order"),
		barcode.C128, barcode.PNGFormat,
	)
	if err != nil {
		return barcodeFailure(err)
	}
	return web.Text(stored.URI)
})
```

With `StoreDir(dir)` and `StoreURL("/storage/barcodes")`, a request for `/stored/1042` writes `order-1042.png` and returns `/storage/barcodes/order-1042.png`. `Stored` has `Name`, `Path` and `URI`; the URI is empty without `StoreURL`.

A custom name keeps only its last path segment and takes the format's extension, so `../../escape.png` is stored as `escape.png` inside the directory and `labels/item-7` as `item-7.png`. Control characters, `<>:"|?*`, a trailing dot or space, and Windows device names such as `CON` are `ErrInvalidOption`. Without `StoreDir`, `Store1D` returns `laravelbarcode.ErrNoStore`. `StoreDir` must name a directory that exists. `StoreURL` takes a root-relative path or an HTTP or HTTPS URL, and is `ErrInvalidOption` for anything else: `barcodes`, `//cdn.test/barcodes`, `ftp://files.test/` and `/barcodes?x=1` all fail. Writing the same name again replaces the file.
