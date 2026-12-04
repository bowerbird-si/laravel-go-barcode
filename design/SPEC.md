# laravel-go-barcode: behaviour and API specification

This document is the complete contract for `github.com/bowerbird-si/laravel-go-barcode` (repository
`bowerbird-si/laravel-go-barcode`, docs slug `go-barcode`, Linear GIN-3170): an independent implementation,
under the MIT licence, of the behaviour of `milon/barcode` v13.6.0 (commit
`aff97c2d830c826313a2c435d3485479249b8747`, licensed LGPL-3.0) for Go and Laravel for Go.

It was written from published barcode standards, the public documentation of the PHP package, and the
observed output of running the PHP package. It contains no upstream source code, no pseudocode that
follows the upstream's structure, no private upstream identifiers, and no tables or data copied from the
upstream.

## 0. How to read this document

- **Allowed sources.** An implementer may read this document, the public specifications in section 11, the
  published documentation of the PHP package (its README and docs site), the synced fixtures in
  `testdata/conformance/`, and third-party code under MIT, BSD or Apache-2.0 licences. An implementer
  never reads, copies, translates or adapts the PHP package's source files or its tests. If that happens
  by accident, stop and tell the spec writer (section 12).
- **Normative words.** "Must", "must not", "shall" and "may" have their usual meaning. Everything under
  "Observed PHP behaviour" describes what the PHP package does; it is evidence, not a requirement, except
  where section 9 does not list the behaviour as a deliberate difference, in which case the port must
  reproduce it.
- **Fixtures.** Where this document and a synced fixture disagree on a byte level, the fixture wins for
  rendering (the fixture is the PHP output); tell the spec writer so the document is corrected. Where a
  fixture shows a behaviour that section 9 lists as a deliberate difference, the port's own behaviour
  applies and the test must assert the difference.
- **Data tables.** Bar patterns, codeword tables, capacity tables, check-digit weights and polynomial
  definitions come from the public specifications in section 11 or from a permissively licensed
  implementation. They never come from the PHP package's files. The fixtures verify them.

## 1. Inputs and symbology selection

### 1.1 Linear symbology names

The 31 linear symbologies are selected by name. Matching is exact and ASCII case-insensitive; names are
not trimmed and have no aliases.

| Name | Symbology |
| --- | --- |
| `C39`, `C39+`, `C39E`, `C39E+` | Code 39, with modulo-43 check character, Full ASCII, Full ASCII with check character |
| `C93` | Code 93 |
| `S25`, `S25+` | Industrial 2 of 5 (Standard 2 of 5), without and with check digit |
| `I25`, `I25+` | Interleaved 2 of 5, without and with check digit |
| `C128`, `C128A`, `C128B`, `C128C` | Code 128, automatic subset selection, Subset A, B, C |
| `GS1-128` | GS1-128 (EAN/UCC-128) |
| `EAN2`, `EAN5` | 2-digit and 5-digit EAN/UPC add-on |
| `EAN8`, `EAN13`, `UPCA`, `UPCE` | EAN-8, EAN-13, UPC-A, UPC-E |
| `MSI`, `MSI+` | MSI (Modified Plessey), without and with check digit |
| `POSTNET`, `PLANET` | USPS POSTNET and PLANET |
| `RMS4CC`, `KIX` | Royal Mail 4-State Customer Code, Dutch Post KIX |
| `IMB` | USPS Intelligent Mail Barcode |
| `CODABAR`, `CODE11` | Codabar, Code 11 |
| `PHARMA`, `PHARMA2T` | Pharmacode one-track and two-track |

Any other name fails with `ErrUnsupportedType`. Observed PHP behaviour: same set, case-insensitive,
error message `Unsupported barcode type: <name as given>`.

### 1.2 Matrix symbology specification grammar

A matrix symbology is written as a comma-separated specification string, as in PHP. The first field is
the symbology name, matched ASCII case-insensitively and without surrounding whitespace; the remaining
fields are positional parameters. A field may be empty.

| Specification | Fields after the name | Notes |
| --- | --- | --- |
| `QRCODE` | none | Error correction level L |
| `QRCODE,<level>` | one: empty, or one ASCII letter `L`, `M`, `Q`, `H` (case-insensitive) | An empty field means L |
| `DATAMATRIX` | none | |
| `PDF417` | none | Defaults for every parameter |
| `PDF417,<aspect>` | aspect ratio | Empty means the default of 2 |
| `PDF417,<aspect>,<ecl>` | aspect ratio, error correction level | Empty aspect means 2; empty level means automatic |
| `PDF417,<aspect>,<ecl>,<total>,<index>,<file-id>` | as above, then Macro segment total, segment index, file ID | Macro is requested only when total, index and file ID are all non-empty |
| `PDF417,<aspect>,<ecl>,<total>,<index>,<file-id>,<o0>…<o6>` | as above, then up to seven Macro optional fields | An empty optional field is absent |

Rules the parser must enforce (every violation is `ErrInvalidOption`, except the name, which is
`ErrUnsupportedType`):

- The number of fields must fit the table: at most 2 for `QRCODE`, 1 for `DATAMATRIX`, 13 for `PDF417`.
- Aspect: a finite decimal number greater than 0 and at most 100. The whole field must be the number.
- Error correction level: `-1` means automatic; otherwise an integer from 0 to 8.
- Segment total: integer 1 to 99999. Segment index: integer 0 to total − 1. File ID: 1 to 255 bytes.
- Optional fields, in order: `o0` file name (text), `o1` segment count (decimal digits, at most 5),
  `o2` time stamp (decimal digits, at most 10), `o3` sender (text), `o4` addressee (text),
  `o5` file size (decimal digits, at most 18), `o6` checksum (decimal digits, at most 18).
- Text in the file ID and the text fields may contain any byte except the field separators. PHP's
  convention for writing a comma inside a field is the byte `0xFF`; the parser replaces every `0xFF` in
  the file ID and in all seven optional fields with a comma before applying the rules above, and the
  `String` method writes `0xFF` for a comma, so parsing the output of `String` gives back the same value.
- A `QRCode` whose level is not one of the four constants is `ErrInvalidOption` when it is encoded.

Observed PHP behaviour: names with surrounding whitespace are unsupported; `QRCODE, H` and `QRCODE,l`
are accepted and silently encoded with level L (only an exact uppercase `L`, `M`, `Q`, `H` is honoured,
anything else falls back to L); extra fields are ignored; the aspect is parsed as the leading number of
the field (`2px` is 2, `abc` is 0) with no range check; an error correction level outside −1 to 8 is
treated as automatic; Macro numbers are taken as their leading integer with no validation (index greater
than total is accepted); `-1` as aspect crashes with a PHP `TypeError`.

### 1.3 Input text rules

- Input is a byte string. For linear symbologies the limit is 1024 bytes; for matrix symbologies 16384
  bytes. Longer input fails with `ErrDataTooLong` before any work is done.
