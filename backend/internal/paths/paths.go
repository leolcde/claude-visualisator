// Package paths resolves the on-disk locations Claude Code uses.
package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// Layout describes where to look for Claude Code data.
type Layout struct {
	// ClaudeDir is ~/.claude (or an override, e.g. for tests).
	ClaudeDir string
	// ClaudeJSON is ~/.claude.json, the global config with MCP servers.
	ClaudeJSON string
	// ProjectDir is the current working project, whose .claude/ dir may hold
	// project-scoped settings, skills, agents and commands. May be "".
	ProjectDir string
}

// Resolve builds a Layout. claudeDir overrides ~/.claude when non-empty;
// claudeJSON overrides ~/.claude.json when non-empty; projectDir overrides
// the auto-detected working directory when non-empty.
func Resolve(claudeDir, claudeJSON, projectDir string) Layout {
	home, _ := os.UserHomeDir()

	cd := claudeDir
	if cd == "" {
		cd = filepath.Join(home, ".claude")
	}

	cj := claudeJSON
	if cj == "" {
		cj = filepath.Join(home, ".claude.json")
		// When ClaudeDir is overridden (tests), look for the json next to it too.
		if claudeDir != "" {
			if alt := filepath.Join(filepath.Dir(cd), ".claude.json"); fileExists(alt) {
				cj = alt
			}
			if alt := filepath.Join(cd, ".claude.json"); fileExists(alt) {
				cj = alt
			}
		}
	}

	pd := projectDir
	if pd == "" {
		if wd, err := os.Getwd(); err == nil {
			pd = wd
		}
	}

	return Layout{ClaudeDir: cd, ClaudeJSON: cj, ProjectDir: pd}
}

// PluginsDir is ~/.claude/plugins.
func (l Layout) PluginsDir() string { return filepath.Join(l.ClaudeDir, "plugins") }

// PluginCacheDir is ~/.claude/plugins/cache, holding extracted plugin trees.
func (l Layout) PluginCacheDir() string { return filepath.Join(l.PluginsDir(), "cache") }

// UserSettings is ~/.claude/settings.json.
func (l Layout) UserSettings() string { return filepath.Join(l.ClaudeDir, "settings.json") }

// ProjectSettings is <project>/.claude/settings.json.
func (l Layout) ProjectSettings() string {
	if l.ProjectDir == "" {
		return ""
	}
	return filepath.Join(l.ProjectDir, ".claude", "settings.json")
}

// LocalSettings is <project>/.claude/settings.local.json.
func (l Layout) LocalSettings() string {
	if l.ProjectDir == "" {
		return ""
	}
	return filepath.Join(l.ProjectDir, ".claude", "settings.local.json")
}

// UserSkillsDir is ~/.claude/skills.
func (l Layout) UserSkillsDir() string { return filepath.Join(l.ClaudeDir, "skills") }

// UserAgentsDir is ~/.claude/agents.
func (l Layout) UserAgentsDir() string { return filepath.Join(l.ClaudeDir, "agents") }

// UserCommandsDir is ~/.claude/commands.
func (l Layout) UserCommandsDir() string { return filepath.Join(l.ClaudeDir, "commands") }

// ProjectClaudeDir is <project>/.claude, or "" without a project.
func (l Layout) ProjectClaudeDir() string {
	if l.ProjectDir == "" {
		return ""
	}
	return filepath.Join(l.ProjectDir, ".claude")
}

// ProjectMCPFile is <project>/.mcp.json.
func (l Layout) ProjectMCPFile() string {
	if l.ProjectDir == "" {
		return ""
	}
	return filepath.Join(l.ProjectDir, ".mcp.json")
}

// ProjectsDir is ~/.claude/projects.
func (l Layout) ProjectsDir() string { return filepath.Join(l.ClaudeDir, "projects") }

// InstalledPluginsFile is ~/.claude/plugins/installed_plugins.json.
func (l Layout) InstalledPluginsFile() string {
	return filepath.Join(l.PluginsDir(), "installed_plugins.json")
}

// KnownMarketplacesFile is ~/.claude/plugins/known_marketplaces.json.
func (l Layout) KnownMarketplacesFile() string {
	return filepath.Join(l.PluginsDir(), "known_marketplaces.json")
}

// DecodeProjectID turns "-Users-alice-code-foo" into "/Users/alice/code/foo".
// This is a best-effort guess: Claude Code replaces path separators with dashes.
func DecodeProjectID(id string) string {
	if id == "" {
		return ""
	}
	return strings.ReplaceAll(id, "-", "/")
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
