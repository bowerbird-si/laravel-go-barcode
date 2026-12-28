# laravel-go-barcode

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-barcode/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-barcode/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-barcode) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-barcode/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20205%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27.0](https://img.shields.io/badge/Go-1.27.0-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Independent Go implementation of the behaviour of [`milon/barcode`](https://github.com/milon/barcode): generate 1D and 2D barcodes as SVG, HTML and PNG, and 1D barcodes as JPEG, for Go and Laravel for Go.

It covers all 31 linear symbologies of the PHP package (Code 39, Code 93, Code 128, GS1-128, EAN and
UPC, 2 of 5, MSI, postal codes, Codabar, Code 11 and Pharmacode) and QR Code, Data Matrix and PDF417,
including Macro PDF417. The root package `barcode` has no web framework dependency; the
`laravelbarcode` subpackage adds Laravel for Go services, template functions, responses and file
storage. Output is checked against fixtures recorded by running the PHP package.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-barcode@v0.3.0
```

```go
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
```

CI runs this example from [example_test.go](example_test.go).

The [guide](docs/getting-started.md) covers every format, the options, Laravel for Go and file storage.

## PHP parity

<!-- kit:parity -->
Follows [milon/barcode](https://github.com/milon/barcode) v13.6.0 (commit `aff97c2d830c`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 75 | 62 | 13 | 0 | 205 | 2026-12-05 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-barcode/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Most differences follow one rule: the port does not change the caller's data without saying so
([decision 0001](design/decisions/0001-keep-data-the-caller-can-read.md)).

**Encoding**

- **Codabar** keeps the start and stop letters (`A` to `D`) the caller supplies and adds `A` only at an
  end without one; a letter `A` to `D` inside the data is an error. PHP always adds `A` at both ends, so
  `A1234B` becomes `AA1234BA`.
- **Code 39 Full ASCII** (`C39E`, `C39E+`) **and Code 93** (`C93`) keep lowercase letters. PHP uppercases
  the input first, so `a` and `A` produce the same bars.
- **Vertical tab.** The same three types encode byte `0x0B` as the standards define it. PHP rejects it.
- **Code 128 control runs.** In automatic `C128`, a run of two or more bytes that needs the other subset
  gets a Code A or Code B latch; a Shift is used for one byte only. PHP can put one Shift before a run of
  control bytes, so a scanner reads back different bytes: for `41 42 03 04 04 42` PHP's symbol decodes
  as `41 42 03 64 64 42`, the port's as the input. For this case the test decodes the port's symbol
  instead of comparing bars with PHP's.
- **Empty 2 of 5.** `S25`, `S25+`, `I25` and `I25+` need at least one digit (`ErrInvalidCode`). PHP draws
  a symbol from empty input.
- **QR backslash and zero.** The two-byte payload `\0` (`0x5C 0x30`) is encoded and decodes back.
  PHP rejects it.

**Options and output**

- **Negative padding** is `ErrInvalidOption`. PHP clamps it to 0.
- **Escaping.** Label text is escaped and CSS colours are validated before they go into SVG or HTML.
  PHP writes both unescaped.
- **Text that does not fit** is `ErrInvalidOption`. With the default height of 30, an `EAN8`, `EAN13`,
  `UPCA` or `UPCE` SVG with its digits needs `Height(31)` or more. PHP draws the digits over the bars, or
  negative bar heights for other types. For IMB, RMS4CC and KIX, a visible label needs at least 39 pixels in SVG, 42 in PNG or JPEG, and 75 in HTML at the default font size.
- **Limits.** Input length, canvas size, module and font size, logo size and type strings have fixed
  limits (`MaxSide`, `MaxPixels`, `MaxModule`, `MaxLinearInputBytes`, `MaxInputBytes`, `MaxLogoBytes`
  and others); exceeding one is an error before anything is allocated. PHP has no limits.

**Laravel for Go and stored files**

- **Configuration** is programmatic: `laravelbarcode.New` with `StoreDir` and `StoreURL`. PHP publishes
  a config file with `barcode.store_path`.
- **File names.** For ASCII codes the default file name is the same slug PHP produces. For other text the
  port transliterates Latin-1 and Latin Extended-A letters (`é` to `e`, `ß` to `ss`, `Ø` to `o`, `Ł` to
  `l`, `Œ` to `oe`) and drops letters of other scripts: the slug of `Straße 界` is `strasse`. Other scripts can produce different names from PHP. The parity fixtures cover ASCII names only.

Use trusted application assets with `LogoBytes`. Image decoding is bounded by the package's byte and pixel limits.

**Matrix symbols.** QR Code, Data Matrix and PDF417 can have a different module grid from PHP's, because
each implementation chooses the QR mask, the compaction modes and the symbol size itself (PHP's own QR
output changes from run to run). Given the same grid, SVG and HTML are byte-identical to PHP's; tests
render the grids recorded from PHP and compare the bytes. The tests use separate decoder paths to check that each Go symbol
reads back as the input, with the requested error correction and Macro PDF417 fields.

`design/SPEC.md`, section 9, specifies every difference in full, including the stricter input checks
for retail, postal, Pharmacode and GS1-128 codes, the validated matrix parameters and Macro PDF417.

## Provenance

This package is an independent implementation of the behaviour of
[milon/barcode](https://github.com/milon/barcode), which is licensed under LGPL-3.0. It was written from
public specifications and from the observed behaviour of the PHP package, and contains no code from it.
The parity fixtures are outputs recorded by running the PHP package.

**Nobody who writes code for this package reads, copies, translates or adapts the PHP package's source
files or its tests.** The specification (`design/SPEC.md`) was written by people who read them; the
implementation is written by people who work only from the specification, the public barcode standards,
the PHP package's documentation, the recorded output, and third-party implementations under MIT, BSD or
Apache-2.0 licences (read, depended on with a reason, or copied under their licence with a provenance
header and a notice in `NOTICE`). Section 0.1 of the specification has the details.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-barcode@v0.3.0
```

The root package needs no configuration: build a generator with `barcode.New1D` or `barcode.New2D`
and its options. For Laravel for Go, add `laravelbarcode.New(...)` to the application's packages; it
takes the default render options and, for stored files, an existing directory and its public URL. The
[guide](docs/index.md) has both.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-barcode` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27.0 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
43 tests · 205 PHP fixtures · 11 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-barcode`](https://github.com/bowerbird-si/laravel-rust-barcode) ([docs](https://oss.bowerbird.si/barcode/)): the Rust version of this package.
- [`laravel-go-qrcode`](https://github.com/bowerbird-si/laravel-go-qrcode) ([docs](https://oss.bowerbird.si/go-qrcode/)): styled QR codes with logos, gradients and Wi-Fi or vCard payloads.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [milon/barcode](https://github.com/milon/barcode); see [Provenance](#provenance).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
