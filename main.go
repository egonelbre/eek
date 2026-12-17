// Command eek installs the skills into a Claude Code skills directory.
package main

import (
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
)

//go:embed skills
var skillsFS embed.FS

const usage = `usage:
  go run github.com/egonelbre/go-skills@latest install --global [skill ...]
      install for all projects (~/.claude/skills)
  go run github.com/egonelbre/go-skills@latest install --local [skill ...]
      install for the current project (./.claude/skills)

Skills:
  go               base Go conventions
  gorelo           guide for the gorelo refactoring CLI
  ixdiff           guide for the ixdiff binary-assembly comparison CLI
  benchstat        guide for the benchstat benchmark comparison CLI
  pprof            guide for profiling with go tool pprof
  goda             guide for the goda dependency analysis CLI
  performance      guide for reading Go compiler diagnostics (-gcflags)
  govulncheck      guide for the govulncheck vulnerability scanner
  deadcode         guide for the deadcode unreachable-function finder
  parallel-review  parallel code review, run as /parallel-review N [scope]
  architecture     design guidance on value-first ordering, deep modules and readability

With no skills listed, installs the default set: go gorelo architecture.
Installing a skill replaces its folder in the skills directory.`

// selections maps CLI skill arguments to installed skill names.
var selections = map[string]string{
	"go":              "go-conventions",
	"gorelo":          "gorelo",
	"ixdiff":          "ixdiff",
	"benchstat":       "benchstat",
	"pprof":           "pprof",
	"goda":            "goda",
	"performance":     "go-performance",
	"govulncheck":     "govulncheck",
	"deadcode":        "deadcode",
	"parallel-review": "parallel-review",
	"architecture":    "architecture",
}

var defaultSelection = []string{"go", "gorelo", "architecture"}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(usage)
		return nil
	}
	if len(args) < 2 || args[0] != "install" {
		return errors.New(usage)
	}

	var skillsDir string
	switch args[1] {
	case "--global":
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("finding home directory: %w", err)
		}
		skillsDir = filepath.Join(home, ".claude", "skills")
	case "--local":
		skillsDir = filepath.Join(".claude", "skills")
	default:
		return errors.New(usage)
	}

	selection := args[2:]
	if len(selection) == 0 {
		selection = defaultSelection
	}

	// Validate the full selection before installing anything.
	names, err := skillNames(selection)
	if err != nil {
		return err
	}

	for _, name := range names {
		dir := filepath.Join(skillsDir, name)
		files, err := skillFiles(name)
		if err != nil {
			return err
		}
		if err := install(dir, files); err != nil {
			return fmt.Errorf("installing skill %q: %w", name, err)
		}

		abs, err := filepath.Abs(dir)
		if err != nil {
			abs = dir
		}
		fmt.Printf("installed skill %q to %s\n", name, abs)
	}
	return nil
}

// skillNames maps selectors to skill names, dropping repeats.
func skillNames(selection []string) ([]string, error) {
	var names []string
	for _, s := range selection {
		name, ok := selections[s]
		if !ok {
			return nil, fmt.Errorf("unknown skill %q\n%s", s, usage)
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names, nil
}

// skillFiles returns SKILL.md plus <name>.md from skills/<name>/.
func skillFiles(name string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	for _, f := range []string{"SKILL.md", name + ".md"} {
		data, err := skillsFS.ReadFile("skills/" + name + "/" + f)
		if err != nil {
			return nil, err
		}
		files[f] = data
	}
	return files, nil
}

// install replaces dir with files, so files dropped from a skill don't linger.
func install(dir string, files map[string][]byte) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
