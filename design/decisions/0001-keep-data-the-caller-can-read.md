# 0001: keep data the caller can read

- **Status:** accepted. The OSS Orchestrator accepted the decision on 4 December 2026 on the maintainer's behalf; the release reviewer confirms it at the release audit. Both ports of the package, Rust and Go, follow it.
- **Context:** `design/SPEC.md` sections 1.3, 2 and 9.

## Context

Three encoders of the PHP package change the caller's data silently:

- Codabar always adds `A` at both ends. A caller who follows the common convention of passing the
  start and stop characters (`A1234B`) gets a symbol with duplicates, which a scanner that transmits
  start and stop reads back as `AA1234BB`.
- Code 39 Full ASCII and Code 93 uppercase the input first. `abc` and `ABC` produce the same symbol,
  although both symbologies can carry lowercase.
- Code 39 Full ASCII and Code 93 cannot encode the vertical tab.

The package aims to reproduce the PHP output byte for byte. Each of these behaviours is therefore a
parity loss on a defined class of inputs.

## Decision

The port keeps the caller's data readable:

- Codabar uses start and stop characters that the caller supplies and adds `A` only where they are
  missing.
- Code 39 Full ASCII encodes lowercase with the `+` shift, and Code 93 uses its lowercase symbols.
- The vertical tab is encoded as the standards define it.

For inputs that the PHP package does not alter (upper-case data, Codabar without start and stop
characters, no vertical tab) the output stays byte-identical. The differences are listed in
`design/SPEC.md` section 9, in `parity.toml` and in the README, and each has a test.

## Consequences

- Fixture cases with lowercase input in `C39E` and `C39E+`, lowercase input in `C93`, the vertical
  tab, or Codabar input with start and stop characters show the PHP output; the Go tests assert the
  documented difference for them, not byte equality.
- The abilities `1d.c39e`, `1d.c39e_plus`, `1d.c93` and `1d.codabar` are recorded as `diverged` with
  this decision as the reason, although their output is identical to PHP for every other input.
- Code 39 without Full ASCII keeps uppercasing its input, as PHP does: that symbology has no lowercase
  characters and its documentation announces the restriction.
