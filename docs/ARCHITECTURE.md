# Architecture

`fleet-pages` is a pure offline renderer: registry JSON + local checkouts in,
one HTML file out. The HTML uses inline CSS and system fonts only; banners are
copied into `site/assets/` when present. GitHub Pages workflow deploys `site/`.
