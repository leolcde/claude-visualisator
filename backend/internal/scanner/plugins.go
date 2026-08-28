package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

type installedPluginsFile struct {
	Version int `json:"version"`
	Plugins map[string][]struct {
		Scope        string `json:"scope"`
		InstallPath  string `json:"installPath"`
		Version      string `json:"version"`
		InstalledAt  string `json:"installedAt"`
		LastUpdated  string `json:"lastUpdated"`
		GitCommitSha string `json:"gitCommitSha"`
	} `json:"plugins"`
}

type pluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Homepage    string `json:"homepage"`
	Author      struct {
		Name string `json:"name"`
	} `json:"author"`
}

// Plugins reads installed_plugins.json and enriches each entry with its
// on-disk manifest and component counts.
func Plugins(l paths.Layout) model.Result[model.Plugin] {
	var res model.Result[model.Plugin]

	var ip installedPluginsFile
	found, err := readJSON(l.InstalledPluginsFile(), &ip)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
	}
	if !found {
		return res
	}

	enabled := enabledPluginMap(l)

	for key, versions := range ip.Plugins {
		name, marketplace := splitPluginKey(key)
		for _, v := range versions {
			installPath := rebasePluginPath(l, v.InstallPath)
			p := model.Plugin{
				Name:         name,
				Key:          key,
				Marketplace:  marketplace,
				Version:      v.Version,
				Scope:        v.Scope,
				Enabled:      enabled[key],
				InstallPath:  installPath,
				InstalledAt:  v.InstalledAt,
				LastUpdated:  v.LastUpdated,
				GitCommitSha: v.GitCommitSha,
				SourcePath:   l.InstalledPluginsFile(),
			}

			if m, _, ok := readPluginManifest(installPath); ok {
				if m.Description != "" {
					p.Description = m.Description
				}
				p.Author = m.Author.Name
				p.Homepage = m.Homepage
			}
			p.Components = countPluginComponents(installPath)
			res.Items = append(res.Items, p)
		}
	}
	return res
}

// rebasePluginPath rewrites an absolute installPath recorded by Claude Code
// onto the plugins dir we are actually scanning. This makes the scanner work
// when ~/.claude is mounted at a different location (e.g. inside Docker).
func rebasePluginPath(l paths.Layout, installPath string) string {
	const marker = "/plugins/cache/"
	if i := strings.Index(installPath, marker); i >= 0 {
		cand := filepath.Join(l.PluginsDir(), installPath[i+len("/plugins/"):])
		if dirExists(cand) {
			return cand
		}
	}
	return installPath
}

func splitPluginKey(key string) (name, marketplace string) {
	if i := strings.LastIndex(key, "@"); i >= 0 {
		return key[:i], key[i+1:]
	}
	return key, ""
}

func readPluginManifest(installPath string) (pluginManifest, string, bool) {
	for _, rel := range []string{
		filepath.Join(".claude-plugin", "plugin.json"),
		"plugin.json",
	} {
		p := filepath.Join(installPath, rel)
		var m pluginManifest
		found, err := readJSON(p, &m)
		if found && err == nil {
			return m, p, true
		}
	}
	return pluginManifest{}, "", false
}

func countPluginComponents(installPath string) model.PluginComponentCounts {
	var c model.PluginComponentCounts
	if installPath == "" {
		return c
	}
	c.Skills = countSkillDirs(installPath)
	c.Agents = countMarkdownIn(filepath.Join(installPath, "agents"))
	c.Commands = countMarkdownIn(filepath.Join(installPath, "commands"))
	if fileExists(filepath.Join(installPath, ".mcp.json")) {
		if servers := mcpServerNames(filepath.Join(installPath, ".mcp.json")); servers > 0 {
			c.MCP = servers
		} else {
			c.MCP = 1
		}
	}
	if fileExists(filepath.Join(installPath, "hooks", "hooks.json")) || fileExists(filepath.Join(installPath, "hooks.json")) {
		c.Hooks = 1
	}
	return c
}

// countSkillDirs walks common skill roots and counts SKILL.md files.
func countSkillDirs(root string) int {
	n := 0
	for _, sub := range []string{"skills", "workflow-skills", filepath.Join(".claude", "skills")} {
		dir := filepath.Join(root, sub)
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() && strings.EqualFold(d.Name(), "SKILL.md") {
				n++
			}
			return nil
		})
	}
	return n
}

func countMarkdownIn(dir string) int {
	n := 0
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			n++
		}
	}
	return n
}

func mcpServerNames(path string) int {
	var f struct {
		MCPServers map[string]any `json:"mcpServers"`
	}
	found, err := readJSON(path, &f)
	if !found || err != nil {
		return 0
	}
	return len(f.MCPServers)
}

// fileExists is a small local helper (dirExists lives in common.go).
func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
