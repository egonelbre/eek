package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSkillsMatchInstallers(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	// Claude Code scans skills/ by default; Codex needs the directory named.
	var claude struct {
		Version string
		Skills  any
	}
	if err := json.Unmarshal([]byte(read(".claude-plugin/plugin.json")), &claude); err != nil {
		t.Fatal(err)
	}
	if claude.Skills != nil {
		t.Errorf("Claude manifest lists skills %v; it scans skills/ already", claude.Skills)
	}
	var codex struct{ Version, Skills string }
	if err := json.Unmarshal([]byte(read(".codex-plugin/plugin.json")), &codex); err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(codex.Skills) != "skills" {
		t.Errorf("Codex skill directory = %q, want skills", codex.Skills)
	}
	if claude.Version != codex.Version {
		t.Errorf("Claude version %q != Codex version %q", claude.Version, codex.Version)
	}

	dirs, err := os.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	readme := read("README.md")
	var names []string
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		name := dir.Name()
		names = append(names, name)
		if !strings.Contains(readme, "(skills/"+name+"/"+name+".md)") {
			t.Errorf("README missing guide for %q", name)
		}
	}
	if got := slices.Sorted(maps.Values(selections)); !slices.Equal(got, names) {
		t.Errorf("installer skills = %v, want %v", got, names)
	}

	t.Chdir(t.TempDir())
	args := []string{"install", "--local"}
	for key := range selections {
		if !strings.Contains(usage, "\n  "+key+" ") {
			t.Errorf("usage missing %q", key)
		}
		args = append(args, key)
	}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		dir := filepath.Join(".claude", "skills", name)
		entry := read(filepath.Join(dir, "SKILL.md"))
		header, body, ok := strings.Cut(entry, "\n---\n")
		if !ok || !strings.HasPrefix(header, "---\n") ||
			!slices.Contains(strings.Split(header, "\n"), "name: "+name) ||
			!strings.Contains(header, "\ndescription: ") {
			t.Errorf("%s has missing or mismatched frontmatter", name)
		}
		if !strings.Contains(body, "("+name+".md)") || strings.TrimSpace(read(filepath.Join(dir, name+".md"))) == "" {
			t.Errorf("%s needs a link to a nonempty guide", name)
		}
	}
}

func TestInstallReplacesSkill(t *testing.T) {
	t.Chdir(t.TempDir())
	stale := filepath.Join(".claude", "skills", "gorelo", "old.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"install", "--local", "gorelo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale file survived install: %v", err)
	}
	if _, err := os.Stat(filepath.Join(".claude", "skills", "gorelo", "gorelo.md")); err != nil {
		t.Error(err)
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		if err := run([]string{arg}); err != nil {
			t.Errorf("run(%q) = %v, want nil", arg, err)
		}
	}
}

func TestSkillNamesDropsRepeats(t *testing.T) {
	got, err := skillNames([]string{"go", "gorelo", "go"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"go-conventions", "gorelo"}; !slices.Equal(got, want) {
		t.Errorf("skillNames = %v, want %v", got, want)
	}
}
