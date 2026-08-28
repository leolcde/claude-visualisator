import { ref } from 'vue'

const BASE = ''

export async function apiGet(path) {
  const res = await fetch(BASE + path)
  if (!res.ok) throw new Error(`${path} → ${res.status}`)
  return res.json()
}

/**
 * useResource(path) — reactive loader for a JSON endpoint.
 * Returns { data, loading, error, reload }.
 */
export function useResource(path) {
  const data = ref(null)
  const loading = ref(true)
  const error = ref('')

  async function reload() {
    loading.value = true
    error.value = ''
    try {
      data.value = await apiGet(path)
    } catch (e) {
      error.value = String(e.message || e)
    } finally {
      loading.value = false
    }
  }

  reload()
  return { data, loading, error, reload }
}
