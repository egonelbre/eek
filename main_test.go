package main

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func isolateInstall(t *testing.T) string {
	t.Helper()
	t.Chdir(t.TempDir())
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "home"} {
		t.Setenv(key, home)
	}
	return home
}

func TestSkillsMatchInstallers(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	// Claude Code scans skills/ by default; Codex needs the directory named.
	var claude struct {
		Name, Version string
		Skills        any
	}
	if err := json.Unmarshal([]byte(read(".claude-plugin/plugin.json")), &claude); err != nil {
		t.Fatal(err)
	}
	if claude.Skills != nil {
		t.Errorf("Claude manifest lists skills %v; it scans skills/ already", claude.Skills)
	}
	var codex struct{ Name, Version, Skills string }
	if err := json.Unmarshal([]byte(read(".codex-plugin/plugin.json")), &codex); err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(codex.Skills) != "skills" {
		t.Errorf("Codex skill directory = %q, want skills", codex.Skills)
	}
	var market struct {
		Name    string
		Plugins []struct{ Name, Source string }
	}
	if err := json.Unmarshal([]byte(read(".claude-plugin/marketplace.json")), &market); err != nil {
		t.Fatal(err)
	}
	if market.Name != "eek" || len(market.Plugins) != 1 || market.Plugins[0].Name != "eek" ||
		market.Plugins[0].Source != "./" || claude.Name != "eek" || codex.Name != "eek" {
		t.Errorf("expected eek@eek at ./, got marketplace %+v, Claude %q, Codex %q", market, claude.Name, codex.Name)
	}
	if claude.Version == "" || claude.Version != codex.Version {
		t.Errorf("expected matching nonempty versions, got Claude %q and Codex %q", claude.Version, codex.Version)
	}

	dirs, err := os.ReadDir("skills")
	if err != nil {
		t.Fatal(err)
	}
	readme := read("README.md")
	for _, name := range []string{"nfix", "nreview"} {
		policy := read(filepath.Join("skills", name, "agents", "openai.yaml"))
		if !strings.Contains(policy, "policy:\n  allow_implicit_invocation: false\n") {
			t.Errorf("%s must require explicit invocation in Codex", name)
		}
	}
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

	isolateInstall(t)
	args := []string{"install", "--local"}
	for key, name := range selections {
		want := key
		switch key {
		case "go":
			want = "go-conventions"
		case "performance":
			want = "go-performance"
		}
		if name != want {
			t.Errorf("selector %q installs %q, want %q", key, name, want)
		}
		if !strings.Contains(usage, "\n  "+key+" ") {
			t.Errorf("usage missing %q", key)
		}
		args = append(args, key)
	}
	if err := run(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		dir := filepath.Join(".claude", "skills", name)
		entry := read(filepath.Join(dir, "SKILL.md"))
		header, body, ok := strings.Cut(entry, "\n---\n")
		_, desc, _ := strings.Cut(header, "\ndescription: ")
		desc, _, _ = strings.Cut(desc, "\n")
		if !ok || !strings.HasPrefix(header, "---\n") ||
			!slices.Contains(strings.Split(header, "\n"), "name: "+name) ||
			strings.TrimSpace(desc) == "" {
			t.Errorf("%s has missing or mismatched frontmatter", name)
		}
		if (name == "nfix" || name == "nreview") &&
			!slices.Contains(strings.Split(header, "\n"), "disable-model-invocation: true") {
			t.Errorf("%s must require explicit invocation in Claude", name)
		}
		if !strings.Contains(body, "("+name+".md)") || strings.TrimSpace(read(filepath.Join(dir, name+".md"))) == "" {
			t.Errorf("%s needs a link to a nonempty guide", name)
		}
	}
}

