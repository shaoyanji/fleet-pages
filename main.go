package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

var version = "0.1.0"

const usage = `usage:
  fleet-pages check --registry projects.json [--local-root DIR] [--json]
  fleet-pages build --registry projects.json --out site/ [--local-root DIR]
  fleet-pages explain

exit: 0 all checked projects ready, 1 a required item is missing, 2 usage or registry error
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "explain":
		fmt.Fprint(stdout, explain())
		return 0
	case "version", "--version":
		fmt.Fprintln(stdout, "fleet-pages "+version)
		return 0
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "unknown command %q\n%s", args[0], usage)
	return 2
}

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := newFlags("check", stderr)
	reg := fs.String("registry", "", "registry JSON file (required)")
	root := fs.String("local-root", "", "directory containing <name>/ checkouts")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *reg == "" || fs.NArg() > 0 {
		fmt.Fprint(stderr, "check: --registry is required\n"+usage)
		return 2
	}
	r, err := LoadRegistry(*reg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	rep := CheckAll(r, *root)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	} else {
		fmt.Fprint(stdout, formatReport(rep))
	}
	return rep.ExitCode()
}

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := newFlags("build", stderr)
	reg := fs.String("registry", "", "registry JSON file (required)")
	out := fs.String("out", "", "output directory (required)")
	root := fs.String("local-root", "", "directory containing <name>/ checkouts")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *reg == "" || *out == "" || fs.NArg() > 0 {
		fmt.Fprint(stderr, "build: --registry and --out are required\n"+usage)
		return 2
	}
	r, err := LoadRegistry(*reg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	rep := CheckAll(r, *root)
	if err := Build(rep, *root, *out); err != nil {
		fmt.Fprintln(stderr, "build:", err)
		return 2
	}
	fmt.Fprintf(stdout, "wrote %s/index.html and %s/projects.json (%d projects)\n", strings.TrimRight(*out, "/"), strings.TrimRight(*out, "/"), len(rep.Projects))
	return rep.ExitCode()
}

func formatReport(rep Report) string {
	var b strings.Builder
	for _, r := range rep.Projects {
		fmt.Fprintf(&b, "%-20s %-9s %s", r.Name, r.Status, r.Bagua.Tag())
		if len(r.Missing) > 0 {
			fmt.Fprintf(&b, " missing: %s", strings.Join(r.Missing, ", "))
		}
		if len(r.Advisory) > 0 {
			fmt.Fprintf(&b, " advisory: %s", strings.Join(r.Advisory, ", "))
		}
		b.WriteByte('\n')
	}
	s := rep.Summary
	fmt.Fprintf(&b, "summary: %d projects, %d ready, %d missing, %d unchecked %s\n", s.Total, s.Ready, s.Missing, s.Unchecked, s.Bagua.Tag())
	return b.String()
}

func explain() string {
	var b strings.Builder
	b.WriteString("fleet-pages checks each registry project against the repo-readiness contract, offline.\n\nRequired items (under --local-root/<name>/):\n")
	for _, rq := range requirements {
		fmt.Fprintf(&b, "  %s\n", rq.label)
	}
	b.WriteString("Advisory: the registry banner file, when a banner is set.\n\n")
	b.WriteString("Status to Bagua tag:\n")
	for _, x := range [][2]string{{StatusReady, "li"}, {StatusMissing, "xun"}, {StatusUnchecked, "kan"}} {
		fmt.Fprintf(&b, "  %-10s %s\n", x[0], NewBagua(x[1], "", 0, false, false).Tag())
	}
	b.WriteString("\nThe summary tag is the fan-in winner (gen > xun > kan > dui > zhen > li > qian > kun).\n")
	b.WriteString("Projects without a checkout are unchecked and do not fail the run.\n")
	return b.String()
}
