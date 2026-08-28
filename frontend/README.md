# claude-visualisator — frontend

Vue 3 + Vite + Tailwind 4. Clean, Apple-flavoured dashboard for the local
Claude Code setup. Talks to the Go backend over `/api` (proxied in dev).

## Run

```bash
# terminal 1 — backend
cd ../backend && go run ./cmd/server --project-dir "$(cd .. && pwd)"

# terminal 2 — frontend
npm install
npm run dev            # http://localhost:5173
```

`npm run build` → static bundle in `dist/`. In production, serve `dist/`
behind a reverse proxy that forwards `/api` to the backend (default
`127.0.0.1:7777`).

## Structure

```
src/lib/api.js        fetch wrapper + useResource() reactive loader
src/lib/sections.js   single source of truth: every section + how to render its items
src/components/       Sidebar, Icon, ItemCard
src/views/            Overview (stat tiles), ListView (generic, data-driven), Settings
src/App.vue           hash-router (#/skills …) + sidebar layout
```

Adding a section = one entry in `src/lib/sections.js`. `ListView` renders
any endpoint from its `accessors` (title / subtitle / badges / meta / path).

Light & dark follow the OS (`prefers-color-scheme`); tokens in `src/style.css`.
