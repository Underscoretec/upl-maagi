/**
 * Owner funds before disbursement — the Payment Center "Funds" tab and the
 * per-owner funds sheet (GET /accounts/owners/funds[/{owner_id}]).
 *
 * The API returns minor units; amounts are converted to display units here so
 * components can pass them straight to formatMoney.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { fromMinorUnits } from '@/utils/currency'

export type OwnerFundsStatus = 'ready' | 'in_progress' | 'waiting_clearance' | 'owes_agency' | 'nothing_to_pay'
export type OwnerFundsLineKind = 'collection' | 'expense' | 'advance_recovery' | 'disbursement' | 'adjustment'

export interface OwnerFundsSummary {
  ownerId: string
  accountId: string
  ownerName: string
  /** The owner's title code; none for a company. */
  ownerSalutation?: string
  ownerCode: string
  currency: string
  hasPrimaryBank: boolean
  periodStart: string
  broughtForward: number
  collected: number
  commission: number
  deductions: number
  adjustments: number
  propertyCount: number
  balance: number
  inProgress: number
  notCleared: number
  /** Owed under an approved recovery plan, in instalments not yet due (not owed now). */
  deferred: number
  available: number
  status: OwnerFundsStatus
}

export interface OwnerFundsTotals {
  currency: string
  available: number
  ownersReady: number
  inProgress: number
  ownersInFlight: number
  notCleared: number
  owedByOwners: number
  ownersOwing: number
}

export interface OwnerFundsList {
  asOf: string
  totals: OwnerFundsTotals
  owners: OwnerFundsSummary[]
}

export interface OwnerFundsLine {
  id: string
  kind: OwnerFundsLineKind
  occurredAt: string
  category: string
  description: string
  amount: number
  gross: number
  commission: number
  rentPeriodStart: string | null
  renterName: string
  /** The renter's title code; none for a company. */
  renterSalutation?: string
  propertyTitle: string
  unitNumber: string
  method: string
  receivedOn: string | null
}

export interface OwnerFundsOpenDisbursement {
  id: string
  createdAt: string
  status: string
  method: string
  remaining: number
}

export interface OwnerFundsUnclearedPayment {
  id: string
  paymentDate: string | null
  method: string
  amount: number
  renterName: string
  /** The renter's title code; none for a company. */
  renterSalutation?: string
  propertyTitle: string
  unitNumber: string
  rentPeriodStart: string | null
}

export interface OwnerFundsSheet {
  asOf: string
  summary: OwnerFundsSummary
  lines: OwnerFundsLine[]
  openDisbursements: OwnerFundsOpenDisbursement[]
  unclearedPayments: OwnerFundsUnclearedPayment[]
  unexplained: number
}

type Raw = Record<string, unknown>

const str = (v: unknown): string => (typeof v === 'string' ? v : '')
const strOrNull = (v: unknown): string | null => (typeof v === 'string' && v !== '' ? v : null)
const num = (v: unknown, currency: string): number => fromMinorUnits(typeof v === 'number' ? v : 0, currency)

function toSummary(raw: Raw): OwnerFundsSummary {
  const currency = str(raw.currency) || 'XOF'
  return {
    ownerId: str(raw.owner_id),
    accountId: str(raw.account_id),
    ownerName: str(raw.owner_name),
    ownerSalutation: str(raw.owner_salutation) || undefined,
    ownerCode: str(raw.owner_code),
    currency,
    hasPrimaryBank: raw.has_primary_bank === true,
    periodStart: str(raw.period_start),
    broughtForward: num(raw.brought_forward, currency),
    collected: num(raw.collected, currency),
    commission: num(raw.commission, currency),
    deductions: num(raw.deductions, currency),
    adjustments: num(raw.adjustments, currency),
    propertyCount: typeof raw.property_count === 'number' ? raw.property_count : 0,
    balance: num(raw.balance, currency),
    inProgress: num(raw.in_progress, currency),
    notCleared: num(raw.not_cleared, currency),
    deferred: num(raw.deferred, currency),
    available: num(raw.available, currency),
    status: (str(raw.status) || 'nothing_to_pay') as OwnerFundsStatus,
  }
}

function toList(raw: Raw): OwnerFundsList {
  const t = (raw.totals ?? {}) as Raw
  const currency = str(t.currency) || 'XOF'
  return {
    asOf: str(raw.as_of),
    totals: {
      currency,
      available: num(t.available, currency),
      ownersReady: typeof t.owners_ready === 'number' ? t.owners_ready : 0,
      inProgress: num(t.in_progress, currency),
      ownersInFlight: typeof t.owners_in_flight === 'number' ? t.owners_in_flight : 0,
      notCleared: num(t.not_cleared, currency),
      owedByOwners: num(t.owed_by_owners, currency),
      ownersOwing: typeof t.owners_owing === 'number' ? t.owners_owing : 0,
    },
    owners: ((raw.owners as Raw[] | null) ?? []).map(toSummary),
  }
}

function toSheet(raw: Raw): OwnerFundsSheet {
  const summary = toSummary((raw.summary ?? {}) as Raw)
  const c = summary.currency
  return {
    asOf: str(raw.as_of),
    summary,
    lines: ((raw.lines as Raw[] | null) ?? []).map(l => ({
      id: str(l.id),
      kind: (str(l.kind) || 'adjustment') as OwnerFundsLineKind,
      occurredAt: str(l.occurred_at),
      category: str(l.category),
      description: str(l.description),
      amount: num(l.amount, c),
      gross: num(l.gross, c),
      commission: num(l.commission, c),
      rentPeriodStart: strOrNull(l.rent_period_start),
      renterName: str(l.renter_name),
      renterSalutation: str(l.renter_salutation) || undefined,
      propertyTitle: str(l.property_title),
      unitNumber: str(l.unit_number),
      method: str(l.method),
      receivedOn: strOrNull(l.received_on),
    })),
    openDisbursements: ((raw.open_disbursements as Raw[] | null) ?? []).map(d => ({
      id: str(d.id),
      createdAt: str(d.created_at),
      status: str(d.status),
      method: str(d.method),
      remaining: num(d.remaining, c),
    })),
    unclearedPayments: ((raw.uncleared_payments as Raw[] | null) ?? []).map(p => ({
      id: str(p.id),
      paymentDate: strOrNull(p.payment_date),
      method: str(p.method),
      amount: num(p.amount, c),
      renterName: str(p.renter_name),
      renterSalutation: str(p.renter_salutation) || undefined,
      propertyTitle: str(p.property_title),
      unitNumber: str(p.unit_number),
      rentPeriodStart: strOrNull(p.rent_period_start),
    })),
    unexplained: num(raw.unexplained, c),
  }
}

export const ownerFundsApi = {
  async list(asOf?: string): Promise<OwnerFundsList> {
    const response = await apiClient.get<ApiResponse<Raw>>('/accounts/owners/funds', {
      params: asOf ? { as_of: asOf } : undefined,
    })
    return toList(handleApiResponse(response))
  },

  async sheet(ownerId: string, asOf?: string): Promise<OwnerFundsSheet> {
    const response = await apiClient.get<ApiResponse<Raw>>(`/accounts/owners/funds/${ownerId}`, {
      params: asOf ? { as_of: asOf } : undefined,
    })
    return toSheet(handleApiResponse(response))
  },
}

export default ownerFundsApi
