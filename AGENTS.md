# laravel-go-barcode

Generate 1D and 2D barcodes in SVG, HTML, PNG and JPEG for Go and Laravel for Go.

This package follows the bowerbird-si [package standards](https://github.com/bowerbird-si/package-kit/blob/7f36222967538223988e71de6553097976d93889/STANDARDS.md)
at the kit commit pinned in `kit.toml`. The skills in `.agents/skills/` teach the workflows; read the
matching one before you start:

| Task | Skill |
| --- | --- |
| Port an ability, build order, tandem ports | `port-package` |
| Conformance cases, fixtures, `parity.toml` | `php-parity` |
| A new release of milon/barcode | `track-upstream` |
| `docs/` | `package-docs` |
| The README, badges, claims | `readme` |
| Version bumps, changelog, deprecations | `versioning` |
| Releases | `release-package` |
| Review before a release | `review-port` |
| Kit upgrades | `adopt-kit` |
| Outside issues and pull requests | `triage-contributions` |
| Framework gaps | `upstream-contribution` |

## Rules

- `scripts/kit ci` passes before every pull request.
- Every public item has a doc comment naming the PHP equivalent, with an example.
- PHP is the oracle. The fixtures belong to the port named in `parity.toml` `[fixtures] source`: copy them
  with `scripts/kit parity sync`, never edit them, and keep the owner's ability ids.
- This is an independent implementation: `milon/barcode` is LGPL-3.0-licensed and this package is MIT.
  Nobody who writes code reads, copies, translates or adapts `milon/barcode`'s source or tests, and
  nothing is ported from php-src. Inputs: `design/SPEC.md`, the public specifications,
  `milon/barcode`'s documentation, the fixtures in `testdata/conformance/` (tests only), and
  third-party implementations under MIT, BSD or Apache-2.0 licences (read them, depend on them with
  the reason in the pull request, or copy under their licence with a provenance header and a notice
  in `NOTICE`). See section 0.1 of `design/SPEC.md`, "Independent implementations" in the
  `port-package` skill, and the Provenance section of the README.
- Vendored skills in `.agents/skills/` are never edited here; `kit upgrade` replaces them.
- No telemetry, no network calls the package's purpose doesn't need.
- Maintainers' commits and pull requests carry no AI attribution: no `Co-Authored-By:` trailer naming an AI
  tool and no "Generated with …" line. `.claude/settings.json` turns Claude Code's off, and `oss-check` fails
  such a commit when its Git author name is `Bowerbird SI`. Outside contributions are welcome however they
  were written. When merging one, a maintainer may remove AI attribution from a message, keeping the original
  author and every human co-author trailer.

## Layout

| Path | What |
| --- | --- |
| `*.go` | The package `barcode` |
| `docs/` | User documentation, published on oss.bowerbird.si |
| `design/` | Specs, decisions, threat model |
| `testdata/conformance/` | The shared PHP fixtures, copied from their owner |
| `parity.toml` | The coverage matrix |
| `kit.toml` | The kit pin and settings |
