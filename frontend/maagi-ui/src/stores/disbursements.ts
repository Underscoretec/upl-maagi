/**
 * Disbursements Pinia Store
 *
 * Manages disbursement list, current item, KPIs, filters, and pagination.
 * Actions never re-throw — errors are surfaced via error.value so the UI
 * can render in-place messages. Error values carry the backend error code
 * when present (e.g. "DISBURSEMENT_NOT_FOUND") so Wave 2 components can
 * map them to i18n keys.
 *
 * Pattern follows: frontend/maagi-ui/src/stores/ownerFinancial.ts
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { disbursementApi } from '@/services/disbursementApi'
import type {
  Disbursement,
  DisbursementFilters,
  DisbursementKPIs,
  CreateDisbursementInput,
  TransitionInput,
  TransitionAction,
  DraftEditInput,
} from '@/services/disbursementApi'

export type { Disbursement, DisbursementFilters, DisbursementKPIs }

const DEFAULT_FILTERS: DisbursementFilters = {
  page: 1,
  pageSize: 25,
}

export interface DisbursementPagination {
  total: number
  page: number
  pageSize: number
  totalPages: number
  hasNext: boolean
  hasPrevious: boolean
  /** Total of every row matching the filters (minor units), or null when unknown. */
  amountTotal?: number | null
  currency?: string
}

export const useDisbursementsStore = defineStore('disbursements', () => {
  // ─── State ─────────────────────────────────────────────────────────────────

  const items = ref<Disbursement[]>([])
  const currentDisbursement = ref<Disbursement | null>(null)
  const kpis = ref<DisbursementKPIs | null>(null)
  const filters = ref<DisbursementFilters>({ ...DEFAULT_FILTERS })
  const pagination = ref<DisbursementPagination | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // ─── Helpers ────────────────────────────────────────────────────────────────

  function clearError(): void {
    error.value = null
  }

  /**
   * Extracts a displayable error code or message from the thrown value.
   * Prefers the backend error code (e.g. "DISBURSEMENT_NOT_FOUND") so that
   * Wave 2 components can map it directly to an i18n key.
   */
  function handleError(err: unknown): void {
    if (err && typeof err === 'object') {
      const e = err as Record<string, unknown>
      // MAAGIApiError carries a .code property (the backend error code)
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

  // ─── Actions ────────────────────────────────────────────────────────────────

  /**
   * Fetch a paginated list of disbursements, merging the given filters into the
   * current filter state.
   */
  async function fetchList(filterPatch?: Partial<DisbursementFilters>): Promise<void> {
    clearError()
    if (filterPatch) {
      filters.value = { ...filters.value, ...filterPatch }
    }
    loading.value = true
    try {
      const result = await disbursementApi.list(filters.value)
      items.value = result.items
      pagination.value = {
        total: result.total,
        page: result.page,
        pageSize: result.pageSize,
        totalPages: result.totalPages,
        hasNext: result.hasNext,
        hasPrevious: result.hasPrevious,
        amountTotal: result.amountTotal,
        currency: result.currency,
      }
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  /**
   * Fetch a single disbursement by ID and populate currentDisbursement.
   */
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

  /**
   * Fetch action-oriented KPI counters for the disbursement center.
   */
  /** Step counts and totals; payeeType narrows them to one payee type (the Payables cards). */
  async function fetchKPIs(payeeType?: DisbursementFilters['payeeType']): Promise<void> {
    clearError()
    loading.value = true
    try {
      kpis.value = await disbursementApi.getKPIs(payeeType)
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  /**
   * Create a draft disbursement, then refresh the list and KPIs.
   */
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

  /**
   * Transition a disbursement to a new lifecycle state.
   * Updates the item in-place in `items` (immutable replacement) and refreshes KPIs.
   */
  async function transition(
    id: string,
    action: TransitionAction,
    payload?: Partial<Omit<TransitionInput, 'action'>>,
  ): Promise<Disbursement | null> {
    clearError()
    loading.value = true
    try {
      const updated = await disbursementApi.transition(id, { action, ...payload })
      // Immutable replacement in the items array
      const idx = items.value.findIndex(d => d.id === id)
      if (idx !== -1) {
        const next = [...items.value]
        next[idx] = updated
        items.value = next
      }
      // Keep currentDisbursement in sync if it matches
      if (currentDisbursement.value?.id === id) {
        currentDisbursement.value = updated
      }
      await fetchKPIs()
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  /**
   * Apply draft edits (amount / notes / destinationId) to a draft disbursement.
   * Updates the item in-place in `items` (immutable replacement).
   */
  async function updateDraft(id: string, edits: DraftEditInput): Promise<Disbursement | null> {
    clearError()
    loading.value = true
    try {
      const updated = await disbursementApi.updateDraft(id, edits)
      const idx = items.value.findIndex(d => d.id === id)
      if (idx !== -1) {
        const next = [...items.value]
        next[idx] = updated
        items.value = next
      }
      if (currentDisbursement.value?.id === id) {
        currentDisbursement.value = updated
      }
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  /**
   * Merge a partial filter patch into current filters. Resets to page 1 ONLY
   * when the patch does not explicitly set `page` — so a filter change (type,
   * status, q, …) restarts pagination from the first page, but a paginate-to-N
   * call (e.g. `setFilter({ page: 2 })`) lands on the requested page.
   * Does NOT trigger a fetch — caller decides when to call fetchList().
   */
  function setFilter(patch: Partial<DisbursementFilters>): void {
    const next: DisbursementFilters = { ...filters.value, ...patch }
    if (patch.page === undefined) {
      next.page = 1
    }
    filters.value = next
  }

  /**
   * Reset filters back to defaults (page 1, pageSize 25).
   * Does NOT trigger a fetch.
   */
  function resetFilters(): void {
    filters.value = { ...DEFAULT_FILTERS }
  }

  // ─── Public interface ────────────────────────────────────────────────────────

  return {
    // state
    items,
    currentDisbursement,
    kpis,
    filters,
    pagination,
    loading,
    error,
    // actions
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
