# 0001: keep data the caller can read

- **Status:** accepted. The OSS Orchestrator accepted the decision on 4 December 2026 on the maintainer's behalf; the release reviewer confirms it at the release audit. Both ports of the package, Rust and Go, follow it.
- **Context:** `design/SPEC.md` sections 1.3, 2 and 9.

## Context

Three encoders of the PHP package change the caller's data silently:

- Codabar always adds `A` at both ends. A caller who follows the common convention of passing the
  start and stop characters (`A1234B`) gets a symbol with duplicates (`AA1234BA`); a decoder stops at
  the first `A`–`D` after the start character, so it returns no data or an error for that symbol.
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
characters, no vertical tab) the bars are the same as those of the PHP package. The differences are
specified in `design/SPEC.md` section 9 and listed in the README; they are recorded in `parity.toml`
and each gets a test when the ability is implemented.

## Consequences

- Fixture cases with lowercase input in `C39E` and `C39E+`, lowercase input in `C93`, the vertical
  tab, or Codabar input with start and stop characters show the PHP output; the tests of each port
  assert the documented difference for them, not byte equality.
- The abilities `1d.c39e`, `1d.c39e_plus`, `1d.c93` and `1d.codabar` are to be recorded as `diverged`
  with this decision as the reason, although their output is otherwise identical to PHP.
- Code 39 without Full ASCII keeps uppercasing its input, as PHP does: that symbology has no lowercase
  characters and its documentation announces the restriction.
