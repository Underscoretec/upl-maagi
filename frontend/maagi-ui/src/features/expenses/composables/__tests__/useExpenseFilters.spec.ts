import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'

// --- Mock vue-router before importing the composable ---
const mockQuery = ref<Record<string, string>>({})
const mockReplace = vi.fn()

vi.mock('vue-router', () => ({
  useRoute: () => ({ query: mockQuery.value }),
  useRouter: () => ({ replace: mockReplace }),
}))

import { useExpenseFilters } from '../useExpenseFilters'

describe('useExpenseFilters', () => {
  beforeEach(() => {
    mockQuery.value = {}
    mockReplace.mockReset()
  })

  it('starts with empty filters', () => {
    const { filters } = useExpenseFilters()
    expect(filters.value).toEqual({})
  })

  it('setFilter updates the filter object', () => {
    const { filters, setFilter } = useExpenseFilters()
    setFilter('category', 'maintenance')
    expect(filters.value.category).toBe('maintenance')
  })

  it('clearFilters resets to empty', () => {
    const { filters, setFilter, clearFilters } = useExpenseFilters()
    setFilter('category', 'maintenance')
    setFilter('status', 'draft')
    clearFilters()
    expect(filters.value).toEqual({})
  })

  it('clearFilters calls router.replace with empty query', () => {
    const { clearFilters } = useExpenseFilters()
    clearFilters()
    expect(mockReplace).toHaveBeenCalledWith({ query: {} })
  })

  it('setFilter with non-search key calls router.replace immediately', () => {
    const { setFilter } = useExpenseFilters()
    setFilter('status', 'approved')
    expect(mockReplace).toHaveBeenCalledTimes(1)
  })
})
