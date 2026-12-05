# laravel-go-barcode

Go port of [`milon/barcode`](https://github.com/milon/barcode): generate 1D and 2D barcodes as SVG, HTML and PNG, and 1D barcodes as JPEG, for Go and Laravel for Go.

The module has two packages:

- `barcode` encodes and renders: 31 linear symbologies, QR Code, Data Matrix and PDF417 (with Macro
  PDF417), as SVG, HTML, PNG and, for linear symbols, JPEG. It has no web framework dependency.
- `laravelbarcode` installs the generators in a Laravel for Go application, adds template functions and
  HTTP responses, and stores PNG and JPEG files in a configured directory.

| If you want to… | Read |
| --- | --- |
| Install the package, render barcodes and use it in Laravel for Go | [Getting started](getting-started.md) |
| Find the Go equivalent of a PHP call, and what behaves differently | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
