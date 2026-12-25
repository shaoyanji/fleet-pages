# fleet-pages


**One static index of every fleet project: docs, demo, banner, readiness.**

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
[![CI](https://github.com/shaoyanji/fleet-pages/actions/workflows/ci.yml/badge.svg)](https://github.com/shaoyanji/fleet-pages/actions/workflows/ci.yml)
[![Pages](https://github.com/shaoyanji/fleet-pages/actions/workflows/pages.yml/badge.svg)](https://github.com/shaoyanji/fleet-pages/actions/workflows/pages.yml)
[![demo](https://img.shields.io/badge/demo-GitHub%20Pages-58a6ff)](https://shaoyanji.github.io/fleet-pages/)
[![spec](https://img.shields.io/badge/spec-SPEC.md-blue)](SPEC.md)

Portal generator and readiness checker for the fleet's project repos and Pages demos

## Quick start

```bash
go build -o fleet-pages .
./fleet-pages check --registry projects.json [--local-root DIR] [--json]
./fleet-pages build --registry projects.json --out site/ [--local-root DIR]
./fleet-pages explain
```

`--local-root DIR` points at a directory holding `<name>/` checkouts. Projects
without a checkout are `unchecked` (kan); the tool makes no network requests.
`build` writes `site/index.html` (inline CSS, no external requests) and
`site/projects.json` (the check report), and copies present banners to
`site/assets/<name>/`. Exit codes: 0 no required item missing, 1 a checked
project is missing a required item, 2 usage or registry error.

Required items: `README.md`, non-empty `docs/`, `site/index.html`,
`.github/workflows/ci.yml`, `.github/workflows/pages.yml`, `LICENSE`, `SPEC.md`.
The registry banner is advisory. Status maps to tags: ready is li, missing is
xun, unchecked is kan; the summary uses the fan-in winner.

Run the tests with `go vet ./... && go test ./... -count=1`.

See [`docs/`](docs/) for endpoints and architecture, [`SPEC.md`](SPEC.md) for the
reviewed build spec, and the [live demo](https://shaoyanji.github.io/fleet-pages/).

## Bagua epistemics

Every record/report this project emits can carry the canonical tag
`[bagua:<trigram>:<bits>:<code>:<meaning>:<act>]` and JSON `bagua` object.
The oracle byte follows nixconfig `flake/bagua.nix`:
`byte = code + evidence_rank*8 + pareto_parity*64 + holds*128`.
See [`docs/TAGS.md`](docs/TAGS.md) or `bagua-grep legend` in the fleet.

| Glyph | Name | Bits | Meaning | Act |
| --- | --- | --- | --- | --- |
| ☰ | qian | 111 | full-triad-oracle | synthesize |
| ☱ | dui | 110 | structural-policy | validate |
| ☲ | li | 101 | evidenced-policy | ground |
| ☳ | zhen | 100 | policy-boundary | act |
| ☴ | xun | 011 | typed-claim | tension |
| ☵ | kan | 010 | ontology-only | uncertainty |
| ☶ | gen | 001 | epistemic-only | halt |
| ☷ | kun | 000 | ungrounded-prose | eof |

## License

MIT
