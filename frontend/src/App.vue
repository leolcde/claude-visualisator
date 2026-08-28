<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Sidebar from './components/Sidebar.vue'
import Overview from './views/Overview.vue'
import Settings from './views/Settings.vue'
import ListView from './views/ListView.vue'
import { sectionById } from './lib/sections.js'
import { useResource } from './lib/api.js'

const route = ref(parseHash())
function parseHash() {
  return (location.hash.replace(/^#\/?/, '') || 'overview').split('/')[0]
}
function onHash() {
  route.value = parseHash()
  document.querySelector('main')?.scrollTo(0, 0)
}
onMounted(() => window.addEventListener('hashchange', onHash))
onUnmounted(() => window.removeEventListener('hashchange', onHash))

const section = computed(() => sectionById(route.value))

// counts for the sidebar badges
const { data: overview } = useResource('/api/overview')
const counts = computed(() => overview.value?.counts || null)

const view = computed(() => {
  if (section.value.component === 'Overview') return Overview
  if (section.value.component === 'Settings') return Settings
  return ListView
})
</script>

<template>
  <div class="shell">
    <Sidebar :current="section.id" :counts="counts" />
    <main>
      <div class="content">
        <component :is="view" :section="section" :key="section.id" />
      </div>
    </main>
  </div>
</template>

<style scoped>
.shell {
  min-height: 100svh;
}
main {
  margin-left: var(--sidebar-w);
  min-height: 100svh;
}
.content {
  max-width: 1080px;
  margin: 0 auto;
  padding: 44px 40px 80px;
}

@media (max-width: 820px) {
  main {
    margin-left: 0;
  }
  .content {
    padding: 28px 20px 60px;
  }
}
</style>
