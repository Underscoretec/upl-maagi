import { computed, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import { getExpenseFigures } from '@/features/owners/api'
import { EXPENSE_BEARER_TYPES, EXPENSE_CATEGORIES, EXPENSE_STATUSES } from '@/features/owners/types'
import { EXPENSE_PAGE_SIZES, EXPENSES_PAGE_SIZE, financeKeys, listExpenses } from '../api'
import type { ExpenseListFilters } from '../types'
import type { ExpenseStatus } from '@/features/owners/types'

export type ExpenseFilterName = 'status' | 'category' | 'bearer' | 'from' | 'to' | 'q'

const first = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')

function oneOf<T extends string>(value: string, allowed: readonly T[]): T | undefined {
  return allowed.includes(value as T) ? (value as T) : undefined
}

/** A real YYYY-MM-DD day, else undefined. */
function day(value: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined
  const date = new Date(`${value}T00:00:00Z`)
  return !Number.isNaN(date.getTime()) && date.toISOString().startsWith(value) ? value : undefined
}

/**
 * The Finance expenses list: the filters and the page live in the URL (unknown
 * values are ignored), the SERVER applies them, and the four figures are the
 * agency's. Both are asked again each time the page is opened, because an
 * expense can be changed from an owner's page.
 */
export function useExpenseList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed<ExpenseListFilters>(() => {
    const q = route.query
    const page = Math.floor(Number(first(q.page)))
    const size = Number(first(q.size))
    return {
      pageSize: EXPENSE_PAGE_SIZES.find((n) => n === size) ?? EXPENSES_PAGE_SIZE,
      page: Number.isSafeInteger(page) && page > 1 ? page : 1,
      status: oneOf(first(q.status), EXPENSE_STATUSES),
      category: oneOf(first(q.category), EXPENSE_CATEGORIES),
      bearerType: oneOf(first(q.bearer), EXPENSE_BEARER_TYPES),
      incurredFrom: day(first(q.from)),
      incurredTo: day(first(q.to)),
      search: first(q.q).trim().slice(0, 100) || undefined,
    }
  })
  const narrowed = computed(() => {
    const { page: _page, pageSize: _size, ...rest } = filters.value
    return Object.values(rest).some(Boolean)
  })
  /** A start after the end finds nothing: it is not sent, and the page says why. */
  const badRange = computed(() => {
    const { incurredFrom, incurredTo } = filters.value
    return !!incurredFrom && !!incurredTo && incurredFrom > incurredTo
  })

  function replaceQuery(
    patch: Partial<Record<ExpenseFilterName | 'page' | 'size', string | undefined>>,
  ) {
    void router.replace({ query: { ...route.query, ...patch } })
  }
  /** A new filter starts again from page 1. */
  function setFilter(name: ExpenseFilterName, value: string | null) {
    replaceQuery({ [name]: value || undefined, page: undefined })
  }
  function setPage(page: number) {
    replaceQuery({ page: page > 1 ? String(page) : undefined })
  }
  function setPageSize(size: number) {
    replaceQuery({ size: size === EXPENSES_PAGE_SIZE ? undefined : String(size), page: undefined })
  }
  function clearPeriod() {
    replaceQuery({ from: undefined, to: undefined, page: undefined })
  }
  /** The rows behind a figure: that status (or everything), with no other filter. */
  function showStatus(status?: ExpenseStatus) {
    replaceQuery({
      status,
      category: undefined,
      bearer: undefined,
      from: undefined,
      to: undefined,
      q: undefined,
      page: undefined,
    })
  }
  const clearFilters = () => showStatus()

  // No placeholder data: the rows of one filter are never shown under another.
  const list = useQuery({
    queryKey: computed(() => financeKeys.expenseList(filters.value)),
    queryFn: ({ signal }) => listExpenses(filters.value, signal),
    enabled: computed(() => !badRange.value),
    refetchOnMount: 'always',
  })
  const figures = useQuery({
    queryKey: financeKeys.expenseFigures(),
    queryFn: ({ signal }) => getExpenseFigures(signal),
    refetchOnMount: 'always',
  })

  // A page past the end (an old link, or rows gone since): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.total > 0 && filters.value.page > data.totalPages) setPage(data.totalPages)
    },
  )

  return {
    filters,
    narrowed,
    badRange,
    list,
    figures,
    setFilter,
    setPage,
    setPageSize,
    showStatus,
    clearPeriod,
    clearFilters,
  }
}