- Empty input is accepted only by `C39`, `C39+`, `C39E`, `C39E+`, `C93`, `C128`, `C128A`, `C128B` and
  `C128C`, which encode a symbol that carries no data (start and stop only, or start, check characters
  and stop). Every other symbology rejects empty input with `ErrInvalidCode`.
- The printed text (section 5) is the input as the caller supplied it, with one exception: the
  digit groups of `EAN8`, `EAN13` and `UPCA` are cut from the input after it has been padded with
  leading zeros to 7, 12 or 11 digits, and `UPCE` prints `0`, the six digits and the computed check
  digit. The port never prints other normalised, padded or computed digits.

## 2. Linear symbology rules

Each item gives the public specification, the accepted input, the encoding rules and the observed PHP
behaviour where the port differs or where it matters for parity.

**C39, C39+** — ISO/IEC 16388. Input is uppercased first (ASCII `a`–`z` to `A`–`Z`). The accepted
characters are `0`–`9`, `A`–`Z`, space and `- . $ / + %`; any other byte fails with the Code 39
character-set hint. Each character is one symbol of 9 elements (5 bars, 4 spaces; 3 wide and 6 narrow
elements, 15 modules). The data is wrapped in `*` start and stop symbols. `C39+` appends the modulo-43
check character defined by the standard in front of the stop symbol, computed over the uppercased data.
After every symbol, including the stop symbol, comes one narrow inter-character gap, so the total width
is 16 modules per symbol (empty input is 32 modules). Bars fill the full height.

**C39E, C39E+** — ISO/IEC 16388 Annex A (Full ASCII Code 39). Input is any byte `0x00`–`0x7F`; bytes
from `0x80` up fail with `ErrInvalidCode`. Each character is encoded by its Full ASCII sequence: the
39 characters that Code 39 and ASCII share (`0`–`9`, `A`–`Z`, `-`, `.`, space) directly, and every other ASCII character as a two-symbol sequence made of a shift
character (`+`, `/`, `%` or `$`) and a Code 39 character, exactly as Annex A defines them. Because the
shift characters are not data characters in Full ASCII mode, `+`, `/`, `%` and `$` given as data are
themselves encoded as two-symbol sequences. Lowercase letters keep their case (they use the `+` shift).
`C39E+` appends the modulo-43 check character computed over the expanded sequence. The gap and width
rules of `C39` apply.
Observed PHP behaviour: the input is uppercased before expansion, so `a` and `A` encode identically, and
`0x0B` (vertical tab) cannot be encoded. Section 9 lists both as deliberate differences.

**C93** — Code 93 (ANSI/AIM BC5-1995, USS-93; ISO/IEC 16387). Input is any byte `0x00`–`0x7F`; bytes from
`0x80` up fail. Code 93 has 47 native characters (digits, uppercase `A`–`Z`, `- . space $ / + %`), the
four shift symbols `($)`, `(%)`, `(/)` and `(+)`, and start/stop. Lowercase letters, punctuation and
control characters are encoded by the standard's two-symbol shift sequences. Two check characters are
always appended: `C`, the weighted sum of the symbol values with weights 1 to 20 cycling from the
right, modulo 47; then `K`, the weighted sum of the data and `C` with weights 1 to 15 cycling from the
right, modulo 47. Each check character is the symbol
whose value is the remainder. The symbol is start, data, `C`, `K`, stop, followed by one single-module
termination bar. Bars fill the full height.
Observed PHP behaviour: the input is uppercased first, so `a` and `A` encode identically although Code 93
has lowercase symbols, and `0x0B` cannot be encoded. Section 9 lists both as deliberate differences.

**S25, S25+** — Industrial 2 of 5 (also called Standard 2 of 5). Input is digits only; any other byte
fails with the numeric hint. The code is enclosed by the start pattern (4 narrow elements) and the stop
pattern. `S25+` appends the weighted modulo-10 check digit (odd positions weighted 3, even positions
weighted 1, counting the first digit as position 1) to the data before padding. When the number of digits
is odd, one `0` is added in front so that digits pair up. Bars fill the full height.

**I25, I25+** — ISO/IEC 16390. Input is digits only; any other byte fails with the numeric hint.
`I25+` appends the weighted modulo-10 check digit (same weights as `S25+`). When the number of digits is
odd, one `0` is added in front. Digits are encoded in pairs, the first of a pair as bars and the second
as the interleaved spaces, between the standard start pattern (4 narrow elements) and stop pattern
(wide bar, narrow space, narrow bar). Bars fill the full height.

**C128** — ISO/IEC 15417, automatic subset selection. Input bytes `0x00`–`0x7F` are data; bytes `0xF1`,
`0xF2`, `0xF3`, `0xF4` are FNC1, FNC2, FNC3, FNC4; every other byte fails with the Code 128 hint. The
encoder must produce exactly this symbol structure:

1. The input is cut into sections: every run of at least 4 consecutive digits, and the characters
   between such runs.
2. A digit run is encoded two digits per symbol in Subset C, taking digits from the start of the run.
   When the run has an odd length its last digit is not part of the Subset C section; it is encoded as a
   single character of Subset A or Subset B.
3. Characters between digit runs belong to Subset A (bytes `0x00`–`0x5F`) or Subset B (bytes
   `0x60`–`0x7F`); FNC characters belong to both.
4. The start symbol is C when the first section is Subset C. Otherwise it is the subset of the first
   section, with one exception: a lone FNC character followed by a section of the other subset starts
   in that other subset and encodes the FNC character first.
5. Entering Subset C uses the Code C symbol. Leaving it uses Code A or Code B, also for a single
   character.
6. Changing between Subsets A and B uses the Shift symbol when the new section is a single character
   (the encoder then stays in its previous subset), and Code A or Code B otherwise.
7. The check symbol is the sum of the symbol values weighted by their position (the start symbol has
   weight 1), modulo 103. It is followed by the stop pattern of 13 modules.

The stop pattern is emitted as the bars of widths 2, 3 and 1, then one narrow space, a bar of width 2
and two further dark elements of width 0. The port must reproduce these two zero-width dark elements in
SVG and HTML (section 5) and list them in the encoded symbol (section 4).

