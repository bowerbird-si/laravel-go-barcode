# laravel-go-barcode: behaviour and API specification

This document is the complete contract for `github.com/bowerbird-si/laravel-go-barcode` (repository
`bowerbird-si/laravel-go-barcode`, docs slug `go-barcode`, Linear GIN-3170): an independent implementation,
under the MIT licence, of the behaviour of `milon/barcode` v13.6.0 (commit
`aff97c2d830c826313a2c435d3485479249b8747`, licensed LGPL-3.0) for Go and Laravel for Go.

It was written from published barcode standards, public descriptions of them, permissively licensed
reference implementations, the public documentation of the PHP package, and the observed output of
running the PHP package. It contains no upstream source code, no pseudocode that follows the upstream's
structure, no private upstream identifiers, and no tables or data copied from the upstream.

## 0. Rules for contributors

### 0.1 The provenance rule

**Nobody who writes code for this package reads, copies, translates or adapts the PHP package's source
files or its tests.** `AGENTS.md`, `README.md`, `NOTICE` and `CONTRIBUTING.md` repeat this rule in the
same words. If you have read the source or the tests by accident, stop, say so, and the spec writer
reviews what you wrote since then (section 12).

These are the inputs an implementer may use, and what each may be used for:

| Input | Read | Depend on as a Go module | Copy code or tables into this repository |
| --- | --- | --- | --- |
| This specification and `design/` | yes | — | — |
| The public specifications in section 11 and public descriptions of them | yes | — | data tables come from here |
| The published documentation of the PHP package | yes | — | — |
| The synced fixtures (the recorded output of the PHP package) | yes | — | never: tests only |
| Third-party implementations under MIT, BSD or Apache-2.0 licences | yes | yes, justified in the pull request | yes, under the licence: a provenance header (source, version, licence) on the copied code or table and the licence notice in `NOTICE` |

Anything else about the PHP package, including its source, its tests, its issue tracker discussions
of code, and blog posts that quote its source, is off limits.

### 0.2 Which contract wins

1. Section 9 (deliberate differences) wins over every fixture.
2. Otherwise the fixture wins over this document. Where Go output differs from a fixture byte by byte
   and section 9 does not explain it, the port or this document is wrong, never the fixture: stop and
   tell the spec writer. Fixtures are never edited in this repository.
3. Behaviour that no fixture covers is governed by this document alone.

### 0.3 Words

"Must", "must not" and "may" have their usual meaning. "Observed PHP behaviour" describes what the PHP
package does; it is evidence. The port must reproduce it unless section 9 lists it as a deliberate
difference.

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

Any other name fails with `ErrUnsupportedType`. Observed PHP behaviour: the same set, matched
case-insensitively, error message `Unsupported barcode type: <name as given>`.

### 1.2 Matrix symbology specification grammar

A matrix symbology can be written as a comma-separated specification string, as in PHP. The first
field is the symbology name, matched ASCII case-insensitively and without surrounding whitespace; the
other fields are positional parameters and may be empty.

| Specification | Fields after the name |
| --- | --- |
| `QRCODE` | none: error correction level L |
| `QRCODE,<level>` | one field: empty (level L), or one ASCII letter `L`, `M`, `Q`, `H` in any case |
| `DATAMATRIX` | none |
| `PDF417,<aspect>,<ecl>,<total>,<index>,<file-id>,<o0> … <o6>` | every field after the name is optional; empty means the default |

Rules the parser enforces on a specification string. Every violation is `ErrInvalidOption`; only an
unknown name is `ErrUnsupportedType`.

- The string is at most 4096 bytes and has at most 13 fields.
- Aspect: a decimal number greater than 0 and at most 100; empty means 2. The whole field must be the
  number; whitespace is not allowed.
- Error correction level: `-1` or empty means automatic; otherwise an integer from 0 to 8.
- The three Macro fields total, index and file ID are either all empty (no macro) or all non-empty
  (a macro). Some filled and some empty is an error. Total is an integer from 1 to 99999, index an
  integer from 0 to total − 1, and the file ID an integer from 0 to 899. Numeric fields are ASCII
  digits without whitespace or sign; leading zeros are allowed.
- Optional fields follow in the order file name, segment count, time stamp, sender, addressee, file
  size, checksum; an empty field is absent. Text fields (file name, sender, addressee) are 1 to 255
  bytes of printable ASCII. Numeric fields are decimal digits: segment count at most 5 digits and
  equal to total, time stamp at most 10 digits, file size and checksum at most 18 digits. The segment
  count must equal the total when it is given. A checksum must also fit Go's native `int`.
- Optional fields without a complete macro are an error.
- PHP's convention for a comma inside a field is the byte `0xFF`. The parser replaces every `0xFF` in
  the file ID and in all seven optional fields with a comma before it applies the rules above. A
  comma is therefore only accepted in text fields.
- `String` writes the inverse: the name in uppercase, `QRCODE` with `,` and the level unless the level
  is L, `PDF417` with the aspect unless it is 2, the level unless it is automatic, then the Macro
  fields up to the last non-empty one, and `0xFF` for a comma in a text field. Parsing the output of
  `String` gives back an equal value.

Observed PHP behaviour: names with surrounding whitespace are unsupported; `QRCODE, H` and `QRCODE,l`
are accepted and encoded with level L (only an exact uppercase `L`, `M`, `Q`, `H` is honoured); extra
fields are ignored; the aspect is the leading number of the field (`2px` is 2, `abc` is 0) with no
range check; an error correction level outside −1 to 8 is treated as automatic; Macro numbers are
taken as their leading integer with no validation (index greater than total is accepted); a partial
macro tuple means no macro; the file ID is any text; `-1` as aspect crashes with a PHP `TypeError`.

### 1.3 Input text rules

- Input is a byte string. For linear symbologies the limit is 1024 bytes; for matrix symbologies
  16384 bytes. Longer input fails with `ErrDataTooLong` before any work is done.
- Empty input is accepted only by `C39`, `C39+`, `C39E`, `C39E+`, `C93`, `C128`, `C128A`, `C128B` and
  `C128C`, which encode a symbol that carries no data. Every other symbology rejects empty input with
  `ErrInvalidCode`. QR preserves the two literal bytes `0x5C 0x30` (backslash and zero) exactly.
- The printed text (section 5) is the input as the caller supplied it, with one exception: the digit
  groups of `EAN8`, `EAN13` and `UPCA` are cut from the input after it has been padded with leading
  zeros to 7, 12 or 11 digits, and `UPCE` prints `0`, the six digits and the computed check digit.

## 2. Linear symbology rules

Each item gives the public specification, the accepted input, the encoding rules, and the observed PHP
behaviour where the port differs or where it matters for parity.

**C39, C39+** — ISO/IEC 16388. Input is uppercased first (ASCII `a`–`z` to `A`–`Z`). The accepted
characters are `0`–`9`, `A`–`Z`, space and `- . $ / + %`; any other byte fails with the Code 39
character-set hint. Each character is one symbol of 9 elements (5 bars, 4 spaces; 3 wide and 6 narrow
elements, 15 modules). The data is wrapped in `*` start and stop symbols. `C39+` appends the modulo-43
check character of the standard in front of the stop symbol, computed over the uppercased data. After
every symbol, including the stop symbol, comes one narrow inter-character gap, so the total width is
16 modules per symbol (empty input is 32 modules). Bars fill the full height.

**C39E, C39E+** — ISO/IEC 16388 Annex A (Full ASCII Code 39). Input is any byte `0x00`–`0x7F`; bytes
from `0x80` up fail with `ErrInvalidCode`. The 39 characters that Code 39 and ASCII share (`0`–`9`,
`A`–`Z`, `-`, `.`, space) are one symbol each. Every other ASCII character is the two-symbol sequence of
Annex A: a shift character (`+`, `/`, `%` or `$`) and a Code 39 character. Examples: `a` is `+A`, `!` is
`/A`, `:` is `/Z`, `@` is `%V`, `~` is `%S`, `0x01` is `$A` and `0x0B` is `$K`. Because the shift
characters are not data characters in Full ASCII mode, `+`, `/`, `%` and `$` given as data are
themselves encoded as two-symbol sequences (`/K`, `/O`, `/V` and `/D`). The case of letters is kept.
`C39E+` appends the modulo-43 check character computed over the expanded sequence. The gap and width
rules of `C39` apply.
Observed PHP behaviour: the input is uppercased before expansion, so `a` and `A` encode identically,
and `0x0B` cannot be encoded. Section 9 lists both as deliberate differences.

