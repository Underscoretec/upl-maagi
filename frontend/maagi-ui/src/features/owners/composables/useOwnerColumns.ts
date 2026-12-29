import { computed, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import {
  columnsStorageKey,
  defaultColumnPrefs,
  displayedColumns,
  loadColumnPrefs,
  saveColumnPrefs,
  type ColumnPrefs,
} from '../utils/ownerDirectory'

/** The saved column layout of the owners list, kept per agency and user. */
export function useOwnerColumns() {
  const auth = useAuthStore()
  const key = computed(() => {
    const u = auth.user as { id?: string; tenantId?: string } | null
    return columnsStorageKey(u?.tenantId, u?.id)
  })
  const prefs = ref<ColumnPrefs>(loadColumnPrefs(key.value))

  /** Reloads when the agency or user changes (switching agency never shows the other one's layout). */
  function reload() {
    prefs.value = loadColumnPrefs(key.value)
  }
  function save(next: ColumnPrefs) {
    saveColumnPrefs(key.value, next)
    prefs.value = loadColumnPrefs(key.value)
  }
  const shown = computed(() => displayedColumns(prefs.value))
  return { prefs, shown, key, save, reload, defaults: defaultColumnPrefs }
}
