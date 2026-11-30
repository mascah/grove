package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/mascah/grove/internal/doc"
	"github.com/mascah/grove/internal/gitx"
	"github.com/mascah/grove/internal/instruct"
)

// project is the repository Grove was run in.
type project struct {
	Top     string            `yaml:"-"` // the top of the working tree
	Root    string            `yaml:"root"`
	Target  string            `yaml:"target"`
	Agents  map[string]string `yaml:"agents"` // harness to form, skills or commands
	Schema  string            `yaml:"schema"`
	Context string            `yaml:"context"`
	Rules   instruct.Rules    `yaml:"rules"`
	// plans holds sincePlan's paths for each cycle while one project value
	// is built, which asks it of a cycle up to three times.
	plans map[*doc.Cycle][]string
}

func openProject() (project, error) {
	top, err := gitx.TopLevel(".")
	if err != nil {
		return project{}, err
	}
	b, err := os.ReadFile(filepath.Join(top, "grove.yaml"))
	if err != nil {
		return project{}, err
	}
	return parseProject(top, b)
}

// parseProject reads grove.yaml's contents b for the working tree at top.
func parseProject(top string, b []byte) (project, error) {
	p := project{Top: top, Root: "grove", Target: "main", Schema: "default"} // the documented defaults
	err := yaml.Unmarshal(b, &p)
	if len(p.Agents) == 0 { // set after reading, which would add to a default map rather than replace it
		p.Agents = defaultAgents
	}
	return p, err
}

// instruct returns what instructions say about the project, without the
// target's documents.
func (p project) instruct() instruct.Project {
	return instruct.Project{Root: p.Root, Target: p.Target, Context: p.Context, Rules: p.Rules,
		Schemas: os.DirFS(filepath.Join(p.Top, p.Root, "schemas")), Schema: p.Schema}
}

// agreed returns the target's commit and the documents it holds, read with
// the working tree's schemas, so that a schema drafted on a branch works for
// instructions, check and review.
func (p project) agreed() (instruct.Project, error) {
	commit, err := p.target()
	if err != nil {
		return p.instruct(), err
	}
	return p.load(commit, false)
}

// target returns the commit every read of the target's documents but
// claim's is at: the one GROVE_AT names, or else the newest this checkout
// and origin both hold.
func (p project) target() (string, error) {
	if commit, err := atNamed(p); commit != "" || err != nil {
		return commit, err
	}
	return gitx.ResolveBranch(p.Top, p.Target)
}

// atNamed returns the commit GROVE_AT names, or "" where it is unset or empty.
func atNamed(p project) (string, error) {
	at := os.Getenv("GROVE_AT")
	if at == "" {
		return "", nil
	}
	commit, err := gitx.Commit(p.Top, at)
	if err != nil {
		return "", fmt.Errorf("GROVE_AT names no commit of this repository: %q", at)
	}
	return commit, nil
}

// at returns commit and the documents it holds, read with the schemas it
// holds, so that claim and the project value find each change's
// capabilities whatever the working tree holds.
func (p project) at(commit string) (instruct.Project, error) {
	return p.load(commit, true)
}

func (p project) load(commit string, itsSchemas bool) (instruct.Project, error) {
	ip := p.instruct()
	ip.Commit = commit
	fsys, err := gitx.TreeFS(p.Top, ip.Commit, p.Root)
	if err != nil {
		return ip, err
	}
	if itsSchemas {
		ip.Schemas, _ = fs.Sub(fsys, "schemas") // fails only on an invalid name
	}
	ip.Agreed, err = doc.Load(fsys, ip.Layout)
	return ip, err
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
