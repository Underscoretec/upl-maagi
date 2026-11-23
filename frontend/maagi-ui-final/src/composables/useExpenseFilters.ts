/**
 * Manages URL ↔ expense filter state synchronisation with debounced text search.
 */
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type {
  ExpenseFilter,
  ExpenseCategory,
  ExpenseBearerType,
  ExpenseStatus,
} from '@/types/expense'

let debounceTimer: ReturnType<typeof setTimeout> | null = null

export function useExpenseFilters() {
  const route = useRoute()
  const router = useRouter()

  const filters = ref<ExpenseFilter>({})

  function readFromUrl(): ExpenseFilter {
    const q = route.query
    return {
      search: (q.search as string) || undefined,
      category: (q.category as ExpenseCategory) || undefined,
      bearer_type: (q.bearer_type as ExpenseBearerType) || undefined,
      status: (q.status as ExpenseStatus) || undefined,
      property_id: (q.property_id as string) || undefined,
      vendor_id: (q.vendor_id as string) || undefined,
      date_from: (q.date_from as string) || undefined,
      date_to: (q.date_to as string) || undefined,
      amount_min: q.amount_min ? Number(q.amount_min) : undefined,
      amount_max: q.amount_max ? Number(q.amount_max) : undefined,
    }
  }

  function pushToUrl(f: ExpenseFilter) {
    const query: Record<string, string> = {}
    if (f.search) query.search = f.search
    if (f.category) query.category = f.category
    if (f.bearer_type) query.bearer_type = f.bearer_type
    if (f.status) query.status = f.status
    if (f.property_id) query.property_id = f.property_id
    if (f.vendor_id) query.vendor_id = f.vendor_id
    if (f.date_from) query.date_from = f.date_from
    if (f.date_to) query.date_to = f.date_to
    if (f.amount_min != null) query.amount_min = String(f.amount_min)
    if (f.amount_max != null) query.amount_max = String(f.amount_max)

    router.replace({ query })
  }

  onMounted(() => {
    filters.value = readFromUrl()
  })

  function setFilter<K extends keyof ExpenseFilter>(key: K, value: ExpenseFilter[K]) {
    if (key === 'search') {
      // Debounce text search to avoid spamming the URL/API
      if (debounceTimer) clearTimeout(debounceTimer)
      debounceTimer = setTimeout(() => {
        filters.value = { ...filters.value, [key]: value }
        pushToUrl(filters.value)
      }, 300)
    } else {
      filters.value = { ...filters.value, [key]: value }
      pushToUrl(filters.value)
    }
  }

  function clearFilters() {
    filters.value = {}
    router.replace({ query: {} })
  }

  // Keep filters in sync if the user navigates via browser buttons
  watch(
    () => route.query,
    () => {
      filters.value = readFromUrl()
    },
    { deep: true },
  )

  return {
    filters,
    setFilter,
    clearFilters,
  }
}
