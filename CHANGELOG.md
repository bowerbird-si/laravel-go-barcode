# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Before, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-barcode v0.1.0
    go.laravel.com v0.2.0
)
```

Upgrade both modules together:

```sh
go get github.com/bowerbird-si/laravel-go-barcode@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

After, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-barcode v0.2.0
    go.laravel.com v0.3.0
)
```

No changes to calls to this package are needed.

## [0.1.0] - 2026-12-05

### Added

- Encode 31 linear barcode types and QR Code, Data Matrix, PDF417, and Macro PDF417.
- Render linear barcodes as SVG, HTML, PNG, or JPEG, and matrix barcodes as SVG, HTML, or PNG.
- Integrate with Laravel for Go through typed generators, HTTP responses, safe template helpers, and atomic barcode storage.
- Verify 205 shared PHP fixtures and document intentional differences. Bounds cover encoded input, render dimensions, and logo decoding.
