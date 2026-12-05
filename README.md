# laravel-go-barcode

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-barcode/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-barcode/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%20205%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27.0](https://img.shields.io/badge/Go-1.27.0-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`milon/barcode`](https://github.com/milon/barcode): generate 1D and 2D barcodes as SVG, HTML and PNG, and 1D barcodes as JPEG, for Go and Laravel for Go.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-barcode
```

```go
package barcode_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-barcode"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(barcode.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [milon/barcode](https://github.com/milon/barcode) v13.6.0 (commit `aff97c2d830c`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 75 | 0 | 5 | 70 | 205 | 2026-12-05 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

This package differs from the PHP package where the PHP package changes the caller's data without saying so (`design/decisions/0001-keep-data-the-caller-can-read.md`):

- Codabar keeps the start and stop characters the caller supplies and adds `A` only where they are missing; the PHP package always adds `A` at both ends.
- Code 39 Full ASCII (`C39E`, `C39E+`) and Code 93 (`C93`) keep lowercase letters; the PHP package uppercases the input first.
- Code 39 Full ASCII and Code 93 encode the vertical tab (`0x0B`); the PHP package cannot encode it.
- Standard and Interleaved 2 of 5 (`S25`, `S25+`, `I25`, `I25+`) require at least one input digit. PHP derives a symbol from empty input.

For QR Code, Data Matrix and PDF417, the parity target is byte-identical SVG and HTML when
rendering the same module grid with equivalent options. Independent decoders verify that the
Go encoders preserve the input bytes and honour the requested parameters. Go and PHP can
produce different module grids because they choose QR masks, compaction modes and symbol
sizes independently.

Every other deliberate difference is specified in `design/SPEC.md`, section 9, and is listed here as it is implemented.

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

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-barcode` | `go.laravel.com` v0.2.0 | 1.27.0 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
21 tests · 205 PHP fixtures · 6 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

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
