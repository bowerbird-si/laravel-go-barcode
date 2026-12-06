# Troubleshooting

Find the error you got, the alphabet and length rule behind it, the heights a label needs and the limits that explain the rest.

## Errors {#errors}

Every error from the `barcode` package matches one of the values below with `errors.Is`. The message shown is what `Error()` returns.

| Error | Message | Cause and fix |
| --- | --- | --- |
| `ErrUnsupportedType` | unsupported barcode type | `ParseType1D` or `ParseType2D` got a name it doesn't know, or a `Type1D` or `Type2D` is the zero value. Names ignore ASCII case (`c128` works), but a linear name is not a matrix name: `QRCODE` is only for `ParseType2D`, and `EAN13` only for `ParseType1D`. |
| `ErrInvalidCode` | invalid barcode data | The data is outside the alphabet or length of the symbology. A `*CodeError` carries the type, the byte offset and the reason, never the data. See the [alphabets](#alphabets). |
| `ErrCheckDigit` | wrong barcode check digit: invalid barcode data | A full-length retail code ended in the wrong check digit. The error you get is a `*CheckDigitError`, whose own message is `EAN13: check digit 2, expected 1`; it has `Type`, `Expected` and `Supplied`, matches `ErrCheckDigit` and, through it, `ErrInvalidCode`. |
| `ErrDataTooLong` | barcode data too long | Linear data over 1024 bytes, matrix data over 16384 bytes, or data over what the symbol can hold, such as a QR Code with more than 7089 digits. |
| `ErrInvalidOption` | invalid barcode option | An option or type parameter is out of range. See [options and limits](#limits). Also returned for an unsafe stored file name and a bad `StoreDir` or `StoreURL`. |
| `ErrUnsupportedFormat` | unsupported barcode format | JPEG for a matrix symbol, a logo with SVG or HTML, or storing SVG or HTML in the Laravel store. `Save` and `WriteTo` accept SVG and HTML. |
| `ErrTooLarge` | barcode canvas too large | The picture would be over `MaxSide` (16384) pixels on a side or `MaxPixels` (67,108,864) in all. |
| `laravelbarcode.ErrNoStore` | barcode storage directory is not configured | `Store1D` or `Store2D` ran without `StoreDir`. |

`Save`, `WriteTo` and `laravelbarcode` storage can also return ordinary file errors, such as a missing directory. `Save` creates no directory and does not choose a format from the extension.

A `*CodeError` prints as `C39: character outside the Code 39 alphabet at byte 2`. The offset is `-1` and omitted when the whole input is at fault, as in `I25: empty input`.

## Alphabets and lengths {#alphabets}

| Type | Accepts | Notes |
| --- | --- | --- |
| `C39`, `C39Plus` | Digits, `A` to `Z`, `-` `.` `$` `/` `+` `%` and space | Lowercase letters are uppercased. `*` is an error. |
| `C39E`, `C39EPlus`, `C93` | Bytes 0 to 127 | Lowercase is kept and `0x0B` is encoded. PHP uppercases first and rejects `0x0B`. |
| `C128` | Bytes 0 to 127, and `0xF1` to `0xF4` as FNC1 to FNC4 | The subsets are chosen automatically. Bytes above 127 are `ErrInvalidCode`. |
| `C128A`, `C128B` | One subset: 0 to 95 (A) or 32 to 127 (B) | `ab12` in `C128A` fails at byte 0: A has no lowercase. |
| `C128C` | Digits, in pairs | An odd count is `expected an even number of digits`; a letter is `expected a decimal digit`. |
| `GS1128` | `(AI)value` groups | The identifier is two to four digits and must be a known one. The value has the length GS1 gives it and is printable ASCII. |
| `S25`, `S25Plus`, `I25`, `I25Plus` | Digits, at least one | An odd number of digits gets a leading zero. |
| `MSI`, `MSIPlus` | Digits and uppercase `A` to `F`, at least one | `12ab` fails at byte 2. |
| `Codabar` | Digits and `-` `$` `:` `/` `.` `+`, at least one | `A` to `D` first or last are that end's start and stop letters, and `A` fills a missing end. `A` to `D` inside the data is an error. |
| `Code11` | Digits and `-`, at least one | |
| `EAN2`, `EAN5`, `EAN8`, `EAN13`, `UPCA`, `UPCE` | Digits only | Up to 2, 5, 8, 13, 12 and 6 digits; longer is `invalid retail code length`. Shorter input is padded on the left. EAN-8, EAN-13 and UPC-A accept the check digit and verify it. |
| `POSTNET`, `PLANET` | Digits, hyphens and spaces | Hyphens and spaces are dropped. Nothing left is `empty postal data`. |
| `RMS4CC`, `KIX` | ASCII letters and digits, at least one | A space is an error. |
| `IMB` | 20 tracking digits whose second digit is 0 to 4, then optionally `-` and 5, 9 or 11 routing digits | |
| `Pharma`, `Pharma2T` | A number from 3 to 131070 (`Pharma`) or 4 to 64570080 (`Pharma2T`) | `0`, `1`, `2` and numbers above the range are outside the Pharmacode range. |
| `QR(...)`, `DataMatrix()` | Any bytes | A QR Code holds at most 7089 bytes, and `QRCODE,` with no level is level L. |
| `PDF417(...)` | Any bytes | See the [type strings](#type-strings). |

## Retail codes {#retail}

An EAN or UPC code with its full number of digits has its check digit checked. A shorter code is padded on the left with zeros and gets a computed digit:

| Type | Digits you give | What happens |
| --- | --- | --- |
| `EAN13` | 13 | The last digit must be the check digit, or `*CheckDigitError`. |
| `EAN13` | 1 to 12 | Padded to 12 digits and the check digit is added. |
| `UPCA` | 12, or 1 to 11 | The same with 12 digits in all. |
| `EAN8` | 8, or 1 to 7 | The same with 8 digits in all. |
| `UPCE` | 1 to 6 | Six digits of payload. A full eight-digit UPC-E is `invalid retail code length`. |

Because short input is accepted, a dropped leading digit still makes a valid barcode of a different product. Require exactly 12 or 13 digits yourself when that matters.

## Heights for labels {#heights}

A symbol with text must leave at least one pixel of bar after the text. With the default height of 30 and `ShowCode` on, that fails for some types and formats with `ErrInvalidOption`. SVG shows text by default; HTML, PNG and JPEG don't unless you call `ShowCode(true)`.

| Symbols | SVG | HTML, default font | Raster |
| --- | --- | --- | --- |
| `EAN8`, `EAN13`, `UPCA`, `UPCE` | 31 px | 33 px | 39 px in PNG, 22 px in JPEG |
| `IMB`, `RMS4CC`, `KIX` | 39 px | 75 px | 42 px |
| `POSTNET`, `PLANET`, `Pharma2T` | 26 px | 50 px | 28 px |

The raster column is for PNG and JPEG alike, except for the retail symbols: a JPEG prints the code centred, without digit groups, so it needs only 22 px. The two-row symbologies (`POSTNET`, `PLANET`, `Pharma2T`) fail at the default height of 30 in HTML only. For other symbologies the text takes part of the height. Use `Height(40)` for a labelled linear barcode, or `ShowCode(false)` to leave the text out. A larger `FontSize` needs more height in HTML.

## Type strings {#type-strings}

`ParseType2D` reads PHP's type strings, ignoring ASCII case, and `Type2D.String()` writes them back.

| String | Meaning | Errors |
| --- | --- | --- |
| `QRCODE`, `QRCODE,L`, `QRCODE,M`, `QRCODE,Q`, `QRCODE,H` | QR Code at that level; `QRCODE` and `QRCODE,` are level L | A level other than `L`, `M`, `Q` or `H`, a space in it, or more fields: `ErrInvalidOption`. |
| `DATAMATRIX` | Data Matrix | Any parameter: `ErrInvalidOption`. |
| `PDF417,aspect,level` | Aspect ratio above 0 and at most 100, default 2; error-correction level 0 to 8, or automatic | An aspect of 0 or 101, or a level of 9: `ErrInvalidOption`. |
| `PDF417,,,total,index,file,...` | Macro PDF417 | An index at or above the total, a total outside 1 to 99,999, a file ID above 899, more than 13 fields or a specification over 4096 bytes: `ErrInvalidOption`. |

## Options and limits {#limits}

| What | Limit |
| --- | --- |
| Linear data | 1024 bytes (`MaxLinearInputBytes`) |
| Matrix data | 16384 bytes (`MaxInputBytes`), then the symbol's own capacity |
| `BarWidth`, `Height`, `ModuleSize` | Above 0 and at most 1024 (`MaxModule`) for modules; `Height` up to 16384 |
| `FontSize` | 1 to 1024 |
| `Padding` | 0 or more; a negative value is `ErrInvalidOption`. PHP uses 0. |
| Picture | 16384 px per side (`MaxSide`), 67,108,864 px in all (`MaxPixels`), else `ErrTooLarge` |
| Colours | `ForegroundCSS`: a CSS colour name, `#rgb`, `#rrggbb` or `rgb(r, g, b)`. `Background` and the PNG foreground must be opaque. |
| Logo | Up to 16 MiB encoded (`MaxLogoBytes`), 4096 px per side (`MaxLogoSide`), 16,777,216 px (`MaxLogoPixels`); PNG, JPEG or GIF; fraction above 0 and at most 1, clamped to 5 to 35 per cent |

## Quiet zones {#quiet-zones}

Rendering adds no quiet zone unless you ask for one. A scanner needs blank space around the symbol, and without it a barcode on a dark or busy page often fails to scan.

- For a matrix symbol, set `Padding` to at least 4 modules for a QR Code and at least 1 module for a Data Matrix. With 4 px modules, that is `Padding(16)` and `Padding(4)`.
- For a linear symbol, leave at least 10 modules of blank space on each side: `Padding(20)` with 2 px modules. Retail symbols already leave room for the first and last digits.
- A PNG has a transparent background unless you set `Background`, so the padding shows whatever it is placed on. JPEG is always white.

## Pitfalls with each format {#formats}

- **Inline SVG.** `SVG` returns a full document with the XML declaration and doctype. Use `InlineSVG(true)` to put it in an HTML page, or the `barcode1D` template function, which is always inline. Leave it off for a `.svg` file or an `image/svg+xml` response.
- **Raster output.** `PNG` and `JPEG` text uses a bitmap font that differs from PHP's. Compare images by what they show, not by bytes.
- **HTML bars.** `HTML` draws one positioned `div` per bar. It is large for long codes and not a good choice for print.
- **Data URIs.** `Base64` returns only PNG or JPEG data with no prefix, as PHP's `getBarcodePNG` does. `DataURI` adds the prefix and accepts any format.
- **A logo needs PNG.** A configured logo makes matrix SVG and HTML return `ErrUnsupportedFormat`. Keep one generator with the logo for PNG and one without for markup, as the [cookbook](cookbook.md#qr) does.
- **Matrix grids.** The QR mask, Data Matrix compaction and symbol size can differ from PHP's. Test by scanning, not by comparing grids.

## Laravel for Go {#laravel}

- **Store directory.** `StoreDir` must name an existing directory when you build the package, or `New` returns `ErrInvalidOption`. There is no default and no fallback to the temporary directory.
- **Store URL.** `StoreURL` takes a root-relative path starting with one `/`, or an absolute HTTP or HTTPS URL. A query, a fragment, a backslash, user information or a `//host` path is `ErrInvalidOption`. Without it `Stored.URI` is empty.
- **Raster only.** The store writes PNG and JPEG for linear symbols and PNG for matrix symbols. SVG and HTML are `ErrUnsupportedFormat`.
- **File names.** The default name is a slug of the code, and of the type string for matrix symbols. Other scripts than Latin-1 and Latin Extended-A are dropped, and two codes can give the same slug. The second write replaces the first. Pass your own name for anything that isn't plain ASCII, and never build it from untrusted text.
- **Template functions.** `barcode1D`, `barcode1DHTML`, `barcode1DSrc` and their `2D` forms return an error when the code or type string is invalid, and the template fails to render.
- **Generators are values.** `From1D(ctx)` and `From2D(ctx)` return copies. Change them with `With`, which returns another copy, and never expect one request's options to reach the next.

## Next steps

- Review generator options and Laravel helpers in [Getting started](getting-started.md).
- Copy tested rendering workflows from the [Cookbook](cookbook.md).
- Compare `milon/barcode` differences in [Migrating from PHP](migrating-from-php.md).
