/**
 * Disbursements Pinia store — list, current item, KPIs, filters, pagination.
 *
 * Conventions:
 *   - Actions never throw; they record the error on `error` and return null
 *     on failure so callers can branch without try/catch.
 *   - `error` carries the backend error CODE when available (e.g.
 *     "DISBURSEMENT_NOT_FOUND") so components can map it to an i18n key.
 *   - `setFilter` resets to page 1 unless the patch explicitly sets `page`
 *     (filter changes restart pagination; a paginate call lands on the page).
 *   - `transition` and `updateDraft` replace the item in `items` immutably so
 *     `<Transition>` and other reactive watchers fire reliably.
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  disbursementApi,
  type Disbursement,
  type DisbursementFilters,
  type DisbursementKPIs,
  type CreateDisbursementInput,
  type TransitionInput,
  type TransitionAction,
  type DraftEditInput,
} from '@/services/disbursementApi'

export type { Disbursement, DisbursementFilters, DisbursementKPIs }

const DEFAULT_FILTERS: DisbursementFilters = {
  page: 1,
  page_size: 25,
}

export interface DisbursementPagination {
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export const useDisbursementsStore = defineStore('disbursements', () => {
  const items = ref<Disbursement[]>([])
  const currentDisbursement = ref<Disbursement | null>(null)
  const kpis = ref<DisbursementKPIs | null>(null)
  const filters = ref<DisbursementFilters>({ ...DEFAULT_FILTERS })
  const pagination = ref<DisbursementPagination | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  function clearError(): void {
    error.value = null
  }

  function handleError(err: unknown): void {
    if (err && typeof err === 'object') {
      const e = err as Record<string, unknown>
      // Axios error: nested under response.data.code (matches our backend's
      // SendErrorResponseWithCode pattern).
      const resp = (e.response as { data?: { code?: unknown; message?: unknown } } | undefined)
      const respCode = resp?.data?.code
      if (typeof respCode === 'string' && respCode.length > 0) {
        error.value = respCode
        return
      }
      const respMsg = resp?.data?.message
      if (typeof respMsg === 'string' && respMsg.length > 0) {
        error.value = respMsg
        return
      }
      if (typeof e.code === 'string' && e.code.length > 0) {
        error.value = e.code
        return
      }
      if (typeof e.message === 'string') {
        error.value = e.message
        return
      }
    }
    error.value = 'UNKNOWN_ERROR'
  }

  async function fetchList(filterPatch?: Partial<DisbursementFilters>): Promise<void> {
    clearError()
    if (filterPatch) filters.value = { ...filters.value, ...filterPatch }
    loading.value = true
    try {
      const result = await disbursementApi.list(filters.value)
      items.value = result.items
      pagination.value = {
        total: result.total,
        page: result.page,
        page_size: result.page_size,
        total_pages: result.total_pages,
        has_next: result.has_next,
        has_previous: result.has_previous,
      }
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function fetchById(id: string): Promise<void> {
    clearError()
    loading.value = true
    try {
      currentDisbursement.value = await disbursementApi.getById(id)
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function fetchKPIs(): Promise<void> {
    clearError()
    try {
      kpis.value = await disbursementApi.getKPIs()
    } catch (err) {
      handleError(err)
    }
  }

  async function create(input: CreateDisbursementInput): Promise<Disbursement | null> {
    clearError()
    loading.value = true
    try {
      const created = await disbursementApi.create(input)
      await Promise.all([fetchList(), fetchKPIs()])
      return created
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function transition(
    id: string,
    action: TransitionAction,
    payload?: Partial<Omit<TransitionInput, 'action'>>,
  ): Promise<Disbursement | null> {
    clearError()
    loading.value = true
    try {
      const updated = await disbursementApi.transition(id, { action, ...payload })
      const idx = items.value.findIndex((d) => d.id === id)
      if (idx !== -1) {
        const next = [...items.value]
        next[idx] = updated
        items.value = next
      }
      if (currentDisbursement.value?.id === id) currentDisbursement.value = updated
      await fetchKPIs()
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function updateDraft(id: string, edits: DraftEditInput): Promise<Disbursement | null> {
    clearError()
    loading.value = true
    try {
      const updated = await disbursementApi.updateDraft(id, edits)
      const idx = items.value.findIndex((d) => d.id === id)
      if (idx !== -1) {
        const next = [...items.value]
        next[idx] = updated
        items.value = next
      }
      if (currentDisbursement.value?.id === id) currentDisbursement.value = updated
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  function setFilter(patch: Partial<DisbursementFilters>): void {
    const next: DisbursementFilters = { ...filters.value, ...patch }
    if (patch.page === undefined) next.page = 1
    filters.value = next
  }

  function resetFilters(): void {
    filters.value = { ...DEFAULT_FILTERS }
  }

  return {
    items,
    currentDisbursement,
    kpis,
    filters,
    pagination,
    loading,
    error,
    fetchList,
    fetchById,
    fetchKPIs,
    create,
    transition,
    updateDraft,
    setFilter,
    resetFilters,
    clearError,
  }
})