**C93** — Code 93 (ANSI/AIM BC5-1995 USS-93). Input is any byte `0x00`–`0x7F`; bytes
from `0x80` up fail. Code 93 has 43 base data symbols (digits, uppercase `A`–`Z`, `- . space $ / + %`) and
four shift symbols `($)`, `(%)`, `(/)` and `(+)`. The start and stop symbol is separate. Lowercase uses
the dedicated `(+)` shift followed by the corresponding uppercase letter. Other Full ASCII
characters use the two-symbol shift sequences of the standard:
for example `!` is `(/)A`, `:` is `(/)Z`, `@` is `(%)V`, `~` is `(%)S`, `0x01` is `($)A` and `0x0B` is
`($)K`. Use Full ASCII shift sequences for literal `$`, `%`, `+` and `/` as well, matching PHP's
choice for those characters. The first check character, `C`, uses the weighted sum of symbol values
with weights 1 to 20 cycling from the right, modulo 47. The second, `K`, uses the data and `C` with
weights 1 to 15 cycling from the right, modulo 47. Each check character is the symbol whose value is
the remainder. Shift symbols count by their value. The symbol is start, data, `C`, `K`, stop, followed by
one single-module termination bar. Bars fill the full height.
Observed PHP behaviour: the input is uppercased first, so `a` and `A` encode identically, and `0x0B`
cannot be encoded. Section 9 lists both as deliberate differences.

**Standard and Interleaved 2 of 5.** Input is digits only. Any other byte fails with the numeric hint.
`S25+` and `I25+` append the weighted modulo-10 check digit (odd positions weighted 3, even positions
weighted 1, counting the first digit as position 1). In all four types, a leading zero makes an odd
digit count even after the check digit is added, if applicable.

The sequences below give widths in modules, from left to right, alternating bar and space
and starting with a bar. They were measured from the SVG rectangle widths and positions and
the overall SVG width at one pixel per module. All bars are full height.

**S25 and S25+.** The start is `2, 1, 2, 1, 1, 1` (8 modules). The stop is
`2, 1, 1, 1, 2` (7 modules) and ends at the right edge of the symbol. Each digit takes
14 modules and has three 1-module bars and two 3-module bars. Each bar is followed by a
1-module space, including the last bar of each digit. That final space is the entire gap
before the next digit or the stop. The narrow-to-wide ratio is 1:3 in the data and 1:2 in
the guards. All ten digit patterns and their spacing match Zint's Industrial 2 of 5.
Zint uses 3-module bars in the corresponding guard positions, giving 10-module start and
9-module stop patterns. [Zint Industrial 2 of 5 reference][zint-industrial]

**I25 and I25+.** The start is `1, 1, 1, 1` (4 modules). The stop is `2, 1, 1, 1`
(5 modules). The visible stop consists of a 2-module bar, a 1-module space and a 1-module
bar. The final 1-module blank is part of the stop and counts toward the symbol width even
with zero padding. Each digit pair has 14 modules. The first digit gives five bars and the
second gives the five alternating spaces, with three narrow and two wide elements per digit.
The wide data bars, wide data spaces and first stop bar all measure 2 modules, so the
narrow-to-wide ratio is 1:2 throughout. The wide positions for each digit match Zint's
Interleaved 2 of 5, which uses a 1:3 ratio. The pairs are consecutive with no extra gap.
[Zint Interleaved 2 of 5 reference][zint-interleaved]

In PHP, empty input produces only the start and stop for `S25` and `I25`, for widths of 15
and 9 modules respectively. For `S25+` and `I25+`, PHP encodes `00` between the guards.
The check digit is zero and the leading zero makes the digit count even. Both ports reject
all four inputs with `ErrInvalidCode` (sections 1.3 and 9, item 4).

PHP dispatches only `S25`, `S25+`, `I25` and `I25+` in this family. Matrix, IATA, Data
Logic, ITF-14, Leitcode and Identcode have no separate types. The unsupported-type fixtures
also pin rejection of Zint's separate Industrial name `C25IND` and the shorthand `ITF`.

[zint-industrial]: https://github.com/zint/zint/blob/0ae2739546f26b93eb292930e83fe3d2a45f6326/backend/2of5.c
[zint-interleaved]: https://github.com/zint/zint/blob/0ae2739546f26b93eb292930e83fe3d2a45f6326/backend/2of5inter.c

**C128** — ISO/IEC 15417, automatic subset selection. Input bytes `0x00`–`0x7F` are data; bytes `0xF1`,
`0xF2`, `0xF3`, `0xF4` are FNC1, FNC2, FNC3, FNC4; every other byte fails with the Code 128 hint. The
encoder must produce exactly this symbol structure:

1. The input is cut into digit runs and the text between them. A digit run is a maximal run of digits
   with at least 4 digits; shorter runs of digits are text.
2. A digit run is encoded two digits per symbol in Subset C, taking digits from the start of the run.
   When the run has an odd length its last digit is not part of the Subset C section; it is encoded as
   one character of the text section that follows the run.
3. Text is cut into sections: maximal runs of control characters (bytes `0x00`–`0x1F`) and everything
   else between them. A section of control characters is encoded in Subset A. Every other text section
   is encoded in Subset B, also when all of its characters could be encoded in Subset A (for example
   `ABC`), and also when it holds only FNC characters. FNC characters are encoded in whichever subset
   is active, never in Subset C.
4. The start symbol is:
   - C, when the input begins with a digit run, or with one FNC character followed by a digit run;
   - A, when the input begins with a control character;
   - B in every other case, including empty input, text, and FNC characters alone.
   A lone leading FNC character before a digit run is encoded first, in Subset C (only FNC1 may be used
   there; another FNC character in that position is `ErrInvalidCode`).
5. Entering Subset C uses the Code C symbol. Leaving it uses Code A or Code B, also for a single
   character (so the last digit of an odd digit run follows a Code B or Code A symbol).
6. Change between Subsets A and B using the active-subset rules below. These rules override
   the nominal text sections in step 3 wherever necessary to preserve the input.
7. The check symbol is the sum of the symbol values with their weights, modulo 103. The start symbol
   and the first symbol after it each have weight 1; every further symbol has the weight of the one
   before plus 1. The check symbol is followed by the stop pattern of 13 modules.

In automatic `C128`, track the active subset after each codeword. `SHIFT` selects the other
alphabet (A or B) for exactly the next data codeword, then the active subset resumes. Use one
`SHIFT` for an isolated byte that needs the other alphabet. If the run contains two or more bytes
that need the other alphabet, use one Code A or Code B latch for the run. Subset A is needed for
`0x00`–`0x1F` and Subset B for `0x60`–`0x7F`. In a corrected run, encode bytes shared by A and B
in the latched subset. Stay there until another byte or a Subset C digit run requires a change.
Keep the existing selection for cases that already decode correctly, and the same checksum and
stop rules for all cases.

In particular, while B is active, PHP can emit one `SHIFT` before a run of control bytes
(`0x00`–`0x1F`) and then write the rest of the run as if A remained active. For fixture
`c128-auto-svg-two-controls` the three-control run `03 04 04` becomes `03 64 64`. Both ports latch
to A for the run and encode the final `42`, which is available in A, without switching back.
The bytes recovered must be `41 42 03 04 04 42` (section 9, ADR 0001).

The stop pattern is emitted as bars of widths 2, 3 and 1, then one narrow space, a bar of width 2, and
two further dark elements of width 0. The port lists these two zero-width dark elements in the encoded
symbol (section 4) and reproduces them in SVG and HTML (section 5).

