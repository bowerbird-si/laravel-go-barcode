# laravel-go-barcode

Independent Go implementation of the behaviour of [`milon/barcode`](https://github.com/milon/barcode): 1D and 2D barcodes as SVG, HTML and PNG, and 1D barcodes as JPEG, for Go and Laravel for Go.

The module has two packages:

- `barcode` encodes and renders: 31 linear symbologies, QR Code, Data Matrix and PDF417 (with Macro
  PDF417), as SVG, HTML, PNG and, for linear symbols, JPEG. It has no web framework dependency.
- `laravelbarcode` installs the generators in a Laravel for Go application, adds template functions and
  HTTP responses, and stores PNG and JPEG files in a configured directory.

Output is checked against 205 fixtures recorded by running the PHP package.

## Start

| If you want to… | Read |
| --- | --- |
| Install the package, render barcodes in each format and use it in Laravel for Go | [Getting started](getting-started.md) |

## Recipes and help

| If you want to… | Read |
| --- | --- |
| Copy tested recipes for retail labels, shipping labels, QR Code with a logo, PDF417 manifests, routes, templates and stored files | [Cookbook](cookbook.md) |
| Fix an error, an alphabet or length rule, a label height, a limit or a missing quiet zone | [Troubleshooting](troubleshooting.md) |

## Migrating

| If you want to… | Read |
| --- | --- |
| Find the Go equivalent of a PHP call, and what behaves differently | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
