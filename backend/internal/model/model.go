// Package model holds the JSON-serialisable structures shared between the
// scanners and the HTTP API.
package model

import "encoding/json"

// Source describes where an inventory item comes from.
// Examples: "plugin:figma@claude-plugins-official", "user", "project".
type Source string

const (
	SourceUser    Source = "user"
	SourceProject Source = "project"
	SourceLocal   Source = "local"
)

// PluginSource builds a Source value for an item provided by a plugin.
func PluginSource(pluginKey string) Source { return Source("plugin:" + pluginKey) }

// Result is the generic envelope every endpoint returns. Errors encountered
// while scanning are reported here instead of failing the whole request.
type Result[T any] struct {
	Items  []T      `json:"items"`
	Errors []string `json:"errors,omitempty"`
}

// MarshalJSON renders a nil Items slice as [] rather than null, so the
// frontend always receives an array.
func (r Result[T]) MarshalJSON() ([]byte, error) {
	if r.Items == nil {
		r.Items = []T{}
	}
	type alias Result[T]
	return json.Marshal(alias(r))
}

// Plugin is an installed plugin (one entry per installed version).
type Plugin struct {
	Name         string                `json:"name"`
	Key          string                `json:"key"` // name@marketplace
	Marketplace  string                `json:"marketplace"`
	Version      string                `json:"version"`
	Scope        string                `json:"scope"`
	Enabled      bool                  `json:"enabled"`
	InstallPath  string                `json:"installPath"`
	InstalledAt  string                `json:"installedAt,omitempty"`
	LastUpdated  string                `json:"lastUpdated,omitempty"`
	GitCommitSha string                `json:"gitCommitSha,omitempty"`
	Description  string                `json:"description,omitempty"`
	Author       string                `json:"author,omitempty"`
	Homepage     string                `json:"homepage,omitempty"`
	Components   PluginComponentCounts `json:"components"`
	SourcePath   string                `json:"sourcePath"`
}

// PluginComponentCounts summarises what a plugin ships.
type PluginComponentCounts struct {
	Skills   int `json:"skills"`
	Agents   int `json:"agents"`
	Commands int `json:"commands"`
	Hooks    int `json:"hooks"`
	MCP      int `json:"mcp"`
}

// Marketplace is a known plugin marketplace.
type Marketplace struct {
	Name            string   `json:"name"`
	SourceType      string   `json:"sourceType"`
	Repo            string   `json:"repo,omitempty"`
	URL             string   `json:"url,omitempty"`
	InstallLocation string   `json:"installLocation,omitempty"`
	LastUpdated     string   `json:"lastUpdated,omitempty"`
	PluginNames     []string `json:"pluginNames,omitempty"`
	SourcePath      string   `json:"sourcePath"`
}

// Skill is a single skill discovered from a SKILL.md file.
type Skill struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Source       Source         `json:"source"`
	Path         string         `json:"path"`
	AllowedTools string         `json:"allowedTools,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// Agent is a subagent definition (agents/*.md).
type Agent struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Model       string `json:"model,omitempty"`
	Tools       string `json:"tools,omitempty"`
	Source      Source `json:"source"`
	Path        string `json:"path"`
}

// Command is a slash command definition (commands/*.md).
type Command struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      Source `json:"source"`
	Path        string `json:"path"`
}

// Hook is one configured hook entry.
type Hook struct {
	Event      string `json:"event"` // PreToolUse, PostToolUse, Stop, ...
	Matcher    string `json:"matcher,omitempty"`
	Type       string `json:"type"` // command
	Command    string `json:"command,omitempty"`
	Source     Source `json:"source"`
	SourcePath string `json:"sourcePath"`
}

// MCPServer is a configured MCP server.
type MCPServer struct {
	Name       string            `json:"name"`
	Scope      string            `json:"scope"`     // global | project:<path> | mcp-file
	Transport  string            `json:"transport"` // stdio | sse | http
	Command    string            `json:"command,omitempty"`
	Args       []string          `json:"args,omitempty"`
	URL        string            `json:"url,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	SourcePath string            `json:"sourcePath"`
}

// SettingsBundle exposes each settings layer plus a shallow merge.
type SettingsBundle struct {
	User    map[string]any `json:"user,omitempty"`
	Project map[string]any `json:"project,omitempty"`
	Local   map[string]any `json:"local,omitempty"`
	Merged  map[string]any `json:"merged"`
	Errors  []string       `json:"errors,omitempty"`
}

// Project is a directory under ~/.claude/projects.
type Project struct {
	ID           string `json:"id"`   // encoded dir name
	Path         string `json:"path"` // decoded filesystem path guess
	Sessions     int    `json:"sessions"`
	TotalBytes   int64  `json:"totalBytes"`
	LastModified string `json:"lastModified,omitempty"`
	HasMemory    bool   `json:"hasMemory"`
}

// Session is one transcript file's metadata (no transcript content).
type Session struct {
	ID         string `json:"id"`
	Bytes      int64  `json:"bytes"`
	ModifiedAt string `json:"modifiedAt"`
}

// Overview is the aggregated dashboard summary.
type Overview struct {
	ClaudeDir   string         `json:"claudeDir"`
	ProjectDir  string         `json:"projectDir,omitempty"`
	Counts      map[string]int `json:"counts"`
	GeneratedAt string         `json:"generatedAt"`
	Errors      []string       `json:"errors,omitempty"`
}
