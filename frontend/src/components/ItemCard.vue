<script setup>
import { computed } from 'vue'

const props = defineProps({ item: Object, accessors: Object })

const a = props.accessors
const badges = computed(() => (a.badges?.(props.item) || []).filter(Boolean))
const meta = computed(() => (a.meta?.(props.item) || []).filter(Boolean))
const path = computed(() => a.path?.(props.item) || '')
</script>

<template>
  <article class="card item">
    <div class="item-head">
      <h3 class="item-title">{{ a.title(item) }}</h3>
      <div v-if="badges.length" class="badges">
        <span
          v-for="(b, i) in badges"
          :key="i"
          class="chip"
          :class="{ 'chip--accent': b.kind === 'accent', muted: b.muted }"
        >{{ b.text }}</span>
      </div>
    </div>

    <p
      v-if="a.subtitle(item)"
      class="item-sub"
      :class="{ mono: a.subtitleMono }"
    >{{ a.subtitle(item) }}</p>

    <div v-if="meta.length" class="item-meta">
      <span v-for="(m, i) in meta" :key="i">{{ m }}</span>
    </div>

    <p v-if="path" class="item-path mono">{{ path }}</p>
  </article>
</template>

<style scoped>
.item {
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: box-shadow 0.15s, transform 0.15s;
}
.item:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-1px);
}

.item-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.item-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: -0.02em;
}
.badges {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.chip.muted {
  opacity: 0.55;
}

.item-sub {
  margin: 0;
  color: var(--text-2);
  font-size: 13.5px;
  line-height: 1.55;
}
.item-sub.mono {
  font-size: 12px;
  color: var(--text-2);
  word-break: break-all;
}

.item-meta {
  display: flex;
  gap: 14px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--text-3);
}

.item-path {
  color: var(--text-3);
  word-break: break-all;
  padding-top: 2px;
  border-top: 1px solid var(--border);
  margin-top: 2px;
}
</style>
