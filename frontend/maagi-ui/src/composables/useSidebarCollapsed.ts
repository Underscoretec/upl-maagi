import { ref } from 'vue'

/**
 * Shared, persisted sidebar collapse state (module singleton).
 * When collapsed, the desktop sidebar shrinks to an icon-only rail.
 */
const STORAGE_KEY = 'maagi.sidebar.collapsed'

function readInitial(): boolean {
  try {
    return localStorage.getItem(STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

const collapsed = ref(readInitial())

function persist(value: boolean) {
  try {
    localStorage.setItem(STORAGE_KEY, value ? '1' : '0')
  } catch {
    /* ignore storage errors (private mode, etc.) */
  }
}

export function useSidebarCollapsed() {
  function toggle() {
    collapsed.value = !collapsed.value
    persist(collapsed.value)
  }
  function set(value: boolean) {
    collapsed.value = value
    persist(value)
  }
  return { collapsed, toggle, set }
}