func TestInstallReplacesSkill(t *testing.T) {
	isolateInstall(t)
	stale := filepath.Join(".claude", "skills", "gorelo", "old.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(".claude", "skills", "architecture", "local.md")
	if err := os.MkdirAll(filepath.Dir(sibling), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sibling, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"install", "--local", "gorelo", "unknown"}, io.Discard); err == nil {
		t.Fatal("accepted unknown skill")
	}
	if data, err := os.ReadFile(stale); err != nil || string(data) != "old" {
		t.Fatalf("invalid selection changed the skill to %q, %v", data, err)
	}
	if err := run([]string{"install", "--local", "gorelo"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(sibling); err != nil || string(data) != "mine" {
		t.Errorf("unselected skill changed to %q, %v", data, err)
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
		var out strings.Builder
		if err := run([]string{arg}, &out); err != nil {
			t.Errorf("run(%q) = %v, want nil", arg, err)
		}
		if out.String() != usage+"\n" {
			t.Errorf("run(%q) printed %q", arg, out.String())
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

func TestInstallDefaultsAndScope(t *testing.T) {
	for _, scope := range []string{"--local", "--global"} {
		t.Run(scope, func(t *testing.T) {
			home := isolateInstall(t)
			target, other := ".", home
			if scope == "--global" {
				target, other = other, target
			}
			if err := run([]string{"install", scope}, io.Discard); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(filepath.Join(target, ".claude", "skills"))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, entry := range entries {
				got = append(got, entry.Name())
			}
			if !slices.Equal(got, []string{"architecture", "go-conventions", "gorelo"}) {
				t.Errorf("default install = %v", got)
			}
			if _, err := os.Stat(filepath.Join(other, ".claude")); !os.IsNotExist(err) {
				t.Errorf("install touched other scope: %v", err)
			}
		})
	}
}

func TestInstallRejectsRelativeHome(t *testing.T) {
	isolateInstall(t)
	for _, key := range []string{"HOME", "USERPROFILE", "home"} {
		t.Setenv(key, ".")
	}
	if err := run([]string{"install", "--global", "go"}, io.Discard); err == nil {
		t.Error("accepted a relative home")
	}
	if _, err := os.Stat(".claude"); !os.IsNotExist(err) {
		t.Errorf("global install touched project: %v", err)
	}
}

func TestInstallLinkedSkillsDirectory(t *testing.T) {
	home := isolateInstall(t)
	outside := t.TempDir()
	for _, base := range []string{".", home} {
		dir := filepath.Join(base, ".claude")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(dir, "skills")); err != nil {
			t.Skip(err)
		}
	}
	if err := run([]string{"install", "--local", "gorelo"}, io.Discard); err == nil {
		t.Error("followed local link outside project")
	}
	if _, err := os.Stat(filepath.Join(outside, "gorelo")); !os.IsNotExist(err) {
		t.Errorf("local install touched external directory: %v", err)
	}
	if err := run([]string{"install", "--global", "gorelo"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outside, "gorelo", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallPreservesExistingFiles(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	const name = "architecture"
	if err := root.WriteFile(name, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := install(root, name, map[string][]byte{"SKILL.md": {}}); err == nil {
		t.Error("replaced a regular file")
	}
	if data, err := root.ReadFile(name); err != nil || string(data) != "mine" {
		t.Errorf("existing file = %q, %v", data, err)
	}
}

func TestInstallKeepsPreviousSkillOnFailure(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	const name = "architecture"
	if err := install(root, name, map[string][]byte{"SKILL.md": []byte("previous")}); err != nil {
		t.Fatal(err)
	}
	// The missing parent forces a write error even when running as root.
	if err := install(root, name, map[string][]byte{"missing/file": {}}); err == nil {
		t.Fatal("expected write error")
	}
	if data, err := root.ReadFile(filepath.Join(name, "SKILL.md")); err != nil || string(data) != "previous" {
		t.Errorf("previous skill = %q, %v", data, err)
	}

	if err := root.Mkdir(".architecture.install", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := install(root, name, map[string][]byte{"SKILL.md": []byte("other")}); err == nil {
		t.Error("overlapping install succeeded")
	}
	if data, err := root.ReadFile(filepath.Join(name, "SKILL.md")); err != nil || string(data) != "previous" {
		t.Errorf("concurrent install changed skill to %q, %v", data, err)
	}
}

func TestInstallLeavesSymlinkTargetAlone(t *testing.T) {
	isolateInstall(t)
	dir := filepath.Join(".claude", "skills", "gorelo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "notes")
	if err := os.WriteFile(outside, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "SKILL.md")); err != nil {
		t.Skip(err)
	}
	if err := run([]string{"install", "--local", "gorelo"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "mine" {
		t.Errorf("linked file = %q, %v", data, err)
	}
}

func TestOutputErrors(t *testing.T) {
	isolateInstall(t)
	out, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--help"}, {"install", "--local", "go"}} {
		if err := run(args, out); err == nil {
			t.Errorf("run(%q) ignored a write error", args)
		}
	}
}

func TestInstallQuotesDestination(t *testing.T) {
	isolateInstall(t)
	var out strings.Builder
	if err := run([]string{"install", "--local", "go"}, &out); err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join(".claude", "skills", "go-conventions"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "to "+strconv.Quote(dir)+"\n") {
		t.Errorf("unexpected install output %q", out.String())
	}
}
