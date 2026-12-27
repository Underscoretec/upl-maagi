/**
 * Collections (old app: Finance → Collections): the incoming payments, from
 * receipt to reconciliation, with the header figures, in one read-only call
 * (GET /collections, collections:view; collections_handler.go and
 * collections_service.go in internal/modules/financial). Money is in minor
 * units.
 */

/** The server-side tabs. "all" is sent as is; import_history returns no rows yet (no import signal). */
export const COLLECTION_TABS = [
  'all',
  'follow_up',
  'reconciliation',
  'partial',
  'exceptions',
  'import_history',
] as const
export type CollectionTab = (typeof COLLECTION_TABS)[number]

/**
 * A payment's state, derived in SQL (collections.sql): flagged, in transit,
 * received (not applied), allocated (partly applied), matched (fully applied,
 * shown as "Compensated"); otherwise the raw payment status (failed,
 * cancelled, refunded, disputed, expired).
 */
export const CLEARANCE_STATES = [
  'flagged',
  'in_transit',
  'received',
  'allocated',
  'matched',
] as const
export type ClearanceState = (typeof CLEARANCE_STATES)[number]

/** The channels the old app offers in its filter, in its order. */
export const COLLECTION_CHANNELS = [
  'bank_transfer',
  'bank_deposit',
  'orange_money',
  'wave',
  'moov_money',
  'mtn_momo',
  'pispi',
  'crypto',
  'cash',
  'check',
  'card',
  'other',
] as const

export interface CollectionsMoneyKpi {
  amount: number
  count: number
  currency: string
}

export const COLLECTION_KPIS = [
  'received_this_month',
  'in_transit',
  'to_be_matched',
  'reconciled',
  'ready_to_pay',
] as const
export type CollectionKpiId = (typeof COLLECTION_KPIS)[number]
export type CollectionsKpis = Record<CollectionKpiId, CollectionsMoneyKpi>

export interface CollectionItem {
  id: string
  /** The receipt date (UTC). */
  date: string
  payer_name: string
  /** The payer's title code; none for a company or when unknown. */
  payer_salutation?: string
  /** "Property — unit", or "" when the payment has no invoice. */
  property_unit: string
  channel: string
  reference: string
  amount: number
  currency: string
  allocated_amount: number
  unallocated_amount: number
  clearance_state: ClearanceState | string
}

export interface CollectionsPage {
  kpis: CollectionsKpis
  items: CollectionItem[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface CollectionsFilters {
  tab: CollectionTab
  search: string
  channel: string
  /** YYYY-MM-DD, or "". */
  dateFrom: string
  dateTo: string
  page: number
  pageSize: number
}
