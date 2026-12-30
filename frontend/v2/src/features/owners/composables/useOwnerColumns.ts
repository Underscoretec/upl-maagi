import { computed, ref, watch } from 'vue'

import { useAuthStore } from '@/features/auth/store'
import { defaultColumnPrefs, sanitizeColumnPrefs, type OwnerColumnPrefs } from '../columns'

/**
 * The owners table's column choice, kept in this browser per agency and user
 * (so nothing carries over between them). Storage can be unavailable: the
 * choice then lasts until the page is closed.
 */
export function useOwnerColumns() {
  const auth = useAuthStore()
  const key = computed(
    () => `maagi.v2.owners.columns:${auth.user?.agencyId ?? 'none'}:${auth.user?.id ?? 'none'}`,
  )
  const prefs = ref<OwnerColumnPrefs>(load(key.value))
  watch(key, (next) => (prefs.value = load(next)))

  function save(next: OwnerColumnPrefs) {
    prefs.value = sanitizeColumnPrefs(next)
    try {
      localStorage.setItem(key.value, JSON.stringify(prefs.value))
    } catch {
      /* storage unavailable */
    }
  }
  return { prefs, save, reset: () => save(defaultColumnPrefs()) }
}

function load(key: string): OwnerColumnPrefs {
  try {
    const text = localStorage.getItem(key)
    return text ? sanitizeColumnPrefs(JSON.parse(text)) : defaultColumnPrefs()
  } catch {
    return defaultColumnPrefs()
  }
}
