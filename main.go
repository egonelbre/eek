// Command eek installs the skills into a Claude Code skills directory.
package main

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
)

//go:embed skills
var skillsFS embed.FS

const usage = `usage:
  go run github.com/egonelbre/eek@latest install --global [skill ...]
      install for all projects (~/.claude/skills)
  go run github.com/egonelbre/eek@latest install --local [skill ...]
      install for the current project (./.claude/skills)

Skills:
  go            base Go conventions
  gorelo        guide for the gorelo refactoring CLI
  ixdiff        guide for the ixdiff binary-assembly comparison CLI
  benchstat     guide for the benchstat benchmark comparison CLI
  pprof         guide for profiling with go tool pprof
  goda          guide for the goda dependency analysis CLI
  performance   guide for reading Go compiler diagnostics (-gcflags)
  govulncheck   guide for the govulncheck vulnerability scanner
  deadcode      guide for the deadcode unreachable-function finder
  nreview       parallel code review, run as /nreview N [scope]
  nfix          fix review findings in parallel, run as /nfix [instructions]
  architecture  design guidance on value-first ordering, deep modules and readability

With no skills listed, installs the default set: go gorelo architecture.
Installing a skill replaces its folder in the skills directory.`

// selections maps CLI skill arguments to installed skill names.
var selections = map[string]string{
	"go":           "go-conventions",
	"gorelo":       "gorelo",
	"ixdiff":       "ixdiff",
	"benchstat":    "benchstat",
	"pprof":        "pprof",
	"goda":         "goda",
	"performance":  "go-performance",
	"govulncheck":  "govulncheck",
	"deadcode":     "deadcode",
	"nreview":      "nreview",
	"nfix":         "nfix",
	"architecture": "architecture",
}

var defaultSelection = []string{"go", "gorelo", "architecture"}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	if len(args) < 2 || args[0] != "install" || (args[1] != "--global" && args[1] != "--local") {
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

	root, err := openSkillsDir(args[1])
	if err != nil {
		return err
	}
	defer root.Close()

	for _, name := range names {
		dir := filepath.Join(root.Name(), name)
		files, err := skillFiles(name)
		if err != nil {
			return err
		}
		if err := install(root, name, files); err != nil {
			return fmt.Errorf("installing skill %q: %w", name, err)
		}

		abs, err := filepath.Abs(dir)
		if err != nil {
			abs = dir
		}
		if _, err := fmt.Fprintf(out, "installed skill %q to %q\n", name, abs); err != nil {
			return err
		}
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

func openSkillsDir(scope string) (*os.Root, error) {
	dir := filepath.Join(".claude", "skills")
	if scope == "--local" {
		// Project links must stay inside the project.
		project, err := os.OpenRoot(".")
		if err != nil {
			return nil, err
		}
		defer project.Close()
		if err := project.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		return project.OpenRoot(dir)
	}

	// A user may keep ~/.claude in a separate dotfiles repository.
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("finding home directory: %w", err)
	}
	if !filepath.IsAbs(home) {
		return nil, fmt.Errorf("home directory %q must be absolute", home)
	}
	dir = filepath.Join(home, dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

func install(root *os.Root, name string, files map[string][]byte) (err error) {
	// Creating the staging directory reserves this skill for one installer.
	work := "." + name + ".install"
	if err := root.Mkdir(work, 0o700); err != nil {
		return err
	}
	keepBackup := false
	defer func() {
		if !keepBackup {
			err = errors.Join(err, root.RemoveAll(work))
		}
	}()

	info, err := root.Lstat(name)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if info != nil && !info.IsDir() {
		return fmt.Errorf("refusing to replace non-directory %q", name)
	}

	next := filepath.Join(work, "new")
	if err := root.Mkdir(next, 0o755); err != nil {
		return err
	}
	for file, data := range files {
		if err := root.WriteFile(filepath.Join(next, file), data, 0o644); err != nil {
			return err
		}
	}

	if info == nil {
		return root.Rename(next, name)
	}
	old := filepath.Join(work, "old")
	if err := root.Rename(name, old); err != nil {
		return err
	}
	if err := root.Rename(next, name); err != nil {
		if restoreErr := root.Rename(old, name); restoreErr != nil {
			keepBackup = true
			return errors.Join(err, fmt.Errorf("restore from %q: %w", filepath.Join(root.Name(), old), restoreErr))
		}
		return err
	}
	return nil
}
