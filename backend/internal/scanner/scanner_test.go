package scanner

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"claude-visualisator/internal/paths"
)

// setupLayout copies testdata into a temp dir, expands the __CLAUDE__
// placeholder to the real path, and returns a Layout pointing at it.
func setupLayout(t *testing.T) paths.Layout {
	t.Helper()
	root := t.TempDir()

	src := "testdata"
	if err := os.CopyFS(root, os.DirFS(src)); err != nil {
		t.Fatalf("copy testdata: %v", err)
	}

	claudeDir := filepath.Join(root, "claude")
	projectDir := filepath.Join(root, "project")

	// expand placeholders
	for _, rel := range []string{
		"plugins/installed_plugins.json",
		"plugins/known_marketplaces.json",
	} {
		p := filepath.Join(claudeDir, rel)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		b = bytes.ReplaceAll(b, []byte("__CLAUDE__"), []byte(claudeDir))
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return paths.Layout{
		ClaudeDir:  claudeDir,
		ClaudeJSON: filepath.Join(claudeDir, ".claude.json"),
		ProjectDir: projectDir,
	}
}

func TestPlugins(t *testing.T) {
	l := setupLayout(t)
	res := Plugins(l)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if len(res.Items) != 1 {
		t.Fatalf("want 1 plugin, got %d", len(res.Items))
	}
	p := res.Items[0]
	if p.Name != "demo" || p.Marketplace != "mkt" || p.Version != "1.0.0" {
		t.Errorf("bad identity: %+v", p)
	}
	if !p.Enabled {
		t.Error("expected enabled")
	}
	if p.Description != "A demo plugin" || p.Author != "Acme" {
		t.Errorf("manifest not merged: %+v", p)
	}
	if p.Components.Skills != 1 || p.Components.Agents != 1 {
		t.Errorf("bad component counts: %+v", p.Components)
	}
}

func TestMarketplaces(t *testing.T) {
	l := setupLayout(t)
	res := Marketplaces(l)
	if len(res.Items) != 1 {
		t.Fatalf("want 1, got %d (%v)", len(res.Items), res.Errors)
	}
	m := res.Items[0]
	if m.Repo != "acme/mkt" {
		t.Errorf("bad repo: %q", m.Repo)
	}
	if len(m.PluginNames) != 2 || m.PluginNames[0] != "demo" {
		t.Errorf("catalog not read: %v", m.PluginNames)
	}
}

func TestSkills(t *testing.T) {
	l := setupLayout(t)
	res := Skills(l)
	names := map[string]string{}
	for _, s := range res.Items {
		names[s.Name] = string(s.Source)
	}
	if names["hello"] != "plugin:demo@mkt" {
		t.Errorf("plugin skill source = %q", names["hello"])
	}
	if names["proj-skill"] != "project" {
		t.Errorf("project skill missing/wrong: %v", names)
	}
}

func TestAgentsAndCommands(t *testing.T) {
	l := setupLayout(t)
	agents := Agents(l)
	if len(agents.Items) != 1 || agents.Items[0].Model != "sonnet" {
		t.Errorf("agents: %+v", agents.Items)
	}
	cmds := Commands(l)
	if len(cmds.Items) != 1 || cmds.Items[0].Name != "deploy" {
		t.Errorf("commands: %+v", cmds.Items)
	}
	if cmds.Items[0].Description != "Deploy the app" {
		t.Errorf("command desc: %q", cmds.Items[0].Description)
	}
}

func TestHooks(t *testing.T) {
	l := setupLayout(t)
	res := Hooks(l)
	if len(res.Items) != 1 {
		t.Fatalf("want 1 hook, got %d", len(res.Items))
	}
	h := res.Items[0]
	if h.Event != "PreToolUse" || h.Matcher != "Bash" || h.Command != "echo hi" {
		t.Errorf("bad hook: %+v", h)
	}
}

func TestMCP(t *testing.T) {
	l := setupLayout(t)
	res := MCP(l)
	byName := map[string]string{}
	for _, s := range res.Items {
		byName[s.Name] = s.Scope
	}
	if byName["globalsrv"] != "global" {
		t.Errorf("global server scope = %q", byName["globalsrv"])
	}
	if byName["projsrv"] != "project:/tmp/proj" {
		t.Errorf("project server scope = %q", byName["projsrv"])
	}
}

func TestSettings(t *testing.T) {
	l := setupLayout(t)
	b := Settings(l)
	if b.User["theme"] != "dark" {
		t.Errorf("user theme = %v", b.User["theme"])
	}
	if b.Merged["theme"] != "light" {
		t.Errorf("merged theme should be overridden by project: %v", b.Merged["theme"])
	}
}

func TestProjects(t *testing.T) {
	l := setupLayout(t)
	res := Projects(l)
	if len(res.Items) != 1 {
		t.Fatalf("want 1 project, got %d", len(res.Items))
	}
	p := res.Items[0]
	if p.Sessions != 1 {
		t.Errorf("sessions = %d", p.Sessions)
	}
	if !p.HasMemory {
		t.Error("expected HasMemory")
	}
	if p.Path != "/tmp/actual-proj" {
		t.Errorf("path should come from transcript cwd, got %q", p.Path)
	}

	sess := Sessions(l, p.ID)
	if len(sess.Items) != 1 || sess.Items[0].ID != "session-one" {
		t.Errorf("sessions: %+v", sess.Items)
	}

	bad := Sessions(l, "../escape")
	if len(bad.Errors) == 0 {
		t.Error("expected error for path traversal")
	}
}

func TestOverviewCounts(t *testing.T) {
	l := setupLayout(t)
	o := Overview(l)
	want := map[string]int{
		"plugins": 1, "marketplaces": 1, "agents": 1,
		"commands": 1, "hooks": 1, "mcpServers": 2, "projects": 1,
	}
	for k, v := range want {
		if o.Counts[k] != v {
			t.Errorf("count[%s] = %d, want %d", k, o.Counts[k], v)
		}
	}
	if o.Counts["skills"] < 2 {
		t.Errorf("skills count = %d, want >= 2", o.Counts["skills"])
	}
}