**C128A, C128B** — ISO/IEC 15417, fixed subset. Input bytes `0x00`–`0x5F` plus FNC for Subset A;
bytes `0x20`–`0x7F` plus FNC for Subset B. Lowercase letters and `` ` `` fail in Subset A; control
characters fail in Subset B, each with the subset's hint. The symbol is start, data, check, stop.

**C128C** — ISO/IEC 15417, Subset C. Input is an even number of digits, optionally preceded by one FNC1
byte. Non-digits fail with the digits-only hint; an odd number of digits fails with the even-length
hint. The symbol is start, optional FNC1, digit pairs, check, stop.

**GS1-128** — GS1 General Specifications (GS1-128 barcode) and ISO/IEC 15417. Input is a sequence of
elements, each an Application Identifier in parentheses followed by its value. The parser and encoder
must apply exactly these rules:

1. The input must start with `(`. Each element is `(`, one or more ASCII digits, `)`, then a value of at
   least one byte up to the next `(` or the end of the input. A value may contain any byte except `(`.
2. Every identifier must be listed in `design/gs1-ai-registry.md`; any other identifier fails with the
   reason "unknown application identifier". The value length must lie in the range given there; a
   variable-length element has at least the minimum and at most the maximum length.
3. Every byte of every value must be encodable in Code 128 Subset B or C (ASCII `0x20`–`0x7E`).
4. For each element, the identifier digits and the value are concatenated and cut into pieces of two
   characters from the left (a final piece may have one character).
5. The symbol starts with Start C followed by FNC1.
6. A piece of two digits is encoded as one Subset C symbol when Subset C is active. Otherwise the
   encoder latches to the first subset, in the order C, then B, then A, that can encode the whole piece,
   with the Code C, Code B or Code A symbol. A piece that no subset can encode as a whole is cut into
   single characters that are encoded the same way.
7. After every variable-length element that is not the last element, FNC1 is encoded.
8. The check symbol and stop follow as for Code 128.

Observed PHP behaviour: an element with an empty value is silently dropped together with its identifier
(so `(01)` alone encodes an empty symbol and bypasses the length check); text that does not form an
element (for example a stray `(` or `((CD`) is silently ignored; bytes that Code 128 cannot encode make
the PHP process hang. Section 9 lists the strict parsing as a deliberate difference. The identifiers the
PHP package recognises are those in the registry file; identifiers such as `3103` or `3922` are rejected
by it as unknown.

**EAN2, EAN5** — ISO/IEC 15420 add-ons. Input is digits only, at most 2 (respectively 5) digits; shorter
input is padded with leading zeros, longer input and other bytes fail with `ErrInvalidCode`. The check
for the parity pattern is the number modulo 4 for `EAN2` and the weighted sum (weights 3 and 9,
alternating from the left) modulo 10 for `EAN5`. The parity pattern, digit encodings and the guard and
separator patterns are those of the standard. Total width is 20 modules for `EAN2` and 47 for `EAN5`.
Observed PHP behaviour: longer input is not rejected (the parity check uses the whole number while the
first digits are encoded) and letters produce a PHP warning and a malformed symbol.

**EAN8, EAN13, UPCA** — ISO/IEC 15420. Input is digits only; other bytes and empty input fail with the
numeric hint. The maximum lengths are 8, 13 and 12 digits; longer input fails with `ErrInvalidCode`.
Shorter input is padded with leading zeros to 7, 12 and 11 digits and the modulo-10 check digit is
computed (the rightmost digit weighted 3, then alternating 1 and 3). Input of the full
length carries its own check digit: when it differs from the computed digit the call fails with a
`*CheckDigitError`. UPC-A is encoded as an EAN-13 symbol with number system 0; UPC-E is section 2's
separate item. The symbol is left guard (3 modules), data digits with the parity pattern of the first
digit (EAN-13) or all A parity (EAN-8), centre guard (5 modules), right-half digits with C parity, right
guard (3 modules): 67 modules for EAN-8 and 95 for EAN-13 and UPC-A. Bars have two heights (section 5.2).
Observed PHP behaviour: longer input is accepted and silently cut to the first 7, 12 or 11 digits.

**UPCE** — ISO/IEC 15420. Input is digits only, at most 6 digits; longer input and other bytes fail.
Shorter input is padded with leading zeros to 6 digits. The six digits are expanded to the 11-digit
UPC-A form with number system 0 by the standard's four cases (last digit 0, 1 or 2; 3; 4; 5 to 9), the
UPC-A check digit is computed from that form, and the six digits are encoded with the parity pattern
that the check digit selects, between the left guard (3 modules) and the right guard (6 modules): 51
modules. Observed PHP behaviour: longer input is accepted and silently reduced to its last six digits,
so an 8-digit UPC-E with its check digit loses its leading zero.

**MSI** — MSI (Modified Plessey). Input is digits and uppercase `A`–`F` (values 0 to 15); lowercase
letters and every other byte fail with the numeric hint. Each value has the standard's pattern of
four narrow or wide bars, between the start pattern and the stop pattern.

**MSI+** — as `MSI`, with one check value appended before encoding: the weighted sum of the values, with
weights 2, 3, 4, 5, 6, 7, then 2 again, counting from the rightmost value, modulo 11; the check value is
11 minus the remainder, or 0 when the remainder is 0. A check value of 10 is encoded as the two values 1
and 0. Observed PHP behaviour matches this rule (verified on 300 random inputs).

**POSTNET, PLANET** — USPS POSTNET and PLANET. Input is digits; hyphens and spaces are removed first,
every other byte fails with `ErrInvalidCode`. A check digit that makes the digit sum a multiple of 10 is
appended. The symbol is a full-height frame bar, five bars per digit with the tall and short pattern of
the standard (PLANET uses the inverse patterns), each followed by a one-module space, and a final
full-height frame bar. The vertical scale is 2 (section 4).

**RMS4CC** — Royal Mail 4-State Customer Code. Input is `0`–`9` and `A`–`Z`; lowercase ASCII letters are
uppercased, every other byte fails with `ErrInvalidCode`. A check character is appended: the row and
column sums of the character values (0 to 5) in the standard's 6 by 6 table, each modulo 6, select the
check character. The symbol is a start bar, four bars per character, and a stop bar. The vertical scale
is 3.

**KIX** — PostNL KIX. Input as `RMS4CC`; no start bar, stop bar or check character. The vertical scale
is 3.

**IMB** — USPS-B-3200. Input is 20 digits, optionally followed by a hyphen and a routing code of 5, 9 or
11 digits. Any other form fails with `ErrInvalidCode`. The tracking code and the routing code are
converted to one binary number as the standard defines, the 11-bit frame check sequence is computed
with the standard's CRC and appended, and the result is converted into 65 characters of the
standard's character set, each encoded as one four-state bar (vertical scale 3). Observed PHP
behaviour: there is no validation; short, long and empty input encode a symbol, letters crash with a
PHP `ValueError`.

**CODABAR** — ANSI/AIM BC3-1995 USS-Codabar. Input is `0`–`9` and `- $ : / . +`, with optional start
and stop characters `A`–`D` (lowercase ASCII letters are uppercased). The letters `A`–`D` are allowed
only as the first or the last character; a letter anywhere else fails with `ErrInvalidCode`. The symbol
carries one start and one stop character: a letter present at an end is that end's start or stop; a
missing one is `A`. Between them each character has 4 bars and 3 spaces, the start and stop characters 5
bars and 4 spaces, with the narrow and wide pattern of the standard. Bars fill the full height.
Observed PHP behaviour: `A` is always added in front and behind the input, so `A1234A` is encoded as
`AA1234AA`. Section 9 lists the difference.

**CODE11** — Code 11. Input is `0`–`9` and `-`; every other byte fails. Check digit `C` is always
appended: the weighted sum of the character values with weights from 1 upwards, cycling back to 1 after
10, counting from the right, modulo 11; a check value of 10 is `-`. When the input has more than 10
characters, check digit `K` follows, computed over input and `C` with weights from 1 upwards, cycling
back to 1 after 9, modulo 11, again with 10 as `-`. Characters have the narrow and wide pattern of the
standard, between the start and stop characters. Bars fill the full height. The threshold was verified:
10 characters of input give one check digit, 11 give two.

**PHARMA** — Laetus Pharmacode (one-track). Input is a decimal integer from 3 to 131070; leading zeros
are allowed; anything else, including a non-numeric string, fails with `ErrInvalidCode`. The value is
read as a binary number from the most significant bit: each 1 is a wide bar and each 0 a narrow bar,
each followed by a narrow space. Bars fill the full height.
Observed PHP behaviour: there is no range check; `0`, empty and non-numeric input give an empty symbol
of width 0, and values above 131070 encode.

**PHARMA2T** — Laetus Pharmacode two-track. Input is a decimal integer from 4 to 64570080; anything
else fails with `ErrInvalidCode`. The value is written in base 3 with the digits 1, 2 and 3 (never 0):
each digit gives one bar followed by a space, 1 a bar in the lower half, 2 in the upper half, 3 full
height. The vertical scale is 2. Observed PHP behaviour: values 1 to 3 encode, there is no upper bound,
and `0`, empty or non-numeric input never returns.

## 3. Matrix symbology rules

**QR Code** — ISO/IEC 18004, Model 2, versions 1 to 40. Input may be any bytes up to the capacity of
version 40 at the chosen level. Empty input fails with `ErrInvalidCode`; input beyond the capacity fails
with `ErrDataTooLong`. The encoder must produce a standard-conformant symbol that decodes to exactly the
input bytes: the smallest version that holds its segmentation, a deterministic mask choice, and ECI 26
(UTF-8) when the input is not plain ASCII. Mode selection, version and mask are the port's choice; they
are not required to match the PHP output (section 10).
Observed PHP behaviour: the level is only honoured when uppercase; of the eight mask patterns a random
two are evaluated, so the same input gives different symbols from run to run; for odd-length
alphanumeric data the version can be one larger than the smallest possible.

**Data Matrix** — ISO/IEC 16022, ECC 200. Input may be any bytes up to the capacity of the largest
symbol: empty input is `ErrInvalidCode`, more is `ErrDataTooLong`. The encoder must produce a
standard-conformant symbol that decodes to exactly the input bytes, in the smallest square size that
holds the data. Compaction (ASCII, C40, Text, X12, EDIFACT, Base256) is the port's choice.
Observed PHP behaviour: square symbols from 10 by 10 upwards.

**PDF417** — ISO/IEC 15438. Input may be any bytes up to the capacity of one symbol (928 codewords,
including the symbol length descriptor, padding and error correction). Empty input is
`ErrInvalidCode`; more is `ErrDataTooLong`. The encoder must produce a standard-conformant symbol that
decodes to exactly the input bytes:

- Error correction level 0 to 8 as requested. Automatic means the lowest level whose recommended
  capacity (the standard's error correction recommendations) covers the data codewords.
- The aspect ratio (overall width divided by overall height) guides the choice of data columns and rows:
  the port chooses 1 to 30 data columns and 3 to 90 rows so that the symbol comes as close to the ratio
  as the standard's limits allow.
- Text compaction, byte compaction and numeric compaction are the port's choice. The symbol length
  descriptor is the first codeword.

**Macro PDF417** — the optional macro feature of ISO/IEC 15438. When a Macro is requested (section 1.2)
the control block is appended after the data and padding codewords: codeword 928, the segment index as
a five-digit number in numeric compaction, the file ID in text compaction, then for each present
optional field in order codeword 923, the field number (0 to 6), and the value (the segment count and
the time stamp as five-digit and ten-digit numbers in numeric compaction, the other numeric fields as
numbers in numeric compaction, text fields in text compaction), and finally codeword 922 when the
segment is the last of the file (index equals total minus 1). The segment total is stated in the symbol
only through the optional segment count field; a caller who wants decoders to report it must supply
it. The capacity limit includes the control block. A decoder must report the segment index, the file
ID and every present optional field.

## 4. Encoded symbols

Encoding produces an immutable value that renderers turn into any format.

**Linear symbol** (`Bars`):

- `Code()` is the input as supplied.
- `Width()` is the total width in modules, including trailing gaps and the zero-width elements.
- `Rows()` is the vertical scale: 1 for full-height symbologies; 2 for `POSTNET`, `PLANET` and
  `PHARMA2T`; 3 for `RMS4CC`, `KIX` and `IMB`; 11 for `EAN8`, `EAN13`, `UPCA` and `UPCE`.
- Dark elements in order from the left, each with a horizontal position and width in modules, a vertical
  position and height in units of `Rows()`, and a flag that marks the retail guard bars (the bars of
  the three guard patterns, full height 11; the data bars have height 7). Spaces are not listed.
  Elements of width 0 are listed.
- `Len()` is the number of listed elements.

**Matrix symbol** (`Matrix`): the symbology value, the number of columns and rows, and a read-only test
of whether a cell is dark (false outside the symbol). A matrix symbol has no quiet zone.

**Retail digit groups.** The renderer needs the digit groups of the retail layout (section 5.2). The
padded text of `EAN8`, `EAN13` and `UPCA` is the input after leading zeros were added to 7, 12 or 11
digits, or the full-length input as it is. `EAN8` prints the first 4 and the last 4 characters of its
padded text; `EAN13` the first character, the next 6 and the last 6; `UPCA` the first character, the
next 5, the next 5 and the last character; `UPCE` the number system digit `0`, the six digits and the
computed UPC-A check digit.

## 5. Rendering

### 5.1 Options and precedence

A generator holds one value per setting. Options are applied in order; when two options set the same
setting the later one wins. `With` applies further options to a copy. The zero value of a generator has
every setting unset.

| Setting | Unset means | Option |
| --- | --- | --- |
| Foreground | `black` for SVG and HTML; opaque black for PNG and JPEG | `Foreground(color.NRGBA)`, `ForegroundCSS(string)` |
| Background | transparent for PNG; white for JPEG; never painted for SVG and HTML | `Background(color.NRGBA)` |
| Padding | 0 | `Padding(int)` |
| Inline SVG | off | `InlineSVG(bool)` |
| Bar width (linear) | 2 | `BarWidth(float64)` |
| Height (linear) | 30 | `Height(float64)` |
| Show code (linear) | on for SVG, off for HTML, PNG and JPEG | `ShowCode(bool)` |
| Font size (linear) | 12 | `FontSize(int)` |
| Module width and height (matrix) | 3 for SVG and PNG, 10 for HTML | `ModuleSize(float64, float64)` |
| Logo (matrix) | none | `Logo(image.Image, float64)`, `LogoBytes([]byte, float64)` |

Rules:

- Foreground: `Foreground` takes an opaque or translucent colour. SVG and HTML write it as `#rrggbb`
  when opaque and as `rgba(r,g,b,a)` otherwise, with `a` the alpha divided by 255 printed with up to
  three decimals. PNG and JPEG need an opaque foreground; translucent is `ErrInvalidOption`.
  `ForegroundCSS` takes a colour written as a CSS colour name, `#rgb`, `#rrggbb` or
  `rgb(r, g, b)` (integers 0 to 255, spaces allowed); anything else is `ErrInvalidOption`. SVG and HTML
  write the string exactly as it was supplied (so byte parity holds for any colour the caller gives),
  PNG and JPEG use the RGB value. The last foreground option wins.
- Background: must be opaque (`ErrInvalidOption` otherwise). SVG and HTML never paint it.
- Padding: 0 or more (`ErrInvalidOption` for a negative value).
- Bar width, height, module width and module height: finite, greater than 0, and at most `MaxModule`
  (bar width and module size) or `MaxSide` (height). Integers and fractions are allowed.
- Font size: 1 to `MaxModule`. It only sets the HTML text size; it never shows or hides the text.
  `ShowCode(false)` with `FontSize(18)`, in either order and across `With` calls, hides the text.
- A logo is used by PNG only; with any other format it is `ErrUnsupportedFormat`.
- `InlineSVG` applies to SVG only; `Background` is ignored by SVG and HTML.

### 5.2 Geometry and number formatting

- **Linear positions.** In SVG and HTML each element's width is its module width times the bar width,
  rounded to 3 decimals, half away from zero, on the decimal value (1.2345 becomes 1.235). Its height
  is its height units times the height divided by `Rows()`, less the text band when text is shown
  without the retail layout, rounded the same way; an element's vertical position is its position
  units times the height divided by `Rows()`, rounded, plus the padding. The horizontal position of an
  element is the sum of the rounded widths of the elements before it, counted from the left edge of
  the bar field. The content width is the total module width times the bar width, rounded the same
  way.
- **Matrix positions.** In SVG and HTML a cell's horizontal position is the left edge of the bar field
  plus its column times the module width, without rounding; cells are the module width and height.
  The root width and height of an SVG are rounded to 3 decimals; in HTML they are not.
- **Number format.** Every number in SVG and HTML is printed with 14 significant digits, trailing
  zeros and a trailing decimal point removed (`35`, `38.182`, `0.5`); values from 0.0001 up are
  printed in plain notation. The canvas size and the positions of the retail digit groups are not
  rounded to 3 decimals before printing.
- **Canvas.** Linear: width = content width + 2 × padding + 2 × label margin; height = height +
  2 × padding. Matrix: width = columns × module width + 2 × padding; height = rows × module height +
  2 × padding.
- **Two heights (postal).** An element's vertical position and height in pixels are its units times the
  height divided by `Rows()`.
- **Retail layout** (`EAN8`, `EAN13`, `UPCA`, `UPCE`), in every format: guard bars have the full
  height; data bars have 7 elevenths of it. When the text is shown, a label margin of the greater of
  10 and 6 times the bar width is added on the left and the right (also for `EAN8`) and the digit
  groups are printed separately. The bar field starts at padding plus label margin. The text is never
  subtracted from the bar heights.
- **Label margin and format.** PHP's JPEG output has no retail label margin and prints one centred
  line. The port applies the retail layout to JPEG as well (section 9).
- **Text band.** When text is shown, the height must leave room for it: for SVG, PNG and JPEG at least
  13 without the retail layout and at least 14 with it; for HTML at least the font size plus 13
  without the retail layout and at least the greater of 14 and the font size plus 2 with it.
  Otherwise the result is `ErrInvalidOption`. Without text the minimum height is 1.
- **Escaping.** SVG text content escapes `&`, `<` and `>`. HTML text escapes `&`, `'`, `<`, `>` and
  `"`. Bytes that XML and HTML cannot hold (the C0 controls other than tab, line feed and carriage
  return, and the FNC bytes `0xF1` to `0xF4`) are removed from the printed text.

### 5.3 SVG

- Without `InlineSVG` the output starts with the XML declaration `<?xml version="1.0" standalone="no"?>`
  and the SVG 1.1 doctype for `http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd`, each followed by a
  newline. With `InlineSVG` both lines are omitted.
- The root element carries `width`, `height`, `version="1.1"`,
  `xmlns="http://www.w3.org/2000/svg"` and `shape-rendering="crispEdges"`.
- Linear symbols: a group `id="bars"` with the foreground as `fill` and `stroke="none"`, then one empty
  `rect` element per listed dark element with `x`, `y`, `width` and `height`. With text and no retail
  layout every bar height is reduced by 12 and one `text` element with `id="code"`, the foreground as
  `fill`, font size 12 and its anchor in the middle of the content is placed with its baseline at the
  height plus padding. With the retail layout the digit groups are separate `text` elements of font
  size 12 with their baselines 2 pixels above the bottom padding edge: the leading digit anchored at
  its end 4 pixels left of the bar field, the trailing digit anchored at its start 4 pixels right of
  the bar field, and the other groups anchored in their middle at the centre of their zone. A zone
  is given in modules from the left edge of the bar field: for `EAN13` and `UPCA` the left zone
  starts at 3 and is 42 wide and the right zone starts at 50 and is 42 wide; for `EAN8` the left
  zone starts at 3 and is 28 wide and the right zone starts at 36 and is 28 wide; for `UPCE` the
  single group sits in the centre of the whole bar field. A zone's centre is its start plus half
  its width, times the bar width.
- Matrix symbols: a group `id="elements"`, then one empty `rect` element per dark cell in row-major
  order, of the module width and height, at the accumulated module position.
- Indentation is one tab for the group and two tabs for its children; every line ends with a newline.

The fixtures are normative for every byte, including the spacing inside tags.

### 5.4 HTML

- The root is one `div` with the style `font-size:0;position:relative;width:<W>px;height:<H>px;`.
- Every listed dark element is one `div` with the style
  `background-color:<foreground>;width:<w>px;height:<h>px;position:absolute;left:<x>px;top:<y>px;` and
  the content `&nbsp;`. Each line ends with a newline.
- With text and no retail layout, every bar height is reduced by the font size plus 12 and one `div`
  holds the text: absolutely positioned at the bottom and left padding edges, centred, in the
  foreground colour, the content width wide, with the font size.
- With the retail layout the digit groups are separate absolutely positioned `div` elements with
  `line-height:1` and the font size, each followed by a newline: the leading digit in a box from the
  left edge, 4 pixels narrower than the label margin, right-aligned; the trailing digit starting 4
  pixels right of the bar field; each other group in a box that starts at its zone's start and is
  the zone's width wide (zones as in 5.3), centred.
- The output ends with `</div>` and a newline. Without text the closing `div` is on its own line; with
  the single text line the closing `div` follows on the same line.

The fixtures are normative for every byte, including the spacing inside the styles.

### 5.5 PNG and JPEG

- PNG: 8-bit RGBA, one pixel per pixel unit, transparent where nothing is drawn unless a background is
  set; then the background colour fills the canvas. JPEG: opaque, white unless a background is set.
- A dark element covers the pixel columns from the floor of its left edge to the floor of its right
  edge minus 1, and the pixel rows from the floor of its top edge to the floor of its bottom edge,
  both inclusive, clipped to the canvas. A matrix cell covers exactly its module width times its module
  height pixels. (The inclusive bottom row is the observed PHP rule for linear symbols; the matrix
  rule is PHP's `getBarcodePNG`.)
- Human-readable text is drawn with the port's bitmap font (section 11) in the foreground colour: for
  linear symbols without the retail layout the text line is centred horizontally and placed at the
  bottom padding edge; with the retail layout the digit groups are drawn in the positions of 5.3 with
  a bitmap font of height 13; text never overlaps bars.
- PHP's compressed PNG and JPEG bytes and its font glyphs are not reproduced. Conformance compares
  decoded images (section 10).
- Matrix symbols have no JPEG output (`ErrUnsupportedFormat`).

### 5.6 Logo overlay (matrix PNG)

- The logo width is the image width (padding included) times the fraction, rounded half away from zero
  to a whole pixel; the fraction must be finite and in (0, 1] and is clamped to [0.05, 0.35]. The
  height keeps the logo's aspect ratio. A logo that would be taller than the image minus twice its
  padding box is scaled down to fit.
- The padding box is the logo size plus `pad` on each side, `pad` being the greater of 2 and 12 percent
  of the logo width rounded half away from zero. The box is white and is centred with truncating
  division; the logo is drawn on it. The box is clipped to the canvas.
- Decoding: PNG, JPEG or the first frame of GIF. `LogoBytes` checks the byte count and, through the
  image header, the dimensions before decoding. `Logo` checks the bounds before it copies the image.
  A wrong, damaged or oversized logo is `ErrInvalidOption`; nothing is fetched and no path is read.

### 5.7 Limits

All limits are constants of the package and are checked before memory is allocated.

| Constant | Value | Checked | Error |
| --- | --- | --- | --- |
| `MaxLinearInputBytes` | 1024 | on entry of `Encode` for linear symbologies | `ErrDataTooLong` |
| `MaxInputBytes` | 16384 | on entry of `Encode` for matrix symbologies | `ErrDataTooLong` |
| symbol capacity | per standard | by the encoders before they build the symbol | `ErrDataTooLong` |
| `MaxSide` | 16384 | canvas width and height, before rendering | `ErrTooLarge` |
| `MaxPixels` | 67108864 | canvas width times height, before rasterising | `ErrTooLarge` |
| `MaxModule` | 1024 | bar width, module size, font size (options) | `ErrInvalidOption` |
| `MaxLogoBytes` | 16777216 | encoded logo size | `ErrInvalidOption` |
| `MaxLogoSide` | 4096 | logo width and height | `ErrInvalidOption` |
| `MaxLogoPixels` | 16777216 | logo width times height | `ErrInvalidOption` |

No further rule is needed for the size of vector output: a linear symbol has at most 2 symbols of 10
elements per input byte, so `MaxLinearInputBytes` bounds its elements at 20480, and a matrix symbol
has at most 177 × 177 cells.

## 6. Errors

Every error matches one of these sentinels with `errors.Is`, or wraps one:

| Sentinel | Meaning |
| --- | --- |
| `ErrUnsupportedType` | unknown symbology name or value |
| `ErrInvalidOption` | an option value, a symbology parameter, or a format that cannot be used with the request |
| `ErrInvalidCode` | the input cannot be encoded in the symbology |
| `ErrCheckDigit` | a supplied check digit is wrong (wraps `ErrInvalidCode`) |
| `ErrDataTooLong` | the input is longer than the limits or the symbol capacity |
| `ErrUnsupportedFormat` | the format cannot carry the request (JPEG for matrix symbols, a logo outside PNG, storing SVG or HTML) |
| `ErrTooLarge` | the output would exceed the canvas or pixel limits |

Structured errors:

- `*CodeError` has the symbology name, the byte offset of the first offending byte (−1 when there is
  none), a short reason, and the wrapped sentinel (`ErrInvalidCode` or `ErrDataTooLong`). Its message
  never contains the input.
- `*CheckDigitError` has the symbology name, the expected digit and the supplied digit, both 0 to 9,
  and wraps `ErrCheckDigit`.

File errors are returned as they are. `WriteTo` returns `io.ErrShortWrite` when the writer accepts
fewer bytes than were given. A nil option is `ErrInvalidOption`.

## 7. Package `barcode`

The root package has no dependency on a web framework.

**Symbology values.**

- `Type1D` is an integer type with one constant per symbology (`C39`, `C39Plus`, `C39E`, `C39EPlus`,
  `C93`, `S25`, `S25Plus`, `I25`, `I25Plus`, `C128`, `C128A`, `C128B`, `C128C`, `GS1128`, `EAN2`, `EAN5`,
  `EAN8`, `EAN13`, `UPCA`, `UPCE`, `MSI`, `MSIPlus`, `POSTNET`, `PLANET`, `RMS4CC`, `KIX`, `IMB`,
  `Codabar`, `Code11`, `Pharma`, `Pharma2T`). Its zero value is invalid. `String` returns the name of
  section 1.1, or an empty string for an invalid value. `ParseType1D(name string) (Type1D, error)`
  applies the rules of section 1.1.
- `Type2D` is an interface. Exactly three value types implement it: `QRCode{Level QRLevel}` with the
  constants `QRLow`, `QRMedium`, `QRQuartile`, `QRHigh`; `DataMatrix{}`; and
  `PDF417{AspectRatio float64, ECLevel PDF417ECLevel, Macro PDF417Macro}` with `PDF417Auto` (the zero
  value) and `PDF417EC0` to `PDF417EC8`. An aspect ratio of 0 means 2. `PDF417Macro` is a comparable
  value with `SegmentTotal int`, `SegmentIndex int`, `FileID string` and seven `string` fields for the
  optional values (`FileName`, `SegmentCount`, `Timestamp`, `Sender`, `Addressee`, `FileSize`,
  `Checksum`); its zero value means no macro. Section 1.2's rules are checked when the value is encoded.
  `String` returns the specification of section 1.2. `ParseType2D(spec string) (Type2D, error)` applies
  section 1.2.
- Encoding accepts only the three exact types of `Type2D`. A nil interface value, a pointer to one of
  them, or a type that merely embeds one of them is `ErrUnsupportedType`.

**Generators.** `Generator1D` and `Generator2D` are immutable values that are safe for concurrent use;
their zero values behave like `New1D()` and `New2D()`. `New1D(opts ...Option1D) (Generator1D, error)`,
`(Generator1D).With(opts ...Option1D) (Generator1D, error)`, and the same for `Generator2D` with
`Option2D`. `Option1D` and `Option2D` are interfaces that only the package's options implement; `Option`
satisfies both. `Format` has the constants `SVGFormat` (the zero value), `HTMLFormat`, `PNGFormat` and
`JPEGFormat`; `ContentType` returns `image/svg+xml`, `text/html; charset=utf-8`, `image/png`,
`image/jpeg`, or an empty string.

**Encoding.** `(Generator1D).Encode(code string, typ Type1D) (Bars, error)` and
`(Generator2D).Encode(code string, typ Type2D) (Matrix, error)`.

**Rendering.**

- `Generate(code, typ, format) ([]byte, error)` encodes and renders.
- `Render(b Bars, format) ([]byte, error)` and `Render(m Matrix, format) ([]byte, error)` render an
  encoded symbol with the generator's settings. The zero `Bars` or `Matrix` is `ErrInvalidCode`.
- `SVG`, `HTML`, `PNG` and (linear only) `JPEG` are shorthands for `Generate`.
- `Base64(code, typ, format) (string, error)` returns the base64 of PNG or JPEG without a prefix, as
  PHP's PNG and JPEG methods do.
- `DataURI(code, typ, format) (string, error)` returns `data:` followed by the content
  type, `;base64,` and the base64 of any format.
- `WriteTo(w io.Writer, code, typ, format) error` writes the output of `Generate`.
- `Save(path string, code, typ, format) error` writes atomically (a temporary file in the target
  directory, renamed over the target, mode 0644). It writes the path exactly as given, creates no
  directory, and returns the file error on failure.
- `Bars`: `Code()`, `Width()`, `Rows()`, `Len()`, `Bar(i int) Bar` (panics when `i` is out of range,
  as a slice index does) and `All() iter.Seq[Bar]`. `Bar` is a comparable value with the fields `X`,
  `Width`, `Y`, `Height` (int) and `Guard` (bool).
- `Matrix`: `Type()`, `Width()`, `Height()` and `At(x, y int) bool` (false outside the symbol).
- **Evolution policy.** `Bars`, `Matrix`, both generators and the three option interfaces must not be
  compared with `==` or used as map keys, because fields may be added to them. `Bar`, `Type1D`,
  `QRLevel`, `QRCode`, `DataMatrix`, `PDF417`, `PDF417Macro`, `PDF417ECLevel`, `Format` and `Stored`
  (section 8) stay comparable: a field may be added to them only with a comparable type, and only in
  a minor release.

## 8. Package `laravelbarcode`

The subpackage integrates with `go.laravel.com` v0.2.0 and follows `laravel-go-qrcode`'s `laravelqr`.

- `Package` implements `laravel.Package`. Its zero value has default generators and no store.
  `Register(app *laravel.Registrar) error` registers the package as a service (`app.Services`) and the
  view functions; it opens no file and may be called more than once with the same result.
- `New(opts ...Option) (Package, error)`; the options are sealed: `Linear(opts ...barcode.Option1D)`
  (application-wide defaults for linear symbols), `Matrix(opts ...barcode.Option2D)` (for matrix
  symbols), `StoreDir(dir string)` (the directory must exist and be a directory, else
  `ErrInvalidOption`) and `StoreURL(base string)` (a public URL prefix; see below).
- `From1D(ctx) barcode.Generator1D` and `From2D(ctx) barcode.Generator2D` return the generators of the
  package installed on the application in `ctx`. Like `laravel.ServicesOf`, they panic when `ctx`
  carries no application or the package is not installed.
- `Response1D(ctx, code, typ, format, opts ...barcode.Option1D) (*web.Response, error)` and
  `Response2D(…)` render with the application's generator and the per-call options and return a
  response with status 200 and the format's content type.
- Storing (PHP's `*Path` and `*Uri` methods): `Store1D(ctx, code, typ, format, opts ...barcode.Option1D)
  (Stored, error)`, `StoreAs1D(ctx, filename, code, typ, format, opts ...barcode.Option1D) (Stored,
  error)`, and `Store2D` and `StoreAs2D` for matrix symbols. The optional custom filename is a separate
  parameter, so that the variadic options stay typed. Rules:
  - Formats: PNG and JPEG for linear symbols, PNG for matrix symbols; any other format is
    `ErrUnsupportedFormat`.
  - Names: the extension comes from the format (`.png`, `.jpg`). A custom filename loses any directory
    part and a trailing `.png`, `.jpg` or `.jpeg`, case-insensitively. The name is then sanitised:
    every byte outside `A-Z a-z 0-9 . _ -` becomes `-`, runs of `-` collapse, and leading and trailing
    `-` and `.` are removed. Without a custom name the stem is the code (linear) or the code, a hyphen
    and the symbology's short label (`qrcode`, `datamatrix`, `pdf417`). When sanitising changed the
    stem, or the stem is empty, the name gets a hyphen and the first 8 hex digits of the SHA-256 of the
    symbology name, a zero byte, the code and (for a custom name) the custom filename. The stem is cut
    to 100 bytes before that. An empty stem without a change is `barcode`.
  - Writes: the file is written to a temporary file in the store directory and renamed over the
    target, so a reader never sees a partial file and concurrent calls with the same name end with
    one complete file. Existing files are replaced.
  - `Stored{Name, Path, URI string}`: the file name with extension, the absolute path, and
    `StoreURL` joined with the name (a slash between), or empty when no `StoreURL` is set.
    `StoreURL` must be an absolute http or https URL or a path starting with `/`, without query or
    fragment (`ErrInvalidOption` otherwise).
  - The store directory is opened as an `os.Root` for the duration of each store call and closed on
    return; no path can leave it. Without `StoreDir`, storing fails with `ErrNoStore`.
- View functions, registered for templates through `app.ViewFuncs`: `barcode1D(code, typ string,
  opts ...barcode.Option1D) (template.HTML, error)` and `barcode2D(…)` render inline SVG,
  `barcode1DHTML` and `barcode2DHTML` render HTML, `barcode1DSrc` and `barcode2DSrc` render a PNG data
  URI (`template.URL`). The symbology is parsed with `ParseType1D` or `ParseType2D`. The options are
  applied first; the inline SVG functions then force inline output, so a caller's `InlineSVG(false)`
  cannot place an XML declaration inside a page. Only markup and data URIs produced by the package are
  marked safe.

## 9. Deliberate differences from PHP

Each item is a deliberate difference. Each must be recorded in `parity.toml` as a `diverged` row (or as
part of such a row), listed in the README's "Differences from PHP", and covered by a test.

1. **Codabar start and stop.** PHP always adds `A` at both ends, so input that already carries
   start and stop characters is encoded with duplicates. The port uses the caller's characters.
2. **Case in Code 39 Full ASCII and Code 93.** PHP uppercases the input, so `a` and `A` encode
   identically although both symbologies can carry lowercase. The port keeps the case.
3. **Vertical tab.** PHP cannot encode `0x0B` in Code 39 Full ASCII and Code 93. The port encodes it
   as the standards define.
4. **Strict input validation** where PHP warns, crashes, hangs or silently changes data:
   - longer input for `EAN2`, `EAN5`, `EAN8`, `EAN13`, `UPCA` and `UPCE` is rejected (PHP cuts it);
   - empty input is rejected where section 1.3 says so (PHP derives a symbol from it);
   - letters in `POSTNET`, `PLANET` and `IMB`, and punctuation in `RMS4CC` and `KIX`, are rejected;
   - `PHARMA` and `PHARMA2T` enforce the range of the standard (PHP has none; `PHARMA2T` never
     returns for 0, empty or non-numeric input);
   - `GS1-128` input must be well formed with non-empty values and encodable bytes (PHP drops empty
     elements and stray text, and hangs on bytes it cannot encode).
5. **Matrix parameters.** The level of `QRCODE` is case-insensitive and an unknown level is an error;
   the aspect ratio and error correction level of `PDF417` and the Macro numbers are validated (PHP
   coerces them silently).
6. **Matrix symbols.** Version, mask, compaction and dimensions are the port's choice. The PHP output
   of a QR symbol changes from run to run.
7. **Negative padding** is `ErrInvalidOption`; PHP clamps it to 0.
8. **Colours and text are escaped**; PHP writes both unescaped into SVG and HTML.
9. **Sizes and logos are bounded** (section 5.7); PHP has no limits.
10. **A text band that does not fit** is `ErrInvalidOption`; PHP emits negative bar heights.
11. **Logos** come from memory, never from a path or URL; a logo that cannot be used is an error (PHP
    ignores it); a logo that would not fit is scaled down.
12. **JPEG** uses the retail layout and label margin; PHP's JPEG does not.
13. **Stored files** use the names, directory confinement and atomic writes of section 8; PHP builds
    the name from a slug of the code, overwrites without locking, and needs a Laravel application to
    return a path. Stored matrix PNGs use exact module bounds; PHP's file variant overdraws one pixel
    of each module.
14. **Errors** are typed. The check-digit error always names both digits; PHP's message omits a digit
    that is 0 and swaps the two digits.
15. **Generators are immutable values**; PHP keeps padding, logo and store path as mutable state of a
    shared instance.
16. **Laravel for Go** configuration is programmatic (`laravelbarcode.New`); PHP publishes a config
    file with one key.

## 10. Verification contract

The fixtures are owned by `bowerbird-si/laravel-rust-barcode` and synced into `testdata/conformance/`
with `scripts/kit parity sync`. The ability ids in `parity.toml` are the owner's.

**Case ids.** Every conformance test is a subtest named with the fixture case id, so a failure names
the case.

**SVG and HTML.** For every fixture case whose input section 9 does not list as different, the Go
output must equal the fixture's recorded output byte for byte. For cases that section 9 lists, the test
asserts the documented behaviour (an error, or the escaped output).

**PNG and JPEG.** The Go image is decoded and compared with the recorded facts: width and height,
whether the background is transparent, the background and foreground RGBA values, and the dark runs on
the recorded scanline rows (for JPEG with a tolerance of 24 per channel, sampled at bar centres). Where
text is drawn, the bounding box of the dark pixels in the text band must have the same width to within
3 pixels and the same centre to within 2 pixels.

**Matrix symbols, three tiers.**

1. Renderer parity, always: given the reference grid of the fixture (the recorded module grid of the
   PHP symbol), the Go renderer must reproduce the fixture's SVG and HTML bytes. Tests build the
   reference matrix with a constructor that exists only in the test build of package `barcode` (a
   function declared in a `_test.go` file of the package, which is not public API).
2. Decode parity, always: an independent decoder must recover exactly the input bytes. QR codes,
   Data Matrix and linear symbols are decoded with `github.com/makiuchi-d/gozxing` v0.1.1 (MIT; a port
   of Apache-2.0 ZXing). PDF417, including Macro metadata (segment index, file ID and the
   optional fields), is decoded with `github.com/ericlevine/zxinggo` v0.1.0 (Apache-2.0); its
   result metadata for PDF417 carries the Macro fields. Both are test-only dependencies; their
   licence notices are added to `NOTICE` when they are added.
3. Encoder parity, where it holds: when Go's own encoder produces the reference grid, the test also
   asserts it (this is a stronger result, never a requirement).

**Differences.** Every item of section 9 has a test that shows the port's behaviour.

## 11. Public specifications and references

ISO and IEC standards are paid; the implementer may instead work from public descriptions of the same
content (encyclopedia articles and vendor specifications) and from permissively licensed
implementations. In all cases the fixtures verify the result.

- Code 39 and Full ASCII Code 39: ISO/IEC 16388; ANSI MH10.8M-1983.
- Code 93: ANSI/AIM BC5-1995 USS Code 93; ISO/IEC 16387.
- Code 128: ISO/IEC 15417. GS1-128: GS1 General Specifications (GS1-128 barcode; section 3 for the
  Application Identifiers). `design/gs1-ai-registry.md` records the accepted identifiers.
- EAN/UPC: ISO/IEC 15420; GS1 General Specifications (EAN/UPC barcodes).
- Interleaved 2 of 5: ISO/IEC 16390. Industrial 2 of 5: no formal standard; public descriptions.
- MSI: no public standard-body specification; public descriptions and vendor specifications.
- Codabar: ANSI/AIM BC3-1995 USS-Codabar. Code 11: no formal standard; public descriptions.
- Pharmacode: Laetus, Pharmacode technical information (one-track and two-track).
- POSTNET and PLANET: USPS Publication 25 and the USPS barcode certification documents.
  Intelligent Mail Barcode: USPS-B-3200.
- Royal Mail 4-State Customer Code: Royal Mail specification for 4-state barcodes (Mailmark). KIX:
  PostNL KIX-code specification.
- QR Code: ISO/IEC 18004. Data Matrix: ISO/IEC 16022. PDF417 and Macro PDF417: ISO/IEC 15438.
- Permissively licensed implementations to study or use: `github.com/boombuler/barcode` v1.1.1 (MIT:
  Code 39, Code 93, Code 128, EAN, Codabar, Interleaved 2 of 5, Data Matrix, PDF417, QR Code),
  `github.com/krobertson/go-qr` (MIT; QR Code, as used by `laravel-go-qrcode`), ZXing (Apache-2.0).
- Bitmap font for human-readable text: `golang.org/x/image/font/basicfont` (BSD-3-Clause; 7 by 13
  pixels).

## 12. Provenance and handover log

- **2026-12-04, spec writer (session 1, Go, GIN-3170).** Read the published documentation of
  `milon/barcode` v13.6.0 and ran the package to observe its public output (SVG, HTML, PNG and JPEG
  output, dimensions, bar runs, error messages). Read parts of the PHP source and tests as the spec
  writer is allowed to; no code, table or identifier of the upstream is in this repository. Wrote this
  specification and `design/gs1-ai-registry.md`. The Go API design was reviewed with
  `claude-opus-5-5`; the specification was reviewed with Codex `gpt-6.2-sol`.
- **Pending: implementer (session 2, Go, GIN-3170).** A fresh session that has never read the PHP
  source or tests. It appends its entry here when it starts and when it finishes.
