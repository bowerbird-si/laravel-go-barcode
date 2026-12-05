# Threat model: `laravel-go-barcode`

`laravel-go-barcode` turns caller data into 1D and 2D barcodes as SVG, HTML, PNG and JPEG, decodes optional
logo images, and, through `laravelbarcode`, marks its output safe for templates and writes PNG and JPEG files
into a store directory. `kit.toml` sets `security_sensitive = true` because barcode content, symbology
strings, styling values and logo bytes often come from end users, and the output is embedded in pages.

This note covers v0.1.0. Section numbers refer to [SPEC.md](SPEC.md).

## Assets and trust boundaries

| Boundary | Untrusted (or possibly untrusted) inputs | Protected assets |
| --- | --- | --- |
| Encoding (`Encode`, `ParseType1D`, `ParseType2D`, the constructors) | Code bytes, symbology names, matrix specifications with Macro PDF417 fields | Process memory and CPU; correct, non-silent errors |
| Vector output (`SVG`, `HTML`, `barcode1D`, `barcode2D`, `barcode1DHTML`, `barcode2DHTML`) | Human-readable text (the code), foreground colours | The page that embeds the markup (script, attribute and style injection) |
| Raster output (`PNG`, `JPEG`, `barcode1DSrc`, `barcode2DSrc`, `Response*`) | Bar width, height, module size, padding, font size | Process memory and CPU |
| Logo decoding (`LogoBytes`, `Logo`) | Encoded image bytes, `image.Image` values | Process memory and CPU; the caller's image after the call |
| File storage (`laravelbarcode.Store*`, `StoreAs*`) | Code text (default name), custom filenames | The filesystem outside the store directory; existing files on a failed write |
| Public location (`StoreURL`, `Stored.URI`) | Stored filenames | URL structure of the returned link |

Trusted, application-controlled inputs: the store directory (`StoreDir`), the public base (`StoreURL`), the
path passed to `Generator1D.Save` and `Generator2D.Save`, the application-wide defaults (`Linear`,
`Matrix`), and any `image.Image` the application builds itself. A logo is an application asset: the package
never reads a logo from a path or URL (SPEC 5.6, difference 12), so whatever bytes reach `LogoBytes` were
chosen and read by the caller.

The package opens no network connections and reads no files. The only filesystem writes are `Save` and the
`laravelbarcode` store calls.

## Threats and mitigations

### 1. Resource exhaustion through input, canvas and options

**Threat.** Long input, huge module sizes, padding or heights, non-finite floats, or long symbology strings
make the encoder or rasteriser allocate or loop without bound. PHP has no limits.

**Mitigation.** Every limit is a package constant checked before memory is allocated (SPEC 5.7):

- `MaxLinearInputBytes` (1024) on entry of linear `Encode` (`linear.go`) and `MaxInputBytes` (16384) on entry
  of matrix `Encode` (`matrix.go`), both `ErrDataTooLong`; symbol capacity is checked by each encoder before
  it builds the symbol.
- `MaxSpecBytes` (4096) on entry of `ParseType2D`, and 255 bytes per Macro PDF417 text field
  (`type2d.go`), `ErrInvalidOption`.
- `validSize` (`render_options.go`) rejects zero, negative, NaN and values above the limit (so also
  infinities) for bar width and module size (`MaxModule`, 1024), height (`MaxSide`), and font size
  (1 to `MaxModule`). Negative padding is `ErrInvalidOption`.
- The canvas width and height are computed as floats and checked against `MaxSide` (16384) in the layout
  (`render_vector.go`) before any output is built; the raster then checks
  `int64(floor(w)) * int64(floor(h)) <= MaxPixels` (67108864) before `image.NewNRGBA` (`render.go`), so the
  multiplication cannot overflow. Both are `ErrTooLarge`.
- Vector output size follows from these bounds: at most 20480 linear elements and at most 583 × 274 matrix
  cells (SPEC 5.7).

Strict input validation replaces PHP's hangs and crashes on hostile input (difference 4): `PHARMA2T` with 0
or empty input, and `GS1-128` with bytes it cannot encode, fail with typed errors instead of not returning.

### 2. Logo decoding

**Threat.** A small encoded image declares huge dimensions (a decompression bomb), is malformed, or is an
unexpected format; or an `image.Image` reports huge bounds, is a typed nil, or is mutated by the caller after
the option is built.

**Mitigation** (`render_logo.go`, SPEC 5.6):

