package scanner

import (
	"path/filepath"

	"claude-visualisator/internal/model"
	"claude-visualisator/internal/paths"
)

type rawMCPServer struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	URL     string            `json:"url"`
	Env     map[string]string `json:"env"`
}

func (r rawMCPServer) transport() string {
	if r.Type != "" {
		return r.Type
	}
	if r.URL != "" {
		return "http"
	}
	if r.Command != "" {
		return "stdio"
	}
	return "unknown"
}

// MCP collects every configured MCP server: global (~/.claude.json),
// per-project (~/.claude.json projects map), the project .mcp.json, and
// each installed plugin's .mcp.json.
func MCP(l paths.Layout) model.Result[model.MCPServer] {
	var res model.Result[model.MCPServer]

	add := func(name, scope, sourcePath string, r rawMCPServer) {
		res.Items = append(res.Items, model.MCPServer{
			Name:       name,
			Scope:      scope,
			Transport:  r.transport(),
			Command:    r.Command,
			Args:       r.Args,
			URL:        r.URL,
			Env:        r.Env,
			SourcePath: sourcePath,
		})
	}

	// ~/.claude.json
	var cj struct {
		MCPServers map[string]rawMCPServer `json:"mcpServers"`
		Projects   map[string]struct {
			MCPServers map[string]rawMCPServer `json:"mcpServers"`
		} `json:"projects"`
	}
	if found, err := readJSON(l.ClaudeJSON, &cj); err != nil {
		res.Errors = append(res.Errors, err.Error())
	} else if found {
		for name, r := range cj.MCPServers {
			add(name, "global", l.ClaudeJSON, r)
		}
		for projPath, p := range cj.Projects {
			for name, r := range p.MCPServers {
				add(name, "project:"+projPath, l.ClaudeJSON, r)
			}
		}
	}

	// <project>/.mcp.json
	if f := l.ProjectMCPFile(); f != "" {
		readMCPFile(f, "mcp-file", &res, add)
	}

	// plugin .mcp.json files
	for _, p := range Plugins(l).Items {
		readMCPFile(filepath.Join(p.InstallPath, ".mcp.json"), "plugin:"+p.Key, &res, add)
	}

	return res
}

func readMCPFile(path, scope string, res *model.Result[model.MCPServer], add func(name, scope, sourcePath string, r rawMCPServer)) {
	var f struct {
		MCPServers map[string]rawMCPServer `json:"mcpServers"`
	}
	found, err := readJSON(path, &f)
	if err != nil {
		res.Errors = append(res.Errors, err.Error())
		return
	}
	if !found {
		return
	}
	for name, r := range f.MCPServers {
		add(name, scope, path, r)
	}
}
