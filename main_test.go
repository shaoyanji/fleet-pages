package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if version == "" {
		t.Fatal("empty version")
	}
}

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makeRepo builds a fully ready checkout at root/name.
func makeRepo(t *testing.T, root, name string) string {
	t.Helper()
	d := filepath.Join(root, name)
	for _, f := range []string{"README.md", "docs/ARCHITECTURE.md", "site/index.html", ".github/workflows/ci.yml", ".github/workflows/pages.yml", "LICENSE", "SPEC.md"} {
		write(t, d, f, "x")
	}
	return d
}

func proj(name string) Project {
	return Project{Name: name, Repo: "o/" + name, Description: "d", PagesURL: "https://o.github.io/" + name + "/"}
}

func TestReadyRepo(t *testing.T) {
	root := t.TempDir()
	d := makeRepo(t, root, "a")
	r := CheckProject(proj("a"), d)
	if !r.Ready || r.Status != StatusReady || len(r.Missing) != 0 || r.Bagua.Trigram != "li" {
		t.Fatalf("%+v", r)
	}
}

func TestMissingSite(t *testing.T) {
	root := t.TempDir()
	d := makeRepo(t, root, "a")
	os.Remove(filepath.Join(d, "site", "index.html"))
	r := CheckProject(proj("a"), d)
	if r.Ready || r.Status != StatusMissing || strings.Join(r.Missing, ",") != "site/index.html" || r.Bagua.Trigram != "xun" {
		t.Fatalf("%+v", r)
	}
}

func TestMissingLicenseAndEmptyDocs(t *testing.T) {
	root := t.TempDir()
	d := makeRepo(t, root, "a")
	os.Remove(filepath.Join(d, "LICENSE"))
	os.Remove(filepath.Join(d, "docs", "ARCHITECTURE.md"))
	r := CheckProject(proj("a"), d)
	if strings.Join(r.Missing, ",") != "docs/,LICENSE" {
		t.Fatalf("%v", r.Missing)
	}
}

func TestOptionalBanner(t *testing.T) {
	root := t.TempDir()
	d := makeRepo(t, root, "a")
	p := proj("a")
	p.Banner = "assets/banner.png"
	r := CheckProject(p, d)
	if !r.Ready || len(r.Advisory) != 1 {
		t.Fatalf("banner absent should be advisory only: %+v", r)
	}
	write(t, d, "assets/banner.png", "png")
	r = CheckProject(p, d)
	if !r.Ready || len(r.Advisory) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestUnchecked(t *testing.T) {
	r := CheckProject(proj("a"), "")
	if r.Status != StatusUnchecked || r.Ready || r.Bagua.Trigram != "kan" {
		t.Fatalf("%+v", r)
	}
	r = CheckProject(proj("a"), filepath.Join(t.TempDir(), "nope"))
	if r.Status != StatusUnchecked {
		t.Fatalf("%+v", r)
	}
}

func TestRegistryValidation(t *testing.T) {
	bad := map[string]string{
		"empty":      `{"projects":[]}`,
		"json":       `{`,
		"noname":     `{"projects":[{"repo":"o/a"}]}`,
		"traversal":  `{"projects":[{"name":"..","repo":"o/a"}]}`,
		"slash":      `{"projects":[{"name":"a/b","repo":"o/a"}]}`,
		"dup":        `{"projects":[{"name":"a","repo":"o/a"},{"name":"a","repo":"o/a"}]}`,
		"repo":       `{"projects":[{"name":"a","repo":"nope"}]}`,
		"url":        `{"projects":[{"name":"a","repo":"o/a","pages_url":"javascript:alert(1)"}]}`,
		"banner-abs": `{"projects":[{"name":"a","repo":"o/a","banner":"/etc/passwd"}]}`,
		"banner-up":  `{"projects":[{"name":"a","repo":"o/a","banner":"../x.png"}]}`,
		"tag":        `{"projects":[{"name":"a","repo":"o/a","tags":[" "]}]}`,
	}
	for k, v := range bad {
		if _, err := ParseRegistry([]byte(v)); err == nil {
			t.Errorf("%s: expected error", k)
		}
	}
	if _, err := ParseRegistry([]byte(`{"projects":[{"name":"a","repo":"o/a","pages_url":"https://x/","banner":"assets/b.png","tags":["go"]}]}`)); err != nil {
		t.Fatal(err)
	}
}

func TestShippedRegistryValid(t *testing.T) {
	if _, err := LoadRegistry("projects.json"); err != nil {
		t.Fatal(err)
	}
}

func TestBaguaTableAndByte(t *testing.T) {
	for _, tr := range Trigrams {
		want := 0
		for i, c := range tr.Bits {
			if c == '1' {
				want += 1 << (len(tr.Bits) - 1 - i)
			}
		}
		if want != tr.Code {
			t.Errorf("%s: bits %s != code %d", tr.Name, tr.Bits, tr.Code)
		}
	}
	if got := OracleByte(5, 0, true, true); got != 197 {
		t.Fatalf("byte %d", got)
	}
	if got := OracleByte(7, 3, false, true); got != 7+24+128 {
		t.Fatalf("byte %d", got)
	}
	if got := NewBagua("li", "eval", 0, false, false).Tag(); got != "[bagua:li:101:5:evidenced-policy:ground]" {
		t.Fatal(got)
	}
	if got := NewBagua("kan", "", 0, false, false).Tag(); got != "[bagua:kan:010:2:ontology-only:uncertainty]" {
		t.Fatal(got)
	}
}

func TestFanIn(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"li", "li"}, "li"},
		{[]string{"li", "kan"}, "kan"},
		{[]string{"li", "kan", "xun"}, "xun"},
		{[]string{"qian", "li"}, "li"},
		{[]string{"xun", "gen"}, "gen"},
		{[]string{"kun", "qian"}, "qian"},
		{nil, "kun"},
	}
	for _, c := range cases {
		if got := FanIn(c.in...); got != c.want {
			t.Errorf("%v: got %s want %s", c.in, got, c.want)
		}
	}
}