- `LogoBytes` checks `len(data) <= MaxLogoBytes` (16 MiB) and the fraction first, then reads only the image
  header with `image.DecodeConfig`, and decodes the pixels only when the header's width and height are each
  at most `MaxLogoSide` (4096) and their product, in 64-bit arithmetic, is at most `MaxLogoPixels` (16777216),
  and the format is `png`, `jpeg` or `gif`. GIF decoding stops at the first frame.
- `Logo` rejects nil and typed-nil images (checked through `reflect`) and checks the bounds with the same
  limits before it allocates its own RGBA copy. The copy means later changes to the caller's image do not
  reach the generator.
- Every failure is `ErrInvalidOption`; a bad logo is never ignored (PHP ignores it).
- A logo is accepted only for matrix PNG output; any other format is `ErrUnsupportedFormat` (`render.go`).
- The overlay box is never larger than the canvas: the logo is scaled down to fit and the margin is reduced
  to what the canvas allows, so no write lands outside the image.

### 3. Markup injection into SVG and HTML

**Threat.** The human-readable text or a colour string closes a tag, adds an attribute, or extends a CSS
declaration when the markup is embedded in a page. `laravelbarcode`'s view functions return
`template.HTML`, which `html/template` does not escape again. PHP writes both unescaped (difference 9).

**Mitigation:**

- Text is escaped before it is written (`escapeLabel`, `render_vector.go`): SVG text content escapes `&`, `<`
  and `>`; HTML text escapes `&`, `<`, `>`, `'` and `"`. C0 controls other than tab, line feed and carriage
  return, and the FNC bytes `0xF1` to `0xF4`, are removed, and invalid UTF-8 is replaced, so the output is
  well-formed XML and HTML (SPEC 5.2).
- `ForegroundCSS` accepts only a CSS colour name, `#rgb`, `#rrggbb` or `rgb(r, g, b)` with integers 0 to 255,
  at most 64 bytes (`parseCSSColor`, `render_options.go`). Anything else, including quotes, semicolons,
  `url(...)` or extra declarations, is `ErrInvalidOption`. Only a string that passed this check is written
  into the `fill` attribute or the `style` attribute verbatim. `Foreground(color.NRGBA)` is written from its
  numbers as `#rrggbb` or `rgba(...)`.
- All other numbers in the markup are formatted by the package from validated floats; no caller string
  reaches an attribute except the validated colour.
- The inline SVG view functions apply the caller's options and then force `InlineSVG(true)`, so no XML
  declaration or doctype lands inside a page. Only markup and data URIs produced by the package are marked
  `template.HTML` or `template.URL`; the symbology string from the template goes through `ParseType1D` or
  `ParseType2D` first (`laravelbarcode/package.go`).
- Errors never echo the input: `*CodeError` carries the symbology, the byte offset and a fixed reason
  (`linear.go`), so an error message rendered into a page cannot carry the payload.

### 4. File storage escape and partial writes

**Threat.** A code or custom filename containing `../`, `\`, absolute paths, control bytes or reserved
device names writes outside the store directory; a symlink inside it redirects a write; a failed write
leaves a truncated file over a good one.

**Mitigation** (SPEC 8, difference 13):

- `StoreDir` requires an existing directory and stores its absolute path (`package.go`).
- `storageName` (`laravelbarcode/names.go`) treats both slash styles as separators and keeps only the
  basename, strips one image extension, and appends the format's own extension. `validStorageStem` rejects
  the empty name, `.`, `..`, invalid UTF-8, a trailing dot or space, control characters, the characters
  `<>:"/\|?*`, and Windows device names. A name that fails is `ErrInvalidOption`. Only PNG and JPEG are
  stored; SVG and HTML are `ErrUnsupportedFormat`.
- Each store call opens the directory as an `os.Root` and creates, writes and renames only through it
  (`laravelbarcode/store.go`). `os.Root` refuses any path, including one through a symlink, that resolves
  outside the directory, so the name check is defence in depth rather than the only barrier.
- Writes are atomic: an exclusive (`O_EXCL`) temporary file with a random name and mode `0600`, then
  `Chmod 0644`, `Sync`, `Close` and `Rename` over the target. The temporary file is removed on every error
  path, so a failure never leaves a partial file at the target name.
- `StoreURL` accepts only an absolute `http`/`https` URL or a single-slash root path, without query,
  fragment, backslash, user info or opaque part; `Stored.URI` joins it with the filename encoded as one path
  segment (`url.PathEscape`).

`Generator1D.Save` and `Generator2D.Save` in the core package are not confined: they write the path exactly as
given, because the path is the application's own (as with `os.WriteFile`). They use the same atomic pattern
(`os.CreateTemp` in the target directory, then rename). Applications must not pass user input as that path;
the `laravelbarcode` store is the API for user-influenced names.

