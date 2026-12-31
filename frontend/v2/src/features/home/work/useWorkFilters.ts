import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { PRIORITIES, SCOPES, type Scope } from './types'
import { WORK_GROUPS } from './display'

/** The queue's tab, filters and page, kept in the URL. A value it does not know is ignored. */
export function useWorkFilters() {
  const route = useRoute()
  const router = useRouter()

  const text = (key: string) => (typeof route.query[key] === 'string' ? route.query[key] : '')
  const oneOf = <T extends string>(key: string, values: readonly T[]) =>
    values.find((value) => value === text(key))

  const scope = computed<Scope>(() => oneOf('scope', SCOPES) ?? 'mine')
  const filters = computed(() => ({
    type: oneOf('type', WORK_GROUPS) ?? '',
    priority: oneOf('priority', PRIORITIES) ?? '',
    search: text('q'),
  }))
  const page = computed(() => Math.max(1, Math.trunc(Number(text('page'))) || 1))

  /** Changing the tab or a filter goes back to the first page. */
  function set(patch: Record<string, string | null>) {
    const query = { ...route.query, page: null, ...patch }
    void router.replace({
      query: Object.fromEntries(Object.entries(query).filter(([, value]) => value)),
    })
  }

  return {
    scope,
    filters,
    page,
    set,
    setPage: (value: number) => set({ page: value > 1 ? String(value) : null }),
    clear: () => set({ type: null, priority: null, q: null }),
  }
}
