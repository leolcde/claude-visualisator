package scanner

import (
	"time"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

// Overview aggregates counts across every domain for the dashboard landing view.
func Overview(l paths.Layout) model.Overview {
	o := model.Overview{
		ClaudeDir:   l.ClaudeDir,
		ProjectDir:  l.ProjectDir,
		Counts:      map[string]int{},
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}

	plugins := Plugins(l)
	marketplaces := Marketplaces(l)
	skills := Skills(l)
	agents := Agents(l)
	commands := Commands(l)
	hooks := Hooks(l)
	mcp := MCP(l)
	projects := Projects(l)

	o.Counts["plugins"] = len(plugins.Items)
	o.Counts["pluginsEnabled"] = countEnabled(plugins.Items)
	o.Counts["marketplaces"] = len(marketplaces.Items)
	o.Counts["skills"] = len(skills.Items)
	o.Counts["agents"] = len(agents.Items)
	o.Counts["commands"] = len(commands.Items)
	o.Counts["hooks"] = len(hooks.Items)
	o.Counts["mcpServers"] = len(mcp.Items)
	o.Counts["projects"] = len(projects.Items)
	o.Counts["sessions"] = countSessions(projects.Items)

	for _, r := range [][]string{
		plugins.Errors, marketplaces.Errors, skills.Errors, agents.Errors,
		commands.Errors, hooks.Errors, mcp.Errors, projects.Errors,
	} {
		o.Errors = append(o.Errors, r...)
	}
	return o
}

func countEnabled(ps []model.Plugin) int {
	n := 0
	for _, p := range ps {
		if p.Enabled {
			n++
		}
	}
	return n
}

func countSessions(ps []model.Project) int {
	n := 0
	for _, p := range ps {
		n += p.Sessions
	}
	return n
}
