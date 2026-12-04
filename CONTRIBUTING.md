# Contributing to laravel-go-barcode

Thank you for helping. Every kind of contribution is welcome: bug reports, reproductions, failing tests,
parity cases, docs and typo fixes, and new features. Small pull requests are fine.

The general guide is the kit's
[CONTRIBUTING.md](https://github.com/bowerbird-si/package-kit/blob/1f7f588764c914e6abf4422ffcd0aca848cf0b9d/CONTRIBUTING.md), and the rules
are the [package standards](https://github.com/bowerbird-si/package-kit/blob/1f7f588764c914e6abf4422ffcd0aca848cf0b9d/STANDARDS.md). This
page adds what is specific to this package.

## AI-assisted contributions

Pull requests written with AI coding agents are welcome, on the same bar as any other: a behaviour change
includes a test, `scripts/kit ci` passes before merge, and the pull request says what you checked and what
happened. A failing test on its own is welcome too.

## Run the checks

```sh
scripts/kit ci          # everything CI runs
scripts/kit ci --list   # the steps; run one with scripts/kit ci <step>
```

You need git, Python 3.11 or newer and Go 1.27 or newer.

## Change behaviour

This package follows milon/barcode, and PHP is the oracle. Its fixtures are shared with another
port of the same package, which owns and regenerates them (`[fixtures] source` in `parity.toml`). Propose
new cases there; take new fixtures here with `scripts/kit parity sync`.

## Don't copy milon/barcode

milon/barcode is licensed under LGPL-3.0, and this package is MIT. Never copy, translate
or adapt its code or data. Work from `design/SPEC.md`, public specifications, its documentation and its
observed output (the fixtures). See the Provenance section of the README.

Contributors do not read the PHP package's source files or its tests, not even to look something up:
the specification was written by people who read them, and the code is written by people who never
have. When `design/SPEC.md` leaves a question open, open an issue and ask the spec writers; the answer
comes back as a change to the specification or as a new fixture case. If you have read the source or
the tests by accident, say so in your pull request and stop there: the spec writer reviews what you
wrote since then.

## Commits and pull requests

Conventional Commits (`fix: …`, `feat(config): …`, `feat!: …` for a breaking change). Describe what you
changed and how you tested it. A breaking change also adds a **Breaking:** line to `CHANGELOG.md`.

If your first CI run is waiting for approval, a maintainer will review it; you don't need to resubmit. A
maintainer reviews every pull request. If you aren't sure where to start, open an issue first.
