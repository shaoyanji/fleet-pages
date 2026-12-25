package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
)

// Project is one registry entry.
type Project struct {
	Name        string   `json:"name"`
	Repo        string   `json:"repo"`
	Description string   `json:"description"`
	PagesURL    string   `json:"pages_url"`
	Banner      string   `json:"banner"`
	Tags        []string `json:"tags"`
}

// Registry is the registry file.
type Registry struct {
	Projects []Project `json:"projects"`
}

var (
	nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	repoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
)

// ParseRegistry decodes and validates registry JSON.
func ParseRegistry(data []byte) (*Registry, error) {
	var r Registry
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("registry: invalid JSON: %w", err)
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

// LoadRegistry reads and validates a registry file.
func LoadRegistry(file string) (*Registry, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("registry: %w", err)
	}
	return ParseRegistry(data)
}

// Validate checks every entry and reports all problems at once.
func (r *Registry) Validate() error {
	var errs []error
	if len(r.Projects) == 0 {
		errs = append(errs, errors.New("registry: no projects"))
	}
	seen := map[string]bool{}
	for i, p := range r.Projects {
		where := fmt.Sprintf("registry: projects[%d]", i)
		if p.Name != "" {
			where = fmt.Sprintf("registry: project %q", p.Name)
		}
		add := func(msg string) { errs = append(errs, fmt.Errorf("%s: %s", where, msg)) }
		switch {
		case p.Name == "":
			add("name is required")
		case !nameRe.MatchString(p.Name) || strings.Contains(p.Name, ".."):
			add("name must be a plain identifier (letters, digits, . _ -)")
		case seen[p.Name]:
			add("duplicate name")
		}
		seen[p.Name] = true
		if !repoRe.MatchString(p.Repo) {
			add(`repo must look like "owner/name"`)
		}
		if p.PagesURL != "" && !strings.HasPrefix(p.PagesURL, "https://") && !strings.HasPrefix(p.PagesURL, "http://") {
			add("pages_url must start with http:// or https://")
		}
		if p.Banner != "" {
			c := path.Clean(p.Banner)
			if path.IsAbs(p.Banner) || strings.Contains(p.Banner, `\`) || c == ".." || strings.HasPrefix(c, "../") || c == "." {
				add("banner must be a relative path inside the repo")
			}
		}
		for _, t := range p.Tags {
			if strings.TrimSpace(t) == "" {
				add("tags must not be empty")
				break
			}
		}
	}
	return errors.Join(errs...)
}
