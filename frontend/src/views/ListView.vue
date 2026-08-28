<script setup>
import { computed, ref, watch } from 'vue'
import { useResource } from '../lib/api.js'
import ItemCard from '../components/ItemCard.vue'
import Icon from '../components/Icon.vue'

const props = defineProps({ section: Object })

const query = ref('')
const scope = ref('all')

const endpoint = computed(() => {
  const base = props.section.endpoint
  return scope.value === 'all' ? base : `${base}?scope=${scope.value}`
})

const resource = ref(useResource(endpoint.value))
watch(endpoint, (e) => {
  resource.value = useResource(e)
})
// reset local state when switching section
watch(
  () => props.section.id,
  () => {
    query.value = ''
    scope.value = 'all'
  }
)

const items = computed(() => resource.value.data?.items || [])
const errors = computed(() => resource.value.data?.errors || [])

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return items.value
  const a = props.section.accessors
  return items.value.filter((it) => {
    const hay = [
      a.title(it),
      a.subtitle?.(it),
      (a.badges?.(it) || []).filter(Boolean).map((b) => b.text).join(' '),
      a.path?.(it),
    ]
      .join(' ')
      .toLowerCase()
    return hay.includes(q)
  })
})
</script>

<template>
  <section>
    <header class="head">
      <div>
        <h1>{{ section.label }}</h1>
        <p class="count">
          {{ filtered.length }}
          <template v-if="filtered.length !== items.length">
            / {{ items.length }}
          </template>
          <template v-else>item{{ items.length === 1 ? '' : 's' }}</template>
        </p>
      </div>

      <div class="search">
        <Icon name="search" :size="15" class="search-icon" />
        <input
          v-model="query"
          class="field"
          type="search"
          :placeholder="`Search ${section.label.toLowerCase()}…`"
        />
      </div>
    </header>

    <div v-if="section.scopes" class="tabs">
      <button
        v-for="s in ['all', ...section.scopes]"
        :key="s"
        class="tab"
        :class="{ active: scope === s }"
        @click="scope = s"
      >{{ s }}</button>
    </div>

    <div v-if="errors.length" class="errors card">
      <Icon name="alert" :size="15" />
      <div>
        <strong>{{ errors.length }} scan warning(s)</strong>
        <ul>
          <li v-for="(e, i) in errors" :key="i" class="mono">{{ e }}</li>
        </ul>
      </div>
    </div>

    <div v-if="resource.loading" class="grid">
      <div v-for="n in 6" :key="n" class="card skeleton" />
    </div>

    <p v-else-if="resource.error" class="empty">
      Could not reach the backend — is <code class="mono">go run ./cmd/server</code> running?
    </p>

    <p v-else-if="!filtered.length" class="empty">Nothing here.</p>

    <transition-group v-else name="fade" tag="div" class="grid">
      <ItemCard
        v-for="(it, i) in filtered"
        :key="section.accessors.title(it) + i"
        :item="it"
        :accessors="section.accessors"
      />
    </transition-group>
  </section>
</template>

<style scoped>
.head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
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
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}
.search {
  position: relative;
  width: min(320px, 100%);
}
.search-icon {
  position: absolute;
  left: 13px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--text-3);
  pointer-events: none;
}

.tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 20px;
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
  transition: background 0.12s, color 0.12s;
}
.tab.active {
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow-sm);
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}

.skeleton {
  height: 104px;
  animation: pulse 1.4s ease-in-out infinite;
}
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

.empty {
  color: var(--text-3);
  padding: 40px 0;
  text-align: center;
}

.errors {
  display: flex;
  gap: 10px;
  padding: 12px 14px;
  margin-bottom: 16px;
  color: var(--text-2);
  font-size: 12.5px;
}
.errors :deep(svg) {
  color: #ff9f0a;
  flex-shrink: 0;
  margin-top: 2px;
}
.errors ul {
  margin: 4px 0 0;
  padding-left: 16px;
}
</style>
