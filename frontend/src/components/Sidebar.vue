<script setup>
import Icon from './Icon.vue'
import { SECTIONS } from '../lib/sections.js'

defineProps({ current: String, counts: Object })

const COUNT_KEY = {
  plugins: 'plugins',
  marketplaces: 'marketplaces',
  skills: 'skills',
  agents: 'agents',
  commands: 'commands',
  hooks: 'hooks',
  mcp: 'mcpServers',
  projects: 'projects',
}

function countFor(id, counts) {
  const k = COUNT_KEY[id]
  return counts && k != null ? counts[k] : null
}
</script>

<template>
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-dot" />
      <span>Claude&nbsp;Visualisator</span>
    </div>

    <nav>
      <a
        v-for="s in SECTIONS"
        :key="s.id"
        :href="`#/${s.id}`"
        class="nav-item"
        :class="{ active: current === s.id }"
      >
        <Icon :name="s.icon" :size="17" />
        <span class="nav-label">{{ s.label }}</span>
        <span v-if="countFor(s.id, counts) != null" class="nav-count">
          {{ countFor(s.id, counts) }}
        </span>
      </a>
    </nav>

    <div class="sidebar-foot mono">local · read-only</div>
  </aside>
</template>

<style scoped>
.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  width: var(--sidebar-w);
  padding: 22px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  background: var(--surface-2);
  border-right: 1px solid var(--border);
}

.brand {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 6px 10px 16px;
  font-weight: 600;
  font-size: 14px;
  letter-spacing: -0.02em;
}
.brand-dot {
  width: 18px;
  height: 18px;
  border-radius: 6px;
  background: linear-gradient(150deg, var(--accent), #64d2ff);
  box-shadow: var(--shadow-sm);
}

nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 10px;
  color: var(--text-2);
  text-decoration: none;
  font-size: 13.5px;
  font-weight: 500;
  transition: background 0.12s, color 0.12s;
}
.nav-item:hover {
  background: var(--border);
  color: var(--text);
}
.nav-item.active {
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.nav-item.active :deep(svg) {
  color: var(--accent);
}
.nav-label {
  flex: 1;
}
.nav-count {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-3);
  font-variant-numeric: tabular-nums;
}

.sidebar-foot {
  padding: 10px;
  color: var(--text-3);
}

@media (max-width: 820px) {
  .sidebar {
    position: static;
    width: 100%;
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
    padding: 12px;
  }
  nav {
    flex-direction: row;
    flex-wrap: wrap;
    flex: 1 1 100%;
  }
  .nav-label {
    flex: none;
  }
  .sidebar-foot {
    display: none;
  }
}
</style>
