package main

import (
	"os"
	"path/filepath"
)

// Status values for a project.
const (
	StatusReady     = "ready"
	StatusMissing   = "missing"
	StatusUnchecked = "unchecked"
)

// Result is the readiness outcome for one project.
type Result struct {
	Project
	Status   string   `json:"status"`
	Ready    bool     `json:"ready"`
	Missing  []string `json:"missing"`
	Advisory []string `json:"advisory"`
	Bagua    Bagua    `json:"bagua"`
}

// Summary aggregates results.
type Summary struct {
	Total     int   `json:"total"`
	Ready     int   `json:"ready"`
	Missing   int   `json:"missing"`
	Unchecked int   `json:"unchecked"`
	Bagua     Bagua `json:"bagua"`
}

// Report is the full check output.
type Report struct {
	Projects []Result `json:"projects"`
	Summary  Summary  `json:"summary"`
}

type requirement struct {
	label string
	ok    func(root string) bool
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func fileReq(rel string) requirement {
	return requirement{rel, func(root string) bool { return isFile(filepath.Join(root, filepath.FromSlash(rel))) }}
}

// requirements lists the required readiness items, in report order.
var requirements = []requirement{
	fileReq("README.md"),
	{"docs/", func(root string) bool {
		es, err := os.ReadDir(filepath.Join(root, "docs"))
		return err == nil && len(es) > 0
	}},
	fileReq("site/index.html"),
	fileReq(".github/workflows/ci.yml"),
	fileReq(".github/workflows/pages.yml"),
	fileReq("LICENSE"),
	fileReq("SPEC.md"),
}

// CheckProject evaluates one project. root is the checkout directory, or ""
// when no checkout is available (status unchecked).
func CheckProject(p Project, root string) Result {
	res := Result{Project: p, Missing: []string{}, Advisory: []string{}}
	if root == "" || !isDir(root) {
		res.Status = StatusUnchecked
		res.Bagua = NewBagua("kan", "none", 0, false, false)
		return res
	}
	for _, rq := range requirements {
		if !rq.ok(root) {
			res.Missing = append(res.Missing, rq.label)
		}
	}
	if p.Banner != "" && !isFile(filepath.Join(root, filepath.FromSlash(p.Banner))) {
		res.Advisory = append(res.Advisory, "banner: "+p.Banner)
	}
	if len(res.Missing) == 0 {
		res.Status, res.Ready = StatusReady, true
		res.Bagua = NewBagua("li", "eval", 0, true, true)
	} else {
		res.Status = StatusMissing
		res.Bagua = NewBagua("xun", "eval", 0, false, false)
	}
	return res
}

// Summarize aggregates results; the summary trigram follows fan-in precedence.
func Summarize(rs []Result) Summary {
	s := Summary{Total: len(rs)}
	var names []string
	for _, r := range rs {
		switch r.Status {
		case StatusReady:
			s.Ready++
		case StatusMissing:
			s.Missing++
		default:
			s.Unchecked++
		}
		names = append(names, r.Bagua.Trigram)
	}
	win := FanIn(names...)
	s.Bagua = NewBagua(win, "eval", 0, win == "li", win == "li")
	if win == "kan" || win == "kun" {
		s.Bagua.EvidenceTier = "none"
	}
	return s
}

// CheckAll checks every project. localRoot may be "".
func CheckAll(reg *Registry, localRoot string) Report {
	rep := Report{Projects: make([]Result, 0, len(reg.Projects))}
	for _, p := range reg.Projects {
		root := ""
		if localRoot != "" {
			root = filepath.Join(localRoot, p.Name)
		}
		rep.Projects = append(rep.Projects, CheckProject(p, root))
	}
	rep.Summary = Summarize(rep.Projects)
	return rep
}

// ExitCode: 0 unless any project is missing a required item.
func (r Report) ExitCode() int {
	if r.Summary.Missing > 0 {
		return 1
	}
	return 0
}
