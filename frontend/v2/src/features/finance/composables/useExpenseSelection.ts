import { computed, shallowRef, watch, type Ref } from 'vue'

import type { ApiExpense } from '@/features/owners/types'

/**
 * Which drafts on the shown page are ticked. Only drafts can be (only they can
 * be deleted), and only rows on screen count: a new filter or page starts
 * empty, so nothing out of sight is ever deleted.
 */
export function useExpenseSelection(rows: Ref<ApiExpense[]>, listKey: () => string) {
  const ids = shallowRef<ReadonlySet<string>>(new Set())
  const drafts = computed(() => rows.value.filter((row) => row.status === 'draft'))
  const selected = computed(() => drafts.value.filter((row) => ids.value.has(row.id)))

  function toggle(id: string, on: boolean) {
    const next = new Set(ids.value)
    if (on) next.add(id)
    else next.delete(id)
    ids.value = next
  }
  function toggleAll(on: boolean) {
    ids.value = new Set(on ? drafts.value.map((row) => row.id) : [])
  }
  const clear = () => toggleAll(false)

  watch(listKey, clear)

  return { drafts, selected, toggle, toggleAll, clear }
}
