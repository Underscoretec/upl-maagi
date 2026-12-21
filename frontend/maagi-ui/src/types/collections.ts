/**
 * Types for the F2a Collections workspace
 * (GET /api/v1/collections — see
 * internal/modules/financial/application/services/collections_service.go
 * and internal/modules/financial/presentation/handlers/collections_handler.go).
 *
 * Read-only: one call returns the header KPIs + a paged list of incoming
 * payments with a derived clearance_state. No writes, no clearance gate yet
 * (that's a later increment) — this is purely a surfacing view.
 *
 * All money fields are int64 MINOR units — never hardcode ×100; use
 * fromMinorUnits()/formatMoney() from '@/utils/currency'.
 */

/**
 * Server-side tab filter. "all" is the explicit no-filter tab (sent as
 * `tab=all`, normalized away on the backend). "matched" does not exist as a
 * tab — reconciled/matched rows simply show up under "all" with that
 * clearance_state; "import_history" is stubbed (always returns no rows)
 * until F2b wires an import-source signal.
 */
export type CollectionsTab = 'all' | 'reconciliation' | 'partial' | 'exceptions' | 'follow_up' | 'import_history'

/**
 * Derived clearance state per row. "matched" is the terminal "compensated"
 * label until F2b introduces a distinct post-matching state.
 */
export type ClearanceState = 'flagged' | 'in_transit' | 'received' | 'allocated' | 'matched'

export interface CollectionsMoneyKPI {
  /** Minor units. */
  amount: number
  count: number
  currency: string
}

export interface CollectionsKPIs {
  received_this_month: CollectionsMoneyKPI
  in_transit: CollectionsMoneyKPI
  to_be_matched: CollectionsMoneyKPI
  reconciled: CollectionsMoneyKPI
  ready_to_pay: CollectionsMoneyKPI
}

export interface CollectionsItem {
  id: string
  /** ISO date/timestamp. */
  date: string
  payer_name: string
  /** The payer's title code; none for a company or when unknown. */
  payer_salutation?: string
  property_unit: string
  channel: string
  reference: string
  /** Minor units. */
  amount: number
  currency: string
  /** Minor units. */
  allocated_amount: number
  /** Minor units. */
  unallocated_amount: number
  clearance_state: ClearanceState | string
}

export interface CollectionsPage {
  kpis: CollectionsKPIs
  items: CollectionsItem[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface CollectionsListFilters {
  tab?: CollectionsTab
  search?: string
  channel?: string
  /** YYYY-MM-DD */
  date_from?: string
  /** YYYY-MM-DD */
  date_to?: string
  page?: number
  page_size?: number
}

/** Zero KPI bucket — used as a safe fallback when the backend omits `kpis`. */
export const EMPTY_COLLECTIONS_KPI: CollectionsMoneyKPI = { amount: 0, count: 0, currency: 'XOF' }