**C128A, C128B** — ISO/IEC 15417, fixed subset. Input bytes `0x00`–`0x5F` plus FNC for Subset A;
bytes `0x20`–`0x7F` plus FNC for Subset B. Lowercase letters and `` ` `` fail in Subset A; control
characters fail in Subset B, each with the subset's hint. The symbol is start, data, check, stop.

**C128C** — ISO/IEC 15417, Subset C. Input is an even number of digits, optionally preceded by one
FNC1 byte. Non-digits fail with the digits-only hint; an odd number of digits fails with the even-length
hint. The symbol is start, optional FNC1, digit pairs, check, stop.

**GS1-128** — GS1 General Specifications (the GS1-128 barcode) and ISO/IEC 15417. Input is a sequence
of elements, each an Application Identifier in parentheses followed by its value. The parser and
encoder apply exactly these rules:

1. Syntax: the input must start with `(` and consist only of elements. An element is `(`, one or more
   ASCII digits, `)`, and a value of at least one byte that lasts up to the next `(` or the end of the
   input. A value may contain any byte except `(`.
2. Length: the identifier must be listed in `design/gs1-ai-registry.md`, else the call fails with the
   reason "unknown application identifier". A fixed-length value has exactly the listed number of
   bytes; a variable-length value has at least the listed minimum and at most the listed maximum.
3. Characters: every byte of every value must be printable ASCII (`0x20`–`0x7E`).
4. Nothing else is validated. The port does not check that numeric elements contain digits, that
   dates are valid dates, or check digits of GTIN, SSCC or GLN elements, because the PHP package does
   not.
5. For each element, the identifier digits and the value are concatenated and cut into pieces of two
   characters from the left; a final piece may have one character.
6. The symbol starts with Start C followed by FNC1.
7. A piece of two digits is encoded as one Subset C symbol when Subset C is active. Otherwise the
   encoder latches to the first subset, in the order C, then B, then A, that can encode the whole
   piece, with the Code C, Code B or Code A symbol. A piece that no subset can encode as a whole is
   cut into single characters that are encoded the same way.
8. After every variable-length element that is not the last element, FNC1 is encoded.
9. The active subset carries over from one element to the next; the encoder never resets it. A latch
   stays in effect until the next latch.
10. The check symbol and the stop follow as for Code 128.

The registry is the set the PHP package accepts at v13.6.0, observed. It is smaller than the GS1
specification: identifiers the specification defines, such as the measures `3100` to `3709`, are
rejected by the PHP package as unknown and therefore by the port.

Observed PHP behaviour: an element with an empty value is silently dropped together with its identifier
(so `(01)` alone encodes an empty symbol and bypasses the length check); text that does not form an
element (a stray `(`, or `((CD`) is silently ignored; bytes that Code 128 cannot encode make the PHP
process hang. Section 9 lists the strict parsing as a deliberate difference.

**EAN2, EAN5** — ISO/IEC 15420 add-ons. Input is digits only, at most 2 (respectively 5) digits;
shorter input is padded with leading zeros, longer input and other bytes fail with `ErrInvalidCode`.
The parity pattern is selected by the number modulo 4 for `EAN2` and by the weighted sum of the digits
(weights 3 and 9, alternating from the left) modulo 10 for `EAN5`. The parity patterns, digit
encodings and guard and separator patterns are those of the standard. Total width is 20 modules for
`EAN2` and 47 for `EAN5`.
Observed PHP behaviour: longer input can encode. EAN-2 uses the whole number to choose parity
and draws the first two digits. EAN-5 uses the first five digits for both parity and bars. Malformed
input can throw a PHP type error or emit warnings.

**EAN8, EAN13, UPCA** — ISO/IEC 15420. Input is digits only; other bytes and empty input fail with
the numeric hint. The maximum lengths are 8, 13 and 12 digits; longer input fails with
`ErrInvalidCode`. Shorter input is padded with leading zeros to 7, 12 and 11 digits and the modulo-10
check digit is computed (the rightmost digit weighted 3, then alternating 1 and 3). Input of the full
length carries its own check digit: when it differs from the computed digit the call fails with a
`*CheckDigitError`. UPC-A is encoded as an EAN-13 symbol with number system 0. The symbol is left guard
(3 modules), data digits with the parity pattern of the first digit (EAN-13) or all A parity (EAN-8),
centre guard (5 modules), right-half digits with C parity, right guard (3 modules): 67 modules for
EAN-8 and 95 for EAN-13 and UPC-A. Bars have two heights (section 5.2).
Observed PHP behaviour: longer numeric input uses the first 8, 13 or 12 digits, including the
check digit. A mismatch still fails.

**UPCE** — ISO/IEC 15420. Input is digits only, at most 6 digits; longer input and other bytes fail.
Shorter input is padded with leading zeros to 6 digits. The six digits are expanded to the 11-digit
UPC-A form with number system 0 by the standard's four cases (last digit 0, 1 or 2; 3; 4; 5 to 9), the
UPC-A check digit is computed from that form, and the six digits are encoded with the parity pattern
that the check digit selects, between the left guard (3 modules) and the right guard (6 modules): 51
modules.
Observed PHP behaviour: longer input is accepted and silently reduced to its last six digits, so an
8-digit UPC-E with its check digit loses its leading zero.

**MSI** — MSI (Modified Plessey). Input is digits and uppercase `A`–`F` (values 0 to 15); lowercase
letters and every other byte fail with the numeric hint. Each value has the standard's pattern of four
narrow or wide bars, between the start pattern and the stop pattern.

**MSI+** — as `MSI`, with one check value appended before encoding: the weighted sum of the values,
with weights 2, 3, 4, 5, 6, 7, then 2 again, counting from the rightmost value, modulo 11; the check
value is 11 minus the remainder, or 0 when the remainder is 0. A check value of 10 is encoded as the
two values 1 and 0. Observed PHP behaviour matches this rule (verified on 300 random inputs).

**POSTNET, PLANET** — USPS POSTNET and PLANET. Input is digits; hyphens and spaces are removed first,
every other byte fails with `ErrInvalidCode`. A check digit that makes the digit sum a multiple of 10
is appended. The symbol is a full-height frame bar, five bars per digit with the tall and short pattern
of the standard (PLANET uses the inverse patterns), each followed by a one-module space, and a final
full-height frame bar. The vertical scale is 2 (section 4).

**RMS4CC** — Royal Mail 4-State Customer Code. Input is `0`–`9` and `A`–`Z`; lowercase ASCII letters
are uppercased, every other byte fails with `ErrInvalidCode`. A check character is appended: the row
and column sums of the character values (0 to 5) in the standard's 6 by 6 table, each modulo 6, select
the check character. The symbol is a start bar, four bars per character, and a stop bar. The vertical
scale is 3.

**KIX** — PostNL KIX. Input as `RMS4CC`, without a check character or start bar. The vertical
scale is 3. KIX has no stop bar. Its one-module spaces follow each bar, including the final
data bar, for 8 modules per character. The last space is part of the symbol width,
separate from any renderer padding.

**IMB** — USPS-B-3200. Input is 20 digits, optionally followed by a hyphen and a routing code of 5, 9
or 11 digits. Any other form fails with `ErrInvalidCode`. The tracking code and the routing code are
converted to one binary number as the standard defines, the 11-bit frame check sequence is computed
with the standard's CRC and appended, and the result is converted into 65 characters of the standard's
character set, each encoded as one four-state bar (vertical scale 3).
Observed PHP behaviour: there is no validation; short, long and empty input encode a symbol, letters
crash with a PHP `ValueError`.

**CODABAR** — ANSI/AIM BC3-1995 USS-Codabar. Input is `0`–`9` and `- $ : / . +`, with optional start
and stop characters `A`–`D` (lowercase ASCII letters are uppercased). Every character, including the
start and stop characters, is 7 elements (4 bars and 3 spaces) with the narrow and wide pattern of the
standard. One narrow gap follows each character, including the stop. The letters `A`–`D` are allowed
only as the first or the last character; a letter anywhere else fails with `ErrInvalidCode`. The
symbol carries one start and one stop character. A letter at the first position is the start, a letter
at the last position is the stop, and `A` is used where a letter is missing. One letter is the start
character and gets an `A` stop. Two letters encode the supplied start and stop with no data. Bars
fill the full height.
Observed PHP behaviour: `A` is always added in front of and behind the input, so `1234` gives `A1234A`
and `A1234B` gives `AA1234BA`. Section 9 lists the difference.

**CODE11** — Code 11. Input is `0`–`9` and `-`; every other byte fails. Check digit `C` is always
appended: the weighted sum of the character values with weights from 1 upwards, cycling back to 1 after
10, counting from the right, modulo 11; a check value of 10 is `-`. When the input has more than 10
characters (11 or more), check digit `K` follows, computed over input and `C` with weights from 1
upwards, cycling back to 1 after 9, modulo 11, again with 10 as `-`. Characters have the narrow and
wide pattern of the standard, between the start and stop characters. Bars fill the full height. The
threshold was verified: 10 characters of input give one check digit, 11 give two.

The Code 11 stop has five alternating runs in modules, starting with a bar:
`1, 1, 2, 2, 1` (7 modules). PHP then leaves a 1-module blank after the last bar.
Include this gap in the symbol width even when padding is zero, for 8 modules total
from the start of the stop to the right edge. All three SVG fixtures show this layout.

**PHARMA** — Laetus Pharmacode, one-track. Input is a decimal integer from 3 to 131070; leading zeros
are allowed; anything else, including a non-numeric string, fails with `ErrInvalidCode`. The value is
not written as binary digits. The bars are produced from the right: repeat until the value is 0 — when
the value is odd the bar is narrow and the value becomes (value − 1) / 2; when it is even the bar is
wide and the value becomes (value − 2) / 2. The bars are then read from the left in reverse order. A
wide bar is 3 modules and a narrow bar 1 module; every bar is followed by a 2-module space, except the
last one. (Equivalently, read from the right, a narrow bar at position n adds 2 to the nth power and a
wide bar adds twice that.) Examples: 3 is two narrow bars, 16 is wide, narrow, narrow, narrow, and
131070 is sixteen wide bars. Bars fill the full height. Observed PHP behaviour: there is no range
check; `0`, empty and non-numeric input give an empty symbol of width 0, and values above 131070
encode.

**PHARMA2T** — Laetus Pharmacode, two-track. Input is a decimal integer from 4 to 64570080; anything
else fails with `ErrInvalidCode`. The digits are produced from the right: repeat until the value is 0 —
the remainder modulo 3 gives the digit (remainder 0 gives digit 3 and the value becomes
(value − 3) / 3; remainder 1 gives digit 1; remainder 2 gives digit 2) — and the digits are read from
the left in reverse order. Each digit is one bar followed by a space: 1 a bar in the lower half, 2 a bar
in the upper half, 3 a full-height bar. The vertical scale is 2.
Observed PHP behaviour: values 1 to 3 encode, there is no upper bound, and `0`, empty or non-numeric
input never returns.

## 3. Matrix symbology rules

**QR Code** — ISO/IEC 18004, Model 2, versions 1 to 40. Input may be any bytes up to the capacity of
version 40 at the chosen level. Empty input fails with `ErrInvalidCode`; input beyond the capacity fails
with `ErrDataTooLong`. The encoder must produce a standard-conformant symbol that decodes to exactly
the input bytes:

- It selects the smallest version that holds its segmentation (numeric, alphanumeric, Kanji, byte
  mode as the standard defines them) and a mask by the standard's evaluation rule.
- An input of ASCII bytes only (`0x00`–`0x7F`) carries no ECI.
- Other input is encoded in byte mode. When it is valid UTF-8 the symbol signals ECI 26 (UTF-8);
  when it is not valid UTF-8 it signals ECI 3 (ISO 8859-1), which can represent every byte.

Mode selection, version and mask are the port's choice; they are not required to match the PHP output
(section 10).
Observed PHP behaviour: the level is only honoured when uppercase; of the eight mask patterns a random
two are evaluated, so the same input gives different symbols from run to run; for odd-length
alphanumeric data the version can be one larger than the smallest possible.

**Data Matrix** — ISO/IEC 16022, ECC 200. Input may be any bytes up to the capacity of the largest
symbol: empty input is `ErrInvalidCode`, more is `ErrDataTooLong`. The encoder must produce a
standard-conformant symbol that decodes to exactly the input bytes, in the smallest square size that
holds the data. Compaction (ASCII, C40, Text, X12, EDIFACT, Base256) is the port's choice. ECI is
signalled as for QR Code: none for ASCII, ECI 26 for other valid UTF-8, ECI 3 otherwise.
Observed PHP behaviour: square symbols from 10 by 10 upwards.

**PDF417** — ISO/IEC 15438. Input may be any bytes up to the capacity of one symbol (928 codewords,
including the symbol length descriptor, padding and error correction). Empty input is
`ErrInvalidCode`; more is `ErrDataTooLong`. The encoder must produce a standard-conformant symbol that
decodes to exactly the input bytes:

- Error correction level 0 to 8 as requested. Automatic means the lowest level whose recommended
  capacity (the standard's error correction recommendations) covers the data codewords.
- The aspect ratio (overall width divided by overall height) guides the choice of data columns and
  rows: the port chooses 1 to 30 data columns and 3 to 90 rows so that the symbol comes as close to
  the ratio as the standard's limits allow.
- Text compaction, byte compaction and numeric compaction are the port's choice. Printable ASCII input
  is encoded without an ECI; other input follows the ECI rule of QR Code.
- The symbol length descriptor is the first codeword.

**Macro PDF417** — the optional macro feature of ISO/IEC 15438:2015 Annex H. A Macro request
(section 1.2) adds a control block after the data and padding codewords.

- codeword 928;
- the segment index as a 5-digit number in numeric compaction (two codewords);
- one direct codeword whose value is the file ID, between 0 and 899. Codeword 1 decodes as
  `001`;
- for each present optional field, in ascending field number: codeword 923, the field number (0 file
  name, 1 segment count, 2 time stamp, 3 sender, 4 addressee, 5 file size, 6 checksum), and the value.
  Text fields are encoded in text compaction; the segment count as a 5-digit number and the time stamp
  as a 10-digit number in numeric compaction; file size and checksum as numbers in numeric compaction.
- codeword 922 when the segment is the last of the file (index equals total minus 1).

The segment total is stated in the symbol only through the optional segment count field; a caller who
wants decoders to report it must supply it. The capacity limit includes the control block.
Observed PHP behaviour: the file ID is encoded in text compaction, so a standard decoder reads a
different file ID. PHP also accepts indices outside the segment total. See section 9 and the
[ZXing PDF417 decoder][macro-decoder].

[macro-decoder]: https://github.com/zxing/zxing/blob/zxing-3.5.3/core/src/main/java/com/google/zxing/pdf417/decoder/DecodedBitStreamParser.java

## 4. Encoded symbols

Encoding produces an immutable value that renderers turn into any format.

**Linear symbol** (`Bars`):

- `Code()` is the input as supplied.
- `Width()` is the total width in modules, including trailing gaps and the zero-width elements.
- `Rows()` is the vertical scale: 1 for full-height symbologies; 2 for `POSTNET`, `PLANET` and
  `PHARMA2T`; 3 for `RMS4CC`, `KIX` and `IMB`; 11 for `EAN8`, `EAN13`, `UPCA` and `UPCE`.
- `Len()` elements in order from the left, bars and spaces alike. Each element has a horizontal
  position and width in modules, a vertical position and height in units of `Rows()`, a flag that
  tells a bar from a space, and a flag that marks the retail guard bars (the bars of the three guard
  patterns, full height 11; the data bars have height 7). A space that the symbology counts towards
  the width, such as the gap after the stop symbol of Code 39, is listed. Elements of width 0 are
  listed.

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
  write the string exactly as it was supplied, so byte parity holds for any colour the caller gives;
  PNG and JPEG use the RGB value. The last foreground option wins.
- Background: must be opaque (`ErrInvalidOption` otherwise). Only PNG uses the supplied background.
- Padding: 0 or more (`ErrInvalidOption` for a negative value).
- Bar width, height, module width and module height: finite, greater than 0, and at most `MaxModule`
  (bar width and module size) or `MaxSide` (height). Integers and fractions are allowed.
- Font size: 1 to `MaxModule`. It only sets the HTML text size; it never shows or hides the text.
  `ShowCode(false)` with `FontSize(18)`, in either order and across `With` calls, hides the text.
- A logo is used by PNG only; with any other format it is `ErrUnsupportedFormat`.
- `InlineSVG` applies to SVG only.

### 5.2 Geometry

**Text band.** The text band is 12 for SVG, the font size plus 12 for HTML, and 13 for PNG and JPEG.
When text is shown without the retail layout, the band is subtracted from every bar height after the
heights were scaled, and the smallest bar of the symbol must keep at least 1 pixel: its scaled height
is the height divided by `Rows()`. When the band is shown with the retail layout, no height is
subtracted, and the height must keep the digit groups clear of the data bars: at least 31 for SVG, at
least 11 fourths of the font size rounded up for HTML (33 for the default 12), and at least 39 for
PNG. Retail JPEG uses a single label with no side margins. Its shortest bar is 7/11 of the requested height before subtracting the 13-pixel band, so it needs at least 22 pixels. A height that is too small is `ErrInvalidOption`.
Without text the minimum height is 1.

**Linear positions.** In SVG and HTML every element's width is its module width times the bar width,
rounded to 3 decimals, half away from zero, on the decimal value (1.2345 becomes 1.235). Every
element's height is its height units times the height divided by `Rows()`, less the text band when
text is shown without the retail layout, rounded the same way. An element's vertical position is its
position units times the height divided by `Rows()`, rounded, plus the padding. The horizontal position
of an element is the running sum of the rounded widths of all the elements before it, bars and spaces,
counted from the left edge of the bar field. The content width is the total module width times the bar
width, rounded the same way.

**Matrix positions.** In SVG and HTML a cell's horizontal position is the left edge of the bar field
plus its column times the module width, without rounding; cells are the module width and height. The
root width and height of an SVG are rounded to 3 decimals; in HTML they are not.

**Number format.** Every number in SVG and HTML is printed with 14 significant digits, trailing zeros
and a trailing decimal point removed (`35`, `38.182`, `0.5`); values from 0.0001 up are printed in
plain notation. The canvas size and the positions of the retail digit groups are not rounded to 3
decimals before printing.

**Canvas.** Linear: width = content width + 2 × padding + 2 × label margin; height = height + 2 ×
padding. Matrix: width = columns × module width + 2 × padding; height = rows × module height +
2 × padding. Both are computed as floating-point numbers and checked against the limits (5.7) before
anything is built. A raster has floor(width) × floor(height) pixels.

**Retail layout** (`EAN8`, `EAN13`, `UPCA`, `UPCE`), in SVG, HTML and PNG: guard bars have the full height;
data bars have 7 elevenths of it. When the text is shown, a label margin of the greater of 10 and 6
times the bar width is added on the left and the right (also for `EAN8`) and the digit groups are
printed separately. The bar field starts at padding plus label margin. The text is never subtracted
from the bar heights.

**Digit zones.** The digit groups of the retail layout sit in zones, given in modules from the left
edge of the bar field: for `EAN13` and `UPCA` the left zone starts at 3 and is 42 wide and the right
zone starts at 50 and is 42 wide; for `EAN8` the left zone starts at 3 and is 28 wide and the right
zone starts at 36 and is 28 wide; for `UPCE` the single group sits in the centre of the whole bar field.
A zone's centre is its start plus half its width, times the bar width. The leading digit is placed 4
pixels left of the bar field, right-aligned to it; the trailing digit 4 pixels right of the bar field,
left-aligned to it.

**Escaping.** SVG text content escapes `&`, `<` and `>`. HTML text escapes `&`, `'`, `<`, `>` and `"`.
Bytes that XML and HTML cannot hold (the C0 controls other than tab, line feed and carriage return,
and the FNC bytes `0xF1` to `0xF4`) are removed from the printed text.

### 5.3 SVG

- Without `InlineSVG` the output starts with the XML declaration `<?xml version="1.0" standalone="no"?>`
  and the SVG 1.1 doctype for `http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd`, each followed by a
  newline. With `InlineSVG` both lines are omitted.
- The root element carries `width`, `height`, `version="1.1"`,
  `xmlns="http://www.w3.org/2000/svg"` and `shape-rendering="crispEdges"`.
- Linear symbols: a group `id="bars"` with the foreground as `fill` and `stroke="none"`, then one empty
  `rect` element per listed bar (not per space) with `x`, `y`, `width` and `height`. With text and no
  retail layout one `text` element with `id="code"`, the foreground as `fill` and font size 12 is
  anchored in the middle of the content; its baseline is at the height plus the padding. With the
  retail layout the digit groups are separate `text` elements of font size 12 whose baselines are 2
  pixels above the bottom padding edge; each is anchored at its end (leading digit), at its start
  (trailing digit) or in its middle (zone groups).
- Matrix symbols: a group `id="elements"`, then one empty `rect` element per dark cell in row-major
  order, of the module width and height, at the cell's position.
- Indentation is one tab for the group and two tabs for its children; every line ends with a newline.

The fixtures are normative for every byte, including the spacing inside tags.

### 5.4 HTML

- The root is one `div` with the style `font-size:0;position:relative;width:<W>px;height:<H>px;`.
- Every listed bar (not a space) is one `div` with the style
  `background-color:<foreground>;width:<w>px;height:<h>px;position:absolute;left:<x>px;top:<y>px;` and
  the content `&nbsp;`. Each line ends with a newline.
- With text and no retail layout one `div` holds the text: absolutely positioned at the bottom and left
  padding edges, centred, in the foreground colour, the content width wide, with the font size.
- With the retail layout the digit groups are separate `div` elements that all carry
  `position:absolute`, `bottom:<padding>px` (the bottom padding edge is their origin), `line-height:1`,
  the foreground colour and the font size, each followed by a newline: the leading digit in a box from
  the left edge, 4 pixels narrower than the label margin, right-aligned; the trailing digit starting 4
  pixels right of the bar field; each zone group in a box that starts at its zone's start and is the
  zone's width wide, centred.
- The output ends with `</div>` and a newline. Without text the closing `div` is on its own line; with
  the single text line the closing `div` follows on the same line.

The fixtures are normative for every byte, including the spacing inside the styles.

### 5.5 PNG and JPEG

- PNG: 8-bit RGBA, one pixel per pixel unit, transparent where nothing is drawn unless a background is
  set; then the background colour fills the canvas. JPEG has an opaque white background.
- A linear bar covers the pixel columns from the floor of its left edge to the floor of its right edge
  minus 1, and the pixel rows from the floor of its top edge to the floor of its bottom edge, both
  inclusive, clipped to the canvas. The bottom edge is the top edge plus the printed height, so a bar
  covers one row more than its height; this is the PHP rule that the fixtures record.
- A matrix cell covers the pixel columns from the floor of its left edge to the floor of its right edge
  minus 1, and the pixel rows from the floor of its top edge to the floor of its bottom edge minus 1:
  half-open edges, so that whole-number module sizes cover exactly their cells.
- Human-readable text is drawn with the port's bitmap font of height 13 (section 11) in the foreground
  colour. Without the retail layout the text line is centred horizontally with its top row at the
  canvas height minus the padding minus 13; its first row is therefore the last row covered by the
  bars, as in PHP. With the retail layout the digit groups are drawn at the horizontal positions of
  5.2 with their top row at the height plus the padding minus 13.
- PHP's compressed PNG and JPEG bytes and its font glyphs are not reproduced. Conformance compares
  decoded images (section 10).
- JPEG uses one centred label containing the supplied code when text is enabled. Every bar is
  shortened by 13 px for the text. The label margin is zero.
- Matrix symbols have no JPEG output (`ErrUnsupportedFormat`).

### 5.6 Logo overlay (matrix PNG)

1. The fraction must be finite and in (0, 1]; it is clamped to [0.05, 0.35].
2. The logo width is the canvas width (padding included) times the fraction, rounded half away from
   zero to a whole pixel, at least 1. The logo height is the logo width times the source height
   divided by the source width, rounded the same way, at least 1.
3. The box margin is the greater of 2 and 12 percent of the logo width rounded half away from zero.
4. The whole box (logo plus twice the margin) must fit in the canvas. If it does not, the logo is
   scaled down in both dimensions by the smaller of the two ratios that make it fit, rounded half away
   from zero and at least 1, and the margin is reduced to what the canvas allows. The box is never
   clipped.
5. The box is white. Its top left corner is at the canvas centre minus half the box size, with
   truncating division. The logo is drawn at the box corner plus the margin.
6. The logo is resampled to its new size by area averaging. Its alpha is composited over the white box
   (source over); an opaque logo fully replaces the box under it.

`LogoBytes` accepts PNG, JPEG or the first frame of GIF. It checks the byte count and, through the
image header, the dimensions before decoding. `Logo` checks the bounds before it copies the image. A
wrong, damaged or oversized logo is `ErrInvalidOption`. Nothing is fetched and no path is read.

### 5.7 Limits

All limits are constants of the package and are checked before memory is allocated.

| Constant | Value | Checked | Error |
| --- | --- | --- | --- |
| `MaxLinearInputBytes` | 1024 | on entry of `Encode` for linear symbologies | `ErrDataTooLong` |
| `MaxInputBytes` | 16384 | on entry of `Encode` for matrix symbologies | `ErrDataTooLong` |
| symbol capacity | per standard | by the encoders before they build the symbol | `ErrDataTooLong` |
| `MaxSpecBytes` | 4096 | on entry of `ParseType2D` | `ErrInvalidOption` |
| Macro text fields | 255 bytes each | by the `PDF417` constructor and `ParseType2D` | `ErrInvalidOption` |
| `MaxSide` | 16384 | canvas width and height, before rendering | `ErrTooLarge` |
| `MaxPixels` | 67108864 | floor(width) × floor(height), before rasterising | `ErrTooLarge` |
| `MaxModule` | 1024 | bar width, module size, font size (options) | `ErrInvalidOption` |
| `MaxLogoBytes` | 16777216 | encoded logo size | `ErrInvalidOption` |
| `MaxLogoSide` | 4096 | logo width and height | `ErrInvalidOption` |
| `MaxLogoPixels` | 16777216 | logo width times height | `ErrInvalidOption` |

The canvas size is computed as floating-point numbers and fails when it is not a number or exceeds
`MaxSide`; the pixel count is the product of the two floors, compared in 64-bit arithmetic, so no
multiplication can overflow. The size of vector output is bounded without a further rule: a linear
symbol has at most 2 symbols of 10 elements per input byte, so `MaxLinearInputBytes` bounds its
elements at 20480; a QR symbol has at most 177 × 177 cells, a Data Matrix symbol 144 × 144, and a PDF417
symbol 583 × 274.

## 6. Errors

Every error matches one of these sentinels with `errors.Is`, or wraps one:

| Sentinel | Meaning |
| --- | --- |
| `ErrUnsupportedType` | an unknown symbology name or a value that is not one of the package's symbology values |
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

The root package has no dependency on a web framework. It exports no struct with fields that may
change: values that can grow are built by functions with sealed options.

**Symbology values.**

- `Type1D` is an integer type with one constant per symbology (`C39`, `C39Plus`, `C39E`, `C39EPlus`,
  `C93`, `S25`, `S25Plus`, `I25`, `I25Plus`, `C128`, `C128A`, `C128B`, `C128C`, `GS1128`, `EAN2`, `EAN5`,
  `EAN8`, `EAN13`, `UPCA`, `UPCE`, `MSI`, `MSIPlus`, `POSTNET`, `PLANET`, `RMS4CC`, `KIX`, `IMB`,
  `Codabar`, `Code11`, `Pharma`, `Pharma2T`). Its zero value is invalid. `String` returns the name of
  section 1.1, or an empty string for an invalid value. `ParseType1D(name string) (Type1D, error)`
  applies section 1.1.
- `Type2D` is a sealed interface. Its three implementations are unexported. Values are built by
  functions, each of which returns `ErrInvalidOption` for a parameter that section 1.2 rejects, so a
  `Type2D` value that exists is valid:
  - `QR(opts ...QROption) (Type2D, error)`, with `QRErrorCorrection(level QRLevel) QROption` and the
    constants `QRLow` (the default), `QRMedium`, `QRQuartile`, `QRHigh`;
  - `DataMatrix() Type2D`;
  - `PDF417(opts ...PDF417Option) (Type2D, error)`, with `AspectRatio(ratio float64) PDF417Option`,
    `PDF417ErrorCorrection(level PDF417ECLevel) PDF417Option` (constants `PDF417Auto`, the default, and
    `PDF417EC0` to `PDF417EC8`), and
    `Macro(total, index, fileID int, fields ...MacroField) PDF417Option` with `FileName(string)`,
    `SegmentCount(int)`, `TimeStamp(int64)`, `Sender(string)`, `Addressee(string)`,
    `FileSize(int64)` and `Checksum(int)` as the kinds of `MacroField`. Each kind may be given once.
  - `QROption`, `PDF417Option` and `MacroField` are sealed interfaces: only the package's functions
    return values of them.
  - Every `Type2D` value has `String() string`, the specification of section 1.2.
    `ParseType2D(spec string) (Type2D, error)` applies section 1.2.
- Encoding accepts only values that the package's own constructors and `ParseType2D` return. A nil
  interface value, a pointer to an implementation, or a type of another package that satisfies the
  interface is `ErrUnsupportedType`.

**Generators.** `Generator1D` and `Generator2D` are immutable values that are safe for concurrent use;
their zero values behave like `New1D()` and `New2D()`. `New1D(opts ...Option1D) (Generator1D, error)`,
`(Generator1D).With(opts ...Option1D) (Generator1D, error)`, and the same for `Generator2D` with
`Option2D`. `Option1D` and `Option2D` are sealed interfaces; `Option` satisfies both. `Format` has the
constants `SVGFormat` (the zero value), `HTMLFormat`, `PNGFormat` and `JPEGFormat`; `ContentType`
returns `image/svg+xml`, `text/html; charset=utf-8`, `image/png`, `image/jpeg`, or an empty string.

**Encoding.** `(Generator1D).Encode(code string, typ Type1D) (Bars, error)` and
`(Generator2D).Encode(code string, typ Type2D) (Matrix, error)`.

**Rendering.**

- `Generate(code, typ, format) ([]byte, error)` encodes and renders.
- `Render(b Bars, format) ([]byte, error)` and `Render(m Matrix, format) ([]byte, error)` render an
  encoded symbol with the generator's settings. The zero `Bars` or `Matrix` is `ErrInvalidCode`.
- `SVG`, `HTML`, `PNG` and (linear only) `JPEG` are shorthands for `Generate`.
- `Base64(code, typ, format) (string, error)` returns the base64 of PNG or JPEG without a prefix, as
  the PHP PNG and JPEG methods do.
- `DataURI(code, typ, format) (string, error)` returns `data:` followed by the content type,
  `;base64,` and the base64 of any format.
- `WriteTo(w io.Writer, code, typ, format) error` writes the output of `Generate`.
- `Save(path string, code, typ, format) error` writes atomically (a temporary file in the target
  directory, renamed over the target, mode 0644). It writes the path exactly as given, creates no
  directory, and returns the file error on failure.
- `Bars`: `Code()`, `Width()`, `Rows()`, `Len()`, `Element(i int) Element` (panics when `i` is out of
  range, as a slice index does) and `All() iter.Seq[Element]`. `Element` has the fields `X`, `Width`,
  `Y`, `Height` (int), `Dark` (bool) and `Guard` (bool). Its shape is final: a field is never added,
  removed or renamed.
- `Matrix`: `Type()`, `Width()`, `Height()` and `At(x, y int) bool` (false outside the symbol).

**Evolution policy.** `Bars`, `Matrix`, both generators and the option interfaces must not be compared
with `==` or used as map keys, because fields may be added to them. `Element`, `Type1D`, `QRLevel`,
`PDF417ECLevel`, `Format` and `Stored` (section 8) are comparable and have their final shape.
`Type2D` values are compared through `String()`.

## 8. Package `laravelbarcode`

The subpackage integrates with `go.laravel.com` v0.2.0 and follows `laravel-go-qrcode`'s `laravelqr`.

**Package and options.**

- `Package` implements `laravel.Package`. Its zero value has default generators and no store.
- `New(opts ...Option) (Package, error)`. The sealed options are `Linear(opts ...barcode.Option1D)`
  (application-wide defaults for linear symbols), `Matrix(opts ...barcode.Option2D)` (for matrix
  symbols), `StoreDir(dir string)` (the directory must exist and be a directory, else
  `ErrInvalidOption`) and `StoreURL(base string)`.
- `StoreURL` takes an absolute `http://` or `https://` URL without query or fragment, or a path that
  starts with a single `/` (not `//`), without query or fragment. Anything else is `ErrInvalidOption`.
- `Register(app *laravel.Registrar) error` registers the package as a service (`app.Services`) and the
  view functions, and nothing else; it opens no file and keeps no state, so it gives the same
  registrations every time it is called. Laravel calls it with a new `Registrar` more than once (for
  example once when migrations are collected and once when the application is built); that must work.
  Listing the package twice in the application's options registers it twice on one `Registrar`, which
  Laravel rejects: the application lists it once.

**Generators and responses.**

- `From1D(ctx context.Context) barcode.Generator1D` and `From2D(ctx context.Context) barcode.Generator2D`
  return the generators of the package installed on the application in `ctx`. Like
  `laravel.ServicesOf`, they panic when `ctx` carries no application or the package is not installed.
- `Response1D(ctx context.Context, code string, typ barcode.Type1D, format barcode.Format,
  opts ...barcode.Option1D) (*web.Response, error)` and
  `Response2D(ctx context.Context, code string, typ barcode.Type2D, format barcode.Format,
  opts ...barcode.Option2D) (*web.Response, error)` render with the application's generator and the
  per-call options and return a response with status 200 and the format's content type.

**Storing** (the equivalent of PHP's `*Path` and `*Uri` methods). The optional custom filename is a
separate parameter, so that the variadic options stay typed.

- `Store1D(ctx context.Context, code string, typ barcode.Type1D, format barcode.Format,
  opts ...barcode.Option1D) (Stored, error)`
- `StoreAs1D(ctx context.Context, filename, code string, typ barcode.Type1D, format barcode.Format,
  opts ...barcode.Option1D) (Stored, error)`
- `Store2D(ctx context.Context, code string, typ barcode.Type2D, format barcode.Format,
  opts ...barcode.Option2D) (Stored, error)`
- `StoreAs2D(ctx context.Context, filename, code string, typ barcode.Type2D, format barcode.Format,
  opts ...barcode.Option2D) (Stored, error)`
- `ErrNoStore` is returned when no store directory is configured.

Rules:

- Formats: PNG and JPEG for linear symbols, PNG for matrix symbols; any other format is
  `ErrUnsupportedFormat`.
- **Filename:** Default to the Laravel slug of the code for 1D or the code immediately followed
  by the full type string for 2D. Use Laravel’s lowercase, transliteration and punctuation
  conventions with `-` as the separator. For a custom name, treat both slash styles as separators,
  keep the basename and strip one trailing `.png`, `.jpg` or `.jpeg` case-insensitively. An empty
  custom name after stripping uses the default slug. Preserve safe custom stems and append the
  output format’s extension (`.png` or `.jpg`). Reject an unsafe or unusable resulting name,
  including an empty default slug, a dot segment, or a name with control characters. Shared slugs
  and basenames intentionally address the same file.
- **Writing:** Confine all writes to the configured store directory. Generate the same bytes as
  the in-memory renderer for the same symbol and options. Atomically replace the target file with
  the complete result. Return a file error if the operation fails.
- **Public location:** Join the configured public path or URL prefix and the filename, with one
  forward slash between them. Encode the filename as one URL path segment for a URI. For example,
  the fixture store has public path `/barcodes` and public URL `https://example.test/barcodes`.
- `Stored` has the fields `Name` (the file name with extension), `Path` (the absolute filesystem
  path) and `URI` (the public location derived from `StoreURL`, or empty when unset).
- The store directory is opened as an `os.Root` for the duration of each store call and closed on
  return; no path can leave it.

**View functions**, registered for templates through `app.ViewFuncs`:

- `barcode1D(code, typ string, opts ...barcode.Option1D) (template.HTML, error)` and
  `barcode2D(code, typ string, opts ...barcode.Option2D) (template.HTML, error)` render inline SVG;
- `barcode1DHTML` and `barcode2DHTML` render HTML;
- `barcode1DSrc` and `barcode2DSrc` render a PNG data URI (`template.URL`).

The symbology is parsed with `ParseType1D` or `ParseType2D`. The options are applied first; the inline
SVG functions then force inline output, so a caller's `InlineSVG(false)` cannot place an XML
declaration inside a page. Only markup and data URIs produced by the package are marked safe.

## 9. Deliberate differences from PHP

Each numbered item is a deliberate difference. Each must be recorded in `parity.toml` as a `diverged` row (or as
part of such a row), listed in the README's "Differences from PHP", and covered by a test when the
ability is implemented.

1. **Codabar start and stop.** PHP always adds `A` at both ends, so input that already carries
   start and stop characters gets duplicates (`A1234B` becomes `AA1234BA`). The port uses the caller's
   characters and rejects interior delimiters, as described in [ADR 0001](decisions/0001-keep-data-the-caller-can-read.md).
2. **Case in Code 39 Full ASCII and Code 93.** PHP uppercases the input, so `a` and `A` encode
   identically although both symbologies can carry lowercase. The port keeps the case.
3. **Vertical tab.** PHP cannot encode `0x0B` in Code 39 Full ASCII and Code 93. The port encodes it
   as the standards define.
4. **Strict input validation** where PHP warns, crashes, hangs or silently changes data:
   - longer input for `EAN2`, `EAN5`, `EAN8`, `EAN13`, `UPCA` and `UPCE` is rejected (PHP cuts it);
   - empty input is rejected where section 1.3 says so, including for `S25`, `S25+`, `I25` and
     `I25+` (PHP derives a symbol from it);
   - letters in `POSTNET`, `PLANET` and `IMB`, and punctuation in `RMS4CC` and `KIX`, are rejected;
   - `PHARMA` and `PHARMA2T` enforce the range of the standard (PHP has none; `PHARMA2T` never
     returns for 0, empty or non-numeric input);
   - `GS1-128` input must be well formed with non-empty values and printable ASCII values (PHP drops
     empty elements and stray text, and hangs on bytes it cannot encode).
5. **Matrix parameters.** The level of `QRCODE` is case-insensitive and an unknown level is an error;
   the aspect ratio and error correction level of `PDF417` and all Macro fields are validated, and the
   file ID of a macro is a number from 0 to 899 (PHP coerces values silently and takes any text as
   the file ID).
6. **Matrix symbols.** Version, mask, compaction and dimensions are the port's choice. The PHP output
   of a QR symbol changes from run to run. Both ports accept the literal QR payload bytes `0x5C 0x30`,
   which PHP rejects.
7. **Macro PDF417** follows the standard's control block (section 3), which standard decoders read
   back; PHP's control block carries the file ID in text compaction, which decoders misread.
8. **Negative padding** is `ErrInvalidOption`; PHP clamps it to 0.
9. **Colours and text are escaped**; PHP writes both unescaped into SVG and HTML.
10. **Sizes, logos and parameter strings are bounded** (section 5.7); PHP has no limits.
11. **A text band that does not fit** is `ErrInvalidOption`; PHP emits negative bar heights or
    digits that overlap bars.
12. **Logos** come from memory, never from a path or URL; a logo that cannot be used is an error (PHP
    ignores it); a logo that would not fit is scaled down.
13. **Stored files** use the directory confinement and atomic writes of section 8. Safe filenames
    and public locations follow PHP. Stored matrix PNGs use exact module bounds. PHP’s file variant
    overdraws one pixel on each module’s far edges.
14. **Errors** are typed. The check-digit error always names both digits; PHP's message omits a digit
    that is 0 and swaps the two digits.
15. **Generators are immutable values**; PHP keeps padding, logo and store path as mutable state of a
    shared instance.
16. **Laravel for Go** configuration is programmatic (`laravelbarcode.New`); PHP publishes a config
    file with one key.

17. **Code 128 automatic mode (ADR 0001).** When one Shift would cover only the first byte of a
    run that needs another subset, use the latch rule in section 2. For cases marked with this verdict,
    verify the rendered symbol with an independent decoder and compare the payload bytes with the input.
    The PHP bars remain in the fixture as evidence and are not the port’s expected bars.

These cases have no language-specific verdicts.

### 9.1 Shared fixture verdicts

These verdicts are requirements for both ports. An invalid payload maps to Go’s
`ErrInvalidCode`, and an invalid option maps to Go’s `ErrInvalidOption`. Rust exposes
the corresponding typed errors. For stored files, the verdict gives the basename or
public URI and any raster requirement. The oracle’s `expected` values record PHP’s
observable output.

| Case | Port verdict | Reason |
| --- | --- | --- |
| `c128-auto-svg-two-controls` | Independently decode to `41 42 03 04 04 42` | PHP uses one SHIFT for three controls and decodes to `41 42 03 64 64 42`. The ports latch to A. |
| `s25-svg-guards-only` | Reject invalid payload | Empty input carries no digits. PHP emits only the 15-module guard pattern. |
| `s25-plus-svg-empty` | Reject invalid payload | A check digit cannot supply the missing payload. PHP encodes `00`. |
| `i25-svg-guards-only` | Reject invalid payload | Empty input carries no digits. PHP emits only the 9-module guard pattern. |
| `i25-plus-svg-empty` | Reject invalid payload | A check digit cannot supply the missing payload. PHP encodes `00`. |
| `ean2-svg-overlong-parity` | Reject invalid payload | EAN-2 allows at most 2 digits. PHP draws the first two but uses the whole input for parity. |
| `ean8-svg-longer-keeps-first-8` | Reject invalid payload | EAN-8 allows at most 8 digits including the check digit. PHP drops the suffix. |
| `ean13-svg-longer-keeps-first-13` | Reject invalid payload | EAN-13 allows at most 13 digits including the check digit. PHP drops the suffix. |
| `upca-svg-longer-keeps-first-12` | Reject invalid payload | UPC-A allows at most 12 digits including the check digit. PHP drops the suffix. |
| `upce-svg-long-rightmost-6` | Reject invalid payload | UPC-E accepts at most 6 data digits. PHP drops the prefix. |
| `upca-jpg-showcode-non-retail` | Match the 190 × 44 JPEG layout with one centred label | PHP’s JPEG convention keeps the full supplied code in a single text band without retail margins. |
| `c39-svg-negative-padding` | Reject invalid option | A negative margin is invalid. PHP silently clamps it to zero. |
| `pdf417-macro-svg-segment-0` | Encode file ID `001`, segment 0 of 2 and all seven supplied optional fields | One direct file-ID codeword preserves the ID across decoders. This segment has no final marker. |
| `pdf417-macro-svg-final-segment` | Encode file ID `001`, segment index 1 and the final marker | The last index requires the final marker. No optional segment count was supplied. |
| `pdf417-macro-svg-comma-escape-0xff` | Reject invalid option | The unescaped file ID `01,02` is nonnumeric. A comma in the optional filename is valid. |
| `file-1d-png-path-default-slug` | Store as `sku-1042.png` | The lowercase slug matches PHP and stays inside the store. |
| `file-1d-png-path-custom-sanitized` | Store as `label-42.png` | Discarding the directory segments confines the write and preserves the safe basename. |
| `file-1d-jpg-path-custom-jpeg-ext` | Store as `card-9.jpg` | Backslash is a directory separator for this input and JPEG supplies the final extension. |
| `file-1d-png-uri` | Return `https://example.test/barcodes/uri-1d-1.png` | The configured public prefix and PHP-compatible slug give the same URL. |
| `file-1d-jpg-uri` | Return `https://example.test/barcodes/uri-1d-2.jpg` | The configured public prefix and PHP-compatible slug give the same URL. |
| `file-2d-png-path-default-slug` | Store as `httpsexampletestitem7qrcode.png` with exact module bounds | PHP slugs the concatenated code and type. The stored raster uses the in-memory renderer. |
| `file-2d-png-path-custom-filename` | Store as `item-7.png` with exact module bounds | The safe custom basename matches PHP. The stored raster uses the in-memory renderer. |
| `file-2d-png-uri` | Return `https://example.test/barcodes/dm-uri-1datamatrix.png` with exact module bounds in the file | The PHP slug and public URL are safe. The stored raster uses the in-memory renderer. |
| `file-2d-png-path-same-symbol-in-memory` | Store as `dm-sample-12345datamatrix.png` with exact module bounds | The PHP basename is safe. Drawing exactly each module preserves the quiet zone. |
| `err-wrong-check-digit-nonzero` | Return a typed mismatch with expected 7 and supplied 1 | Separate fields put the computed and supplied digits in their correct roles. |
| `err-wrong-check-digit-zero` | Return a typed mismatch with expected 7 and supplied 0 | Zero is a supplied digit and must be reported. |
| `err-qr-literal-backslash-zero` | Encode and recover bytes `0x5C 0x30` | Backslash and zero belong to the payload. PHP rejects the pair. |

## 10. Verification contract

The fixtures are owned by `bowerbird-si/laravel-rust-barcode`. This repository takes them with
`scripts/kit parity sync` into `testdata/conformance/`; the ability ids in `parity.toml` are the
owner's. Until a fixture set is synced, no parity claim is made.

**Fixture fields.** `testdata/conformance/manifest.json` records the provenance and the case count.
`testdata/conformance/cases/<group>.json` holds the cases. A case has `id`, `ability`, `surface`
(`1d` or `2d`), `method`, `input` (`code`, `type`, `w`, `h`, `color`, `showCode`, `bgcolor`,
`filename`, and for QR codes a `seed` that the port ignores), `expected`, and sometimes `notes`.
`expected` always records PHP's result. Section 9 and the case notes give the shared port verdict. The four cases in
`1d_deliberate_differences.json` must fail with `ErrInvalidCode`. For the marked Code 128 case,
an independent decoder must recover the original bytes from the port’s rendered bars.
For shared behaviour, the values a test compares are:

| Field | Meaning | Rule for Go output |
| --- | --- | --- |
| `output` | the SVG or HTML text | byte for byte |
| `width`, `height` | raster size | exact |
| `transparent` | whether the PNG has a transparent colour | exact |
| `background_rgba`, `bar_rgba` | colours | exact for PNG; within 24 per channel for JPEG |
| `bar_bbox` | `[left, top, right, bottom]` of the bar-coloured pixels | exact for PNG and within 1 pixel for JPEG when label glyphs do not affect the whole-image bounds |
| `scanlines` | rows `top`, `mid` and `low`, each with its `y` and its runs of bar or clear pixels with their widths | every run exact for PNG; for JPEG the colour is sampled at the centre of each run, within 24 per channel |
| `bar_pixel_count`, `clear_pixel_count` | pixels of the bar colour and of the clear colour | exact for PNG, outside the text band |
| `hri_band` | `[first row, last row]` of the text band, or absent | compare the recorded band against the Go vertical layout. The fixtures do not record per-label PHP glyph bounds. Go tests check the expected label groups, positions and exact bounds using the configured Go bitmap font |
| `grid` | `cols`, `rows` and `rows_hex`: the PHP symbol's module grid, each row bit-packed from the leftmost column, most significant bit first, zero-padded to a byte | see matrix symbols |
| `path`, `image`, `uri` | the file a `*Path` or `*Uri` method wrote | see stored files |
| `error_class`, `error_message` | the exception PHP raised | see errors |
| `logo_box` | `left`, `top` and `width` of the white box, and the colours at its centre, in its margin and outside it | position and size exact; colours as for `background_rgba` |

**Case ids.** Every conformance test is a subtest named with the fixture case id, so a failure names
the case.

**SVG and HTML.** For every fixture case whose input section 9 does not list as different, the Go
output must equal `output` byte for byte. For cases that section 9 lists, the test asserts the
documented behaviour: an error, or the different output.

**Errors.** Apply section 9 and ADR 0001 before mapping PHP exceptions. For the vertical-tab cases,
PHP raises an exception and the port must encode and decode the original bytes.
A parity case with the error class `Milon\Barcode\InvalidBarcodeException` whose message starts
with `Unsupported barcode type:` must fail in Go with `ErrUnsupportedType`; any other
`InvalidBarcodeException` with `ErrInvalidCode`, or with `ErrInvalidOption` when it concerns a matrix
parameter; the class `Milon\Barcode\WrongCheckDigitException` with a `*CheckDigitError`. Where PHP
accepts, warns or crashes and section 9 says that Go rejects, the test asserts Go's error.

**Stored files.** Compare `Stored.Name` with the basename of the PHP path or URI and
its public location with the fixture URI when supplied. Check that `Stored.Path` resolves that
name inside the configured directory. Compare bytes with the in-memory renderer for the same
encoded symbol and options. Verify decoded raster facts where shared, and check exact module
bounds for the stored matrix PNGs.

**Linear symbols: decode parity.** A Go symbol is rasterised and read back with an independent
decoder. The decoders are `github.com/makiuchi-d/gozxing` v0.1.1 (MIT; a port of Apache-2.0 ZXing) and,
for PDF417, `github.com/ericlevine/zxinggo` v0.1.0 (Apache-2.0). Both are test-only dependencies;
their licence notices go into `NOTICE` when they are added. The text a reader must return for a symbol
of each symbology:

| Symbology | Reader of gozxing | Expected text |
| --- | --- | --- |
| `C39` | `NewCode39Reader()` | the uppercased data |
| `C39+` | `NewCode39ReaderWithFlags(true, false)` | the uppercased data; the check character is validated and removed |
| `C39E`, `C39E+` | `NewCode39ReaderWithFlags(true, true)` for `C39E+`, `NewCode39ReaderWithFlags(false, true)` for `C39E` | the caller's data, decoded from the Full ASCII sequences |
| `C93` | `NewCode93Reader()` | the caller's data; both check characters are validated and removed |
| `I25`, `I25+` | `NewITFReader()` | the zero-padded digits, plus the check digit for `I25+` |
| `C128`, `C128A`, `C128B`, `C128C` | `NewCode128Reader()` | the data without FNC characters; for `C128C` the digits |
| `GS1-128` | `NewCode128Reader()` with the hint `ASSUME_GS1` | `]C1`, then the element string without parentheses, with the byte `0x1D` after every variable-length element that is not the last |
| `CODABAR` | `NewCodaBarReader()` | the data between the start and the stop characters |
| `EAN13`, `UPCA`, `EAN8`, `UPCE` | `NewEAN13Reader()`, `NewUPCAReader()`, `NewEAN8Reader()`, `NewUPCEReader()` | 13 digits (UPC-A read as EAN-13) or 12, 8, and 8 digits, each with the check digit |
| `S25`, `S25+`, `MSI`, `MSI+`, `POSTNET`, `PLANET`, `RMS4CC`, `KIX`, `IMB`, `CODE11`, `PHARMA`, `PHARMA2T`, `EAN2`, `EAN5` | none exists | see below |

Neither library reads the symbologies of the last row. For them the independent check is a reader
written in the test files from the public rule of the symbology, which shares no table with the
encoder and reads the bars of the Go symbol back to the caller's data: the check digits must be
recomputed and must match, and a Pharmacode symbol must sum back to its value.

**Matrix symbols: renderer parity**, always required. Given the reference grid of the fixture (the
recorded module grid of the PHP symbol), the Go renderer must reproduce the fixture's SVG and HTML
bytes. Tests build the reference matrix with a constructor that exists only in the test build of
package `barcode` (a function declared in a `_test.go` file of the package, which is not public API).
Go's own encoded symbol is compared with the recorded output byte for byte only when its grid equals
the reference grid.

**Matrix symbols: decode parity**, always required. An independent decoder must recover exactly the
input bytes:

- QR codes are read with gozxing's `qrcode.NewQRCodeReader()`; the
  decoded text is checked for every input under the signalled ECI. When byte mode is used, the raw
  byte segments must also equal the input. Invalid UTF-8 and input containing control bytes always
  use byte mode and get both checks.
- Data Matrix symbols are read with gozxing v0.1.1's `datamatrix.NewDataMatrixReader()`. ASCII is
  compared through the reader's text. The reader detects codeword 241 but does not consume its ECI
  assignment. For non-ASCII symbols, compare the corrected codewords for ECI assignment 26 or 3
  and compare the byte-segment metadata with the original input bytes.
- PDF417 symbols are read with zxinggo's `pdf417.NewPDF417Reader()`, whose text is compared with the
  input.

**Macro PDF417.** The PDF417 metadata of the decoder must report the segment index, the file ID
(3 digits, zero-filled) and every optional field that was requested. The segment count is present
only when supplied and equals the total. `LastSegment` is true exactly when the index is total minus 1. The tests cover a final
segment with optional fields and a non-final segment.

**Differences.** Every item of section 9 has a test that shows the port's behaviour, once the ability
is implemented.

## 11. Public specifications and references

ISO and IEC standards are paid; the implementer may instead work from public descriptions of the same
content and from permissively licensed implementations (section 0.1). In all cases the fixtures verify
the result.

- Code 39 and Full ASCII Code 39: ISO/IEC 16388; ANSI MH10.8M-1983.
- Code 93: ANSI/AIM BC5-1995 USS Code 93.
- Code 128: ISO/IEC 15417. GS1-128: GS1 General Specifications (the GS1-128 barcode; section 3 for the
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
- Permissively licensed implementations to read, use or copy under section 0.1:
  `github.com/boombuler/barcode` v1.1.1 (MIT: Code 39, Code 93, Code 128, EAN, Codabar, Interleaved
  2 of 5, Data Matrix, PDF417, QR Code), `github.com/krobertson/go-qr` (MIT; QR Code, as used by
  `laravel-go-qrcode`), ZXing (Apache-2.0), Zint (BSD-3-Clause; its Pharmacode encoders follow the
  Laetus specification).
- Bitmap font for human-readable text: `golang.org/x/image/font/basicfont` (BSD-3-Clause; 7 by 13
  pixels).

## 12. Provenance and handover log

- **2026-12-05 — Spec writer:** Reconciled the 26 shared case verdicts with the Rust specification
  and synced the fixture notes from the Rust owner.

- **2026-12-04, spec writer (session 1, Go, GIN-3170).** Read the published documentation of
  `milon/barcode` v13.6.0 and ran the package to observe its public output (SVG, HTML, PNG and JPEG
  output, dimensions, bar runs, decoded bar patterns, error messages). Read parts of the PHP source
  and tests, as the spec writer is allowed to; no code, table or identifier of the upstream is in
  this repository. Wrote this specification and `design/gs1-ai-registry.md`; the decision record
  `design/decisions/0001-keep-data-the-caller-can-read.md` was accepted by the OSS Orchestrator. The
  Go API design was reviewed with `claude-opus-5-5`; the specification was reviewed twice with Codex
  `gpt-6.2-sol` and corrected after each review.
- **2026-12-04 — Spec writer follow-up:** Measured the 2-of-5 runs from public PHP SVG output and pinned them in the shared fixtures.
  Synced the Rust owner's fixture set with `scripts/kit parity sync`.
- **2026-12-04, implementer (session 2, Go, GIN-3170, started).** Working from this specification,
  its decision record and the synced fixture outputs. This session has never read the PHP source,
  its tests or its bundled libraries.

- **Go implementation.** Implemented from this specification, recorded fixture outputs and the
  public barcode standards. No PHP source, tests or bundled libraries were consulted. Third-party
  implementations used for tables or matrix encoding are recorded in NOTICE.
