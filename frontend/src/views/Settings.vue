<script setup>
import { computed, ref } from 'vue'
import { useResource } from '../lib/api.js'

const { data, loading, error } = useResource('/api/settings')

const tab = ref('merged')
const TABS = ['merged', 'user', 'project', 'local']

const available = computed(() =>
  TABS.filter((t) => data.value && data.value[t] && Object.keys(data.value[t]).length)
)

const pretty = computed(() => {
  const obj = data.value?.[tab.value]
  return obj ? JSON.stringify(obj, null, 2) : null
})
</script>

<template>
  <section>
    <header class="head">
      <h1>Settings</h1>
      <p class="count">merged = local › project › user</p>
    </header>

    <p v-if="error" class="empty">Backend unreachable.</p>
    <p v-else-if="loading" class="empty">Loading…</p>

    <template v-else>
      <div class="tabs">
        <button
          v-for="t in TABS"
          :key="t"
          class="tab"
          :class="{ active: tab === t }"
          :disabled="t !== 'merged' && !available.includes(t)"
          @click="tab = t"
        >{{ t }}</button>
      </div>

      <pre v-if="pretty" class="card code mono">{{ pretty }}</pre>
      <p v-else class="empty">No <code class="mono">{{ tab }}</code> settings.</p>

      <div v-if="data?.errors?.length" class="warn card">
        <p v-for="(e, i) in data.errors" :key="i" class="mono">{{ e }}</p>
      </div>
    </template>
  </section>
</template>

<style scoped>
.head {
  margin-bottom: 22px;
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

.tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 16px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 999px;
  padding: 3px;
  width: fit-content;
}
.tab {
  border: 0;
  background: transparent;
  color: var(--text-2);
  font: inherit;
  font-size: 12.5px;
  font-weight: 500;
  padding: 5px 14px;
  border-radius: 999px;
  cursor: pointer;
  text-transform: capitalize;
}
.tab.active {
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}
.tab:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.code {
  margin: 0;
  padding: 18px 20px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.65;
  color: var(--text);
  max-height: 70vh;
  white-space: pre;
}

.warn {
  margin-top: 14px;
  padding: 12px 16px;
  font-size: 12px;
  color: var(--text-2);
}
.warn p {
  margin: 2px 0;
}
.empty {
  color: var(--text-3);
  padding: 20px 0;
}
</style>
