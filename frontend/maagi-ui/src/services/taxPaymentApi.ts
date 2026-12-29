/**
 * Paying property tax from the owners' tax reserve: the payable instalments and the
 * allocations a payment to the tax authority carries. Wire is snake_case.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { Instalment, Money, Paged } from '@/features/property-tax/utils/taxFiles'

/** An instalment as the Pay tax list returns it: the base fields plus the reserve figures. */
export interface PayableInstalment extends Instalment {
  fiscal_year: number
  /** The accounting post of the instalment's notice (the taxpayer profile's only when the file has no notice); empty when none. */
  accounting_post: string
  /** Already allocated to payments not yet sent. */
  allocated: Money
  /** Outstanding less allocated. */
  payable: Money
  /** The owner's whole tax reserve. */
  reserve_available: Money
  /** The owner's reserve already planned on open drafts. */
  reserve_committed: Money
  proposed_from_reserve: Money
  shortfall: Money
  /** What to pre-fill when the asset is behind (P0.4g): the next catch-up amount, shared oldest due first. */
  catch_up?: Money
}

export type TaxAllocationStatus = 'planned' | 'sent' | 'released'
export type TaxReceiptStatus = 'missing' | 'received' | 'verified'

/** One instalment (part) a payment to the tax authority pays. Amounts are flat minor units. */
export interface TaxPaymentAllocation {
  id: string
  disbursement_id: string
  dossier_id: string
  installment_id: string
  owner_id: string
  owner_name: string
  owner_salutation: string
  asset_label: string
  fiscal_year: number
  instalment_number: number
  due_date: string
  accounting_post: string
  amount: number
  from_reserve: number
  advance: number
  currency: string
  status: TaxAllocationStatus
  receipt_status: TaxReceiptStatus
  /** The receipt that proves the payment, and its number. */
  receipt_id?: string | null
  receipt_number?: string
  sent_at?: string
  released_at?: string
  created_at: string
}

/** What one instalment of a new payment takes (minor units). */
export interface TaxAllocationInput {
  obligation_id: string
  from_reserve: number
  advance: number
}

const PAGE_SIZE = 100
/** More rows than this are not loaded in the dialog. */
export const PAYABLE_ROWS_CAP = 500

/** Normalises the nullable parts of a raw payable row. */
function toPayable(raw: PayableInstalment): PayableInstalment {
  const zero = (m?: Money | null): Money => m ?? { amount: 0, currency: raw.amount?.currency ?? '' }
  return {
    ...raw,
    accounting_post: raw.accounting_post ?? '',
    allocated: zero(raw.allocated),
    payable: zero(raw.payable),
    reserve_available: zero(raw.reserve_available),
    reserve_committed: zero(raw.reserve_committed),
    proposed_from_reserve: zero(raw.proposed_from_reserve),
    shortfall: zero(raw.shortfall),
  }
}

/** One owner's instalments still to pay, every fiscal year and tax file, up to the cap. */
export async function listOwnerPayableInstalments(ownerId: string): Promise<PayableInstalment[]> {
  const rows: PayableInstalment[] = []
  for (let page = 1; rows.length < PAYABLE_ROWS_CAP; page++) {
    const response = await apiClient.get<ApiResponse<Paged<PayableInstalment>>>('/tax/obligations', {
      params: { payable: true, owner_id: ownerId, page, page_size: PAGE_SIZE },
    })
    const data = handleApiResponse(response)
    const items = data?.items ?? []
    rows.push(...items.map(toPayable))
    if (items.length === 0 || !data?.has_next) break
  }
  return rows.slice(0, PAYABLE_ROWS_CAP)
}

/** Every instalment still to pay (all fiscal years), page after page up to the cap. */
export async function listPayableInstalments(): Promise<PayableInstalment[]> {
  const rows: PayableInstalment[] = []
  for (let page = 1; rows.length < PAYABLE_ROWS_CAP; page++) {
    const response = await apiClient.get<ApiResponse<Paged<PayableInstalment>>>('/tax/obligations', {
      params: { payable: true, page, page_size: PAGE_SIZE },
    })
    const data = handleApiResponse(response)
    const items = data?.items ?? []
    rows.push(...items.map(toPayable))
    if (items.length === 0 || !data?.has_next) break
  }
  return rows.slice(0, PAYABLE_ROWS_CAP)
}
