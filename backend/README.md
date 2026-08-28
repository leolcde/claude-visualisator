# claude-visualisator — backend

Read-only JSON API over your local Claude Code configuration (`~/.claude`).
Feeds the dashboard frontend. Never writes to any config file.

## Run

```bash
go run ./cmd/server                       # listens on 127.0.0.1:7777
go run ./cmd/server --addr :9000
go run ./cmd/server --claude-dir /path     # override ~/.claude
go run ./cmd/server --claude-json /path    # override ~/.claude.json
go run ./cmd/server --project-dir /repo    # override detected project dir
```

Absolute plugin paths recorded in `installed_plugins.json` are automatically
rebased onto `--claude-dir`, so the scan works when `~/.claude` is mounted
elsewhere (e.g. in Docker).

## Endpoints

| Method & path | Returns |
|---|---|
| `GET /healthz` | `{"status":"ok"}` |
| `GET /api/overview` | aggregated counts for every domain |
| `GET /api/plugins` | installed plugins + versions, enabled state, component counts |
| `GET /api/marketplaces` | known marketplaces + their plugin catalog |
| `GET /api/skills?scope=plugin\|user\|project` | every `SKILL.md` (frontmatter) |
| `GET /api/agents` | subagent definitions (`agents/*.md`) |
| `GET /api/commands` | slash commands (`commands/**/*.md`) |
| `GET /api/hooks` | hooks flattened from every settings layer |
| `GET /api/mcp` | MCP servers: global, per-project, `.mcp.json`, plugin-provided |
| `GET /api/settings` | `{user, project, local, merged}` settings |
| `GET /api/projects` | `~/.claude/projects` dirs with session metadata |
| `GET /api/projects/{id}/sessions` | per-transcript metadata (no content) |

List endpoints return `{"items": [...], "errors": [...]}`. A missing or
malformed file adds a string to `errors`; it never fails the request.

## Data sources

- `~/.claude/plugins/{installed_plugins,known_marketplaces}.json`
- `~/.claude/plugins/cache/**` — plugin trees (`plugin.json`, `skills/`, `agents/`, `commands/`, `.mcp.json`)
- `~/.claude/plugins/marketplaces/**/.claude-plugin/marketplace.json`
- `~/.claude/settings.json`, `<project>/.claude/settings{,.local}.json`
- `~/.claude.json` (`mcpServers`, `projects.*.mcpServers`), `<project>/.mcp.json`
- `~/.claude/{skills,agents,commands}/`
- `~/.claude/projects/*/` — transcript file sizes/timestamps only

## Layout

```
cmd/server        entrypoint, flags, graceful shutdown
internal/paths    resolves ~/.claude and project locations
internal/model    JSON structs
internal/scanner  one file per domain, all tolerant of missing files
internal/api      GET handlers + permissive localhost CORS
```

## Test

```bash
go test ./...
```
