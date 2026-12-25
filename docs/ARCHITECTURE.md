# Architecture

`fleet-pages` is a pure offline renderer: registry JSON + local checkouts in,
one HTML file out. The HTML uses inline CSS and system fonts only; banners are
copied into `site/assets/` when present. GitHub Pages workflow deploys `site/`.

## Files

- `main.go`: CLI (`check`, `build`, `explain`) and exit codes.
- `registry.go`: registry parsing and validation.
- `check.go`: readiness checks, summary, report types.
- `bagua.go`: trigram table, tag and JSON form, oracle byte, fan-in.
- `render.go`: HTML rendering (`html/template`, so all values are escaped) and
  the `build` step. Banners are copied to `assets/<name>/<banner path>`.
