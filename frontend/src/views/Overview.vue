<script setup>
import { computed } from 'vue'
import { useResource } from '../lib/api.js'
import { formatDate } from '../lib/sections.js'

const { data, loading, error } = useResource('/api/overview')

const TILES = [
  { key: 'plugins', label: 'Plugins', to: 'plugins', sub: (c) => `${c.pluginsEnabled ?? 0} enabled` },
  { key: 'skills', label: 'Skills', to: 'skills' },
  { key: 'mcpServers', label: 'MCP Servers', to: 'mcp' },
  { key: 'agents', label: 'Agents', to: 'agents' },
  { key: 'commands', label: 'Commands', to: 'commands' },
  { key: 'hooks', label: 'Hooks', to: 'hooks' },
  { key: 'marketplaces', label: 'Marketplaces', to: 'marketplaces' },
  { key: 'projects', label: 'Projects', to: 'projects', sub: (c) => `${c.sessions ?? 0} sessions` },
]

const counts = computed(() => data.value?.counts || {})
const errs = computed(() => data.value?.errors || [])
</script>

<template>
  <section>
    <header class="head">
      <h1>Overview</h1>
      <p v-if="data" class="count">
        {{ data.claudeDir }} · {{ formatDate(data.generatedAt) }}
      </p>
    </header>

    <p v-if="error" class="empty">
      Backend unreachable — run <code class="mono">go run ./cmd/server</code> in <code class="mono">backend/</code>.
    </p>

    <div class="tiles">
      <a
        v-for="t in TILES"
        :key="t.key"
        :href="`#/${t.to}`"
        class="card tile"
        :class="{ loading }"
      >
        <span class="tile-value">{{ loading ? '—' : (counts[t.key] ?? 0) }}</span>
        <span class="tile-label">{{ t.label }}</span>
        <span v-if="t.sub && !loading" class="tile-sub">{{ t.sub(counts) }}</span>
      </a>
    </div>

    <div v-if="errs.length" class="warn card">
      {{ errs.length }} scan warning(s) — see individual sections.
    </div>
  </section>
</template>

<style scoped>
.head {
  margin-bottom: 24px;
}
h1 {
  margin: 0;
  font-size: 26px;
  font-weight: 650;
  letter-spacing: -0.03em;
}
.count {
  margin: 4px 0 0;
  color: var(--text-3);
  font-size: 12px;
}

.tiles {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
}

.tile {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 20px;
  text-decoration: none;
  color: var(--text);
  transition: box-shadow 0.15s, transform 0.15s;
}
.tile:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}
.tile-value {
  font-size: 34px;
  font-weight: 600;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}
.tile-label {
  font-size: 13.5px;
  font-weight: 550;
  color: var(--text-2);
}
.tile-sub {
  font-size: 12px;
  color: var(--text-3);
}

.warn {
  margin-top: 16px;
  padding: 12px 16px;
  font-size: 12.5px;
  color: var(--text-2);
}
.empty {
  color: var(--text-3);
  padding: 20px 0 28px;
}
</style>
