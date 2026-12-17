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

	var claude struct{ Skills []string }
	if err := json.Unmarshal([]byte(read(".claude-plugin/plugin.json")), &claude); err != nil {
		t.Fatal(err)
	}
	var codex struct{ Skills string }
	if err := json.Unmarshal([]byte(read(".codex-plugin/plugin.json")), &codex); err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(codex.Skills) != "skills" {
		t.Errorf("Codex skill directory = %q, want skills", codex.Skills)
	}

	dirs, err := os.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	readme := read("README.md")
	var names, paths []string
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		name := dir.Name()
		names = append(names, name)
		paths = append(paths, "./skills/"+name)
		if !strings.Contains(readme, "(skills/"+name+"/"+name+".md)") {
			t.Errorf("README missing guide for %q", name)
		}
	}
	slices.Sort(claude.Skills)
	if !slices.Equal(claude.Skills, paths) {
		t.Errorf("Claude skills = %v, want %v", claude.Skills, paths)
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
