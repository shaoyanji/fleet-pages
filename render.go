package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path"
	"path/filepath"
)

type card struct {
	Result
	RepoURL   string
	DocsURL   string
	BannerSrc string
	Glyph     string
	Tag       string
}

type page struct {
	Cards   []card
	Summary Summary
	Tag     string
	Glyph   string
}

func bannerRel(name, banner string) string {
	return path.Join("assets", name, path.Clean(banner))
}

var pageTmpl = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>fleet-pages</title>
<style>
:root{color-scheme:dark;--bg:#0d1117;--fg:#e6edf3;--dim:#8b949e;--card:#161b22;--line:#30363d;--ok:#3fb950;--bad:#f85149;--warn:#d29922;--accent:#58a6ff}
*{box-sizing:border-box}
body{margin:0;font:15px/1.55 ui-monospace,SFMono-Regular,Menlo,monospace;background:var(--bg);color:var(--fg)}
header,main,footer{max-width:1040px;margin:auto;padding:1.2rem}
header{border-bottom:1px solid var(--line)}
h1{margin:.2rem 0}
.dim{color:var(--dim)}
.cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:1rem}
.card{background:var(--card);border:1px solid var(--line);border-radius:8px;overflow:hidden}
.card img{display:block;width:100%;max-height:150px;object-fit:cover}
.card .body{padding:.9rem}
.card h2{margin:0 0 .3rem;font-size:1.1rem}
.badge{display:inline-block;border:1px solid var(--line);border-radius:999px;padding:.05rem .6rem;margin:.1rem}
.li{color:var(--ok);border-color:var(--ok)}.xun{color:var(--bad);border-color:var(--bad)}.kan{color:var(--warn);border-color:var(--warn)}
.tag{color:var(--dim);font-size:.85rem}
a{color:var(--accent)}
footer{color:var(--dim);border-top:1px solid var(--line)}
</style>
</head>
<body>
<header>
<h1>fleet-pages</h1>
<p class="dim">{{.Summary.Total}} projects: {{.Summary.Ready}} ready, {{.Summary.Missing}} missing required items, {{.Summary.Unchecked}} unchecked.</p>
<p><span class="badge {{.Summary.Bagua.Trigram}}">{{.Glyph}} {{.Summary.Bagua.Trigram}}</span> <span class="tag">{{.Tag}}</span></p>
</header>
<main>
<div class="cards">
{{range .Cards}}<article class="card" id="{{.Name}}">
{{if .BannerSrc}}<img src="{{.BannerSrc}}" alt="{{.Name}} banner" loading="lazy">{{end}}
<div class="body">
<h2>{{.Name}}</h2>
<p>{{.Description}}</p>
<p><span class="badge {{.Bagua.Trigram}}">{{.Glyph}} {{.Bagua.Trigram}}: {{.Status}}</span></p>
{{if .Missing}}<p class="dim">missing: {{range $i, $m := .Missing}}{{if $i}}, {{end}}{{$m}}{{end}}</p>{{end}}
{{if .Advisory}}<p class="dim">advisory: {{range $i, $m := .Advisory}}{{if $i}}, {{end}}{{$m}}{{end}}</p>{{end}}
{{if .Tags}}<p>{{range .Tags}}<span class="badge">{{.}}</span>{{end}}</p>{{end}}
<p><a href="{{.RepoURL}}">repo</a> · <a href="{{.DocsURL}}">docs</a>{{if .PagesURL}} · <a href="{{.PagesURL}}">demo</a>{{end}}</p>
<p class="tag">{{.Tag}}</p>
</div>
</article>
{{end}}</div>
</main>
<footer>Generated offline by fleet-pages. No external requests.</footer>
</body>
</html>
`))

// RenderHTML renders the portal page. bannerOK reports, per project name,
// whether a banner file was copied and can be referenced.
func RenderHTML(rep Report, bannerOK map[string]bool) ([]byte, error) {
	pg := page{Summary: rep.Summary, Tag: rep.Summary.Bagua.Tag(), Glyph: rep.Summary.Bagua.Glyph()}
	for _, r := range rep.Projects {
		c := card{
			Result:  r,
			RepoURL: "https://github.com/" + r.Repo,
			DocsURL: "https://github.com/" + r.Repo + "/tree/main/docs",
			Glyph:   r.Bagua.Glyph(),
			Tag:     r.Bagua.Tag(),
		}
		if bannerOK[r.Name] {
			c.BannerSrc = bannerRel(r.Name, r.Banner)
		}
		pg.Cards = append(pg.Cards, c)
	}
	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, pg); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Build writes out/index.html, out/projects.json and copies present banners.
func Build(rep Report, localRoot, out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	ok := map[string]bool{}
	if localRoot != "" {
		for _, r := range rep.Projects {
			if r.Banner == "" {
				continue
			}
			src := filepath.Join(localRoot, r.Name, filepath.FromSlash(r.Banner))
			if !isFile(src) {
				continue
			}
			if err := copyFile(src, filepath.Join(out, filepath.FromSlash(bannerRel(r.Name, r.Banner)))); err != nil {
				return fmt.Errorf("copy banner for %s: %w", r.Name, err)
			}
			ok[r.Name] = true
		}
	}
	html, err := RenderHTML(rep, ok)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "index.html"), html, 0o644); err != nil {
		return err
	}
	js, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "projects.json"), append(js, '\n'), 0o644)
}
