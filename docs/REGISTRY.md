# Registry

`projects.json` lists the Kiro-built fleet projects. Each entry names the repo,
description, Pages URL, optional banner and tags. Readiness is measured from
the local checkout when `--local-root` is supplied; otherwise reported as
`unchecked` under `[bagua:kan:010:2:ontology-only:uncertainty]`.

## Format

    {"projects":[{"name":"bagua-grep","repo":"shaoyanji/bagua-grep",
      "description":"...","pages_url":"https://shaoyanji.github.io/bagua-grep/",
      "banner":"assets/banner.png","tags":["go","bagua"]}]}

Validation (exit 2 on failure, all problems listed): at least one project;
`name` is required, unique, and a plain identifier (no path separators or `..`);
`repo` is `owner/name`; `pages_url`, when set, starts with `http://` or
`https://`; `banner`, when set, is a relative path without `..`; tags are
non-empty strings.

## Readiness

Required: `README.md`, non-empty `docs/`, `site/index.html`,
`.github/workflows/ci.yml`, `.github/workflows/pages.yml`, `LICENSE`, `SPEC.md`.
A missing banner file is advisory only.

| Status | Tag |
| --- | --- |
| ready | `[bagua:li:101:5:evidenced-policy:ground]` |
| missing | `[bagua:xun:011:3:typed-claim:tension]` |
| unchecked | `[bagua:kan:010:2:ontology-only:uncertainty]` |

The summary tag is the fan-in winner (gen > xun > kan > dui > zhen > li > qian > kun).