### 5. Shared mutable state

**Threat.** PHP keeps padding, the logo and the store path as mutable state of a shared instance, so one
request's settings leak into another.

**Mitigation.** Generators and `Package` are immutable values (difference 15); `With` returns a copy, and
`Linear` and `Matrix` copy the option slices they are given. Per-call options in view functions and responses
never change the application's defaults.

## Residual risks

- **Peak memory per call is bounded but large.** A maximal raster is 67108864 pixels, about 256 MiB of RGBA.
  A maximal logo costs up to 64 MiB for the decoded image plus 64 MiB for the package's copy, and the
  area-averaging resample reads every source pixel. The package has no concurrency limit: an application that
  renders large PNGs or accepts logos from users should cap request size, module size and concurrency itself,
  and prefer fixed options set in `Linear` and `Matrix` over per-request ones.
- **Decoder CPU.** A 16 MiB JPEG or PNG within the pixel limits can still take noticeable CPU to decode.
  `LogoBytes` runs at option construction, before the format is known, so even a logo that is later refused
  for SVG output has been decoded.
- **Globally registered decoders.** `image.DecodeConfig` consults every format registered in the process.
  If the application imports another decoder (for example WebP or TIFF), that decoder's header parser sees the
  bytes before the package refuses the format. The pixel decode only runs for PNG, JPEG and GIF.
- **Logos and scanning.** The logo box covers up to 35 percent of the symbol's width (the fraction is clamped
  to 0.05 to 0.35), and the package does not raise the error-correction level when a logo is set. A large
  logo on a low-level QR or a Data Matrix symbol can make the code unreadable. That is a correctness risk for
  the application, not a memory-safety one; applications should pick a high QR level with logos and test
  scans.
- **Logos are application assets.** The package checks size and format, not content. A logo shown on a
  barcode is the application's responsibility.
- **Stored names are shared by design.** Two codes with the same slug, or the same custom basename, address
  the same file (SPEC 8), and the last write wins. Applications that store per-user codes in one directory
  should choose names that cannot collide across users.
- **Store directory permissions.** Files are written `0644`; the package does not change the directory's
  mode or ownership. The rename is atomic, but there is no directory `fsync`, so a crash right after a store
  call may lose the new file (never leave a partial one).
- **`Save` is unconfined** (section 4): a caller that passes user input to it is outside this model.

## Defensive test coverage

| Concern | Tests |
| --- | --- |
| Option and canvas limits, NaN and infinity, `ErrTooLarge`, `ErrDataTooLong` | `TestRenderingLimits` (`render_limits_test.go`) |
| SVG and HTML escaping, rejected CSS injection | `TestMarkupEscaping` (`render_limits_test.go`) |
| Logo copy, PNG-only logos, typed nil | `TestLogoIsCopiedAndRestrictedToPNG`, `TestTypedNilLogo` (`render_raster_test.go`) |
| Logo decoding | `FuzzLogoBytes` (`render_limits_test.go`): any bytes give a generator or `ErrInvalidOption` |
| Strict input and offsets | `TestStrictEncoderInputOffsets` (`encoder_validation_test.go`) |
| Parsers of untrusted input | `FuzzParseType1D`, `FuzzLinearRender` (`render_limits_test.go`), `FuzzParseType2D` (`type2d_test.go`), `FuzzLinearEncoding` (`linear_fuzz_test.go`), `FuzzMatrixEncoding` (`matrix_qr_test.go`), `FuzzDataMatrixEncoding` (`matrix_dm_test.go`), `FuzzPDF417Encoding` (`matrix_pdf417_test.go`), `FuzzPharmacode` (`pharma_test.go`) |
| Storage names, traversal and device names | `TestStorageNames`, `FuzzStorageName` (`laravelbarcode/names_test.go`) |
| Store directory and public URL validation | `TestStoreConfig`, `FuzzStoreURL` (`laravelbarcode/package_test.go`) |
| Stored files against the PHP oracle, confined names | `TestStoreFormatsAndNames` (`laravelbarcode/store_test.go`) with the `file-*` conformance cases |
| Inline SVG without XML declaration in templates | `TestLaravelBarcodeIntegration` (`laravelbarcode/package_test.go`) |

## Release evidence

- Seed corpora are committed under `testdata/fuzz/` and `laravelbarcode/testdata/fuzz/`, alongside the inline seeds.
- The independent `review-port` audit and security review of the release candidate are recorded in the
  release pull request, not here.
