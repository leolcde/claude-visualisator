# claude-visualisator

A small, read-only dashboard for your local Claude Code setup — plugins,
marketplaces, skills, agents, commands, hooks, MCP servers, settings and
projects, all scanned straight from `~/.claude`.

- **`backend/`** — Go JSON API (read-only, never writes config). [details](backend/README.md)
- **`frontend/`** — Vue 3 + Vite dashboard, clean Apple-ish UI. [details](frontend/README.md)

## Run everything with Docker

```bash
docker compose up --build
```

Then open **http://localhost:8080**.

`~/.claude` and `~/.claude.json` are mounted **read-only**; the repo itself is
mounted so project-scoped settings and `.mcp.json` are picked up. Override
paths/port via a `.env` file (see `.env.example`).

### A note on privacy

Everything stays on your machine. The backend only reads local files and the
server is bound to `127.0.0.1`. Nothing is sent anywhere.

`/api/settings` and `/api/mcp` return your settings verbatim, which **may
include API keys, tokens or env values** you've put in `settings.json` or
MCP server configs. Keep the port on localhost and don't expose it.

## Run locally without Docker

```bash
# terminal 1
cd backend  && go run ./cmd/server --project-dir "$(cd .. && pwd)"

# terminal 2
cd frontend && npm install && npm run dev     # http://localhost:5173
```

## License

MIT — see [LICENSE](LICENSE).