func TestSummaryBagua(t *testing.T) {
	root := t.TempDir()
	makeRepo(t, root, "ok")
	bad := makeRepo(t, root, "bad")
	os.Remove(filepath.Join(bad, "LICENSE"))
	mk := func(names ...string) *Registry {
		r := &Registry{}
		for _, n := range names {
			r.Projects = append(r.Projects, proj(n))
		}
		return r
	}
	rep := CheckAll(mk("ok"), root)
	if rep.Summary.Bagua.Trigram != "li" || rep.ExitCode() != 0 || rep.Summary.Bagua.Byte != 197 {
		t.Fatalf("%+v", rep.Summary)
	}
	rep = CheckAll(mk("ok", "gone"), root)
	if rep.Summary.Bagua.Trigram != "kan" || rep.Summary.Unchecked != 1 || rep.ExitCode() != 0 {
		t.Fatalf("%+v", rep.Summary)
	}
	rep = CheckAll(mk("ok", "gone", "bad"), root)
	if rep.Summary.Bagua.Trigram != "xun" || rep.Summary.Missing != 1 || rep.ExitCode() != 1 {
		t.Fatalf("%+v", rep.Summary)
	}
}

func TestHTMLEscaping(t *testing.T) {
	p := proj("a")
	p.Description = `<script>alert("x")</script> & co`
	p.Tags = []string{`<b>t</b>`}
	rep := Report{Projects: []Result{CheckProject(p, "")}}
	rep.Summary = Summarize(rep.Projects)
	out, err := RenderHTML(rep, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if strings.Contains(s, "<script>") || strings.Contains(s, "<b>t</b>") {
		t.Fatal("unescaped content")
	}
	if !strings.Contains(s, "&lt;script&gt;") || !strings.Contains(s, "&amp; co") {
		t.Fatal("expected escaped description")
	}
	if strings.Contains(s, "http://") && strings.Contains(s, "src=\"http") {
		t.Fatal("external request")
	}
}

func TestBuildAndCLI(t *testing.T) {
	root := t.TempDir()
	d := makeRepo(t, root, "a")
	write(t, d, "assets/banner.png", "PNG")
	reg := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(reg, []byte(`{"projects":[{"name":"a","repo":"o/a","description":"desc","pages_url":"https://o.github.io/a/","banner":"assets/banner.png","tags":["go"]},{"name":"b","repo":"o/b"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "site")
	var so, se bytes.Buffer
	if code := run([]string{"build", "--registry", reg, "--out", out, "--local-root", root}, &so, &se); code != 0 {
		t.Fatalf("code %d %s", code, se.String())
	}
	html, _ := os.ReadFile(filepath.Join(out, "index.html"))
	s := string(html)
	for _, want := range []string{`src="assets/a/assets/banner.png"`, "https://o.github.io/a/", "li: ready", "kan: unchecked", "[bagua:kan:010:2:ontology-only:uncertainty]"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "assets", "a", "assets", "banner.png")); err != nil {
		t.Error("banner not copied")
	}
	var rep Report
	js, _ := os.ReadFile(filepath.Join(out, "projects.json"))
	if err := json.Unmarshal(js, &rep); err != nil || len(rep.Projects) != 2 {
		t.Fatalf("projects.json: %v", err)
	}

	so.Reset()
	if code := run([]string{"check", "--registry", reg, "--local-root", root, "--json"}, &so, &se); code != 0 {
		t.Fatalf("code %d", code)
	}
	var got Report
	if err := json.Unmarshal(so.Bytes(), &got); err != nil || got.Summary.Total != 2 || got.Projects[0].Name != "a" {
		t.Fatalf("%v %s", err, so.String())
	}

	os.Remove(filepath.Join(d, "LICENSE"))
	so.Reset()
	if code := run([]string{"check", "--registry", reg, "--local-root", root}, &so, &se); code != 1 {
		t.Fatalf("want 1, got %d", code)
	}
	if !strings.Contains(so.String(), "missing: LICENSE") {
		t.Fatal(so.String())
	}
}

func TestCLIUsageExit2(t *testing.T) {
	var so, se bytes.Buffer
	for _, args := range [][]string{
		nil, {"bogus"}, {"check"}, {"build", "--registry", "x"}, {"check", "--nope"},
		{"check", "--registry", filepath.Join(t.TempDir(), "missing.json")},
	} {
		if code := run(args, &so, &se); code != 2 {
			t.Errorf("%v: code %d", args, code)
		}
	}
	so.Reset()
	if code := run([]string{"explain"}, &so, &se); code != 0 || !strings.Contains(so.String(), "[bagua:li:101:5:evidenced-policy:ground]") {
		t.Fatal(so.String())
	}
}
