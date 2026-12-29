/**
 * Owner advances API (agency side and owner portal).
 * All JSON is snake_case, as returned by the backend.
 */
import { apiClient } from '@/services/apiClient'

export interface MoneyResponse {
  amount: number
  amount_major: number
  currency: string
}

export type AdvanceStatus =
  | 'requested'
  | 'approved'
  | 'rejected'
  | 'disbursed'
  | 'partially_recouped'
  | 'fully_recouped'
  | 'written_off'

export type AdvanceFundingSource = 'agency_funds' | 'trust'
export type RecoupmentMode = 'full' | 'percentage' | 'fixed_amount'

export interface OwnerAdvance {
  id: string
  owner_id: string
  /** The owner's display name; empty when the owner has no account yet. */
  owner_name?: string
  /** The owner's title code; none for a company. */
  owner_salutation?: string
  property_id?: string | null
  principal_amount: MoneyResponse
  outstanding_amount: MoneyResponse
  currency: string
  status: AdvanceStatus | string
  requested_at: string
  approved_at?: string | null
  disbursed_at?: string | null
  fully_recouped_at?: string | null
  fee_amount?: MoneyResponse | null
  recoupment_mode: RecoupmentMode | string
  recoupment_rate?: number | null
  recoupment_fixed?: MoneyResponse | null
  reason: string
  /** 'tax_payment' for an advance of a tax payment's shortfall, paid when that payment is sent. */
  source?: string
  tax_payment_id?: string
  notes?: string
  kind?: string
  funding_source?: AdvanceFundingSource | string
  recovery_start?: string
  agreement_note?: string
}

export interface FundsCheck {
  requested: MoneyResponse
  reserve: MoneyResponse
  from_reserve: MoneyResponse
  to_advance: MoneyResponse
}

/** Amounts here are in minor units (the aging report returns raw money). */
export interface MinorMoney {
  amount: number
  currency: string
}

export interface AdvanceStatistics {
  bucket_0_30?: MinorMoney
  bucket_31_60?: MinorMoney
  bucket_61_90?: MinorMoney
  bucket_90_plus?: MinorMoney
  total_outstanding?: MinorMoney
}

export interface CreateAdvancePayload {
  principal_amount: { amount: number; currency: string }
  recoupment_mode: RecoupmentMode
  recoupment_rate?: number
  recoupment_fixed?: { amount: number; currency: string }
  reason: string
  notes?: string
  property_id?: string
  funding_source: AdvanceFundingSource
  recovery_start?: string
  agreement_note?: string
}

/** One recovery taken from the owner's rent for an advance. */
export interface AdvanceRecoupment {
  id: string
  advance_id: string
  payment_id: string
  transaction_id: string
  amount: MoneyResponse
  remaining_after: MoneyResponse
  recouped_at: string
}

export interface AdvanceListParams {
  status?: string
  owner_id?: string
  page?: number
  limit?: number
}

export interface AdvanceList {
  items: OwnerAdvance[]
  total: number
}

function toList(body: unknown): AdvanceList {
  const data = (body as { data?: { items?: OwnerAdvance[]; total?: number } | OwnerAdvance[] } | null)?.data as
    | { items?: OwnerAdvance[]; total?: number }
    | OwnerAdvance[]
    | undefined
  const items: OwnerAdvance[] = Array.isArray(data)
    ? data
    : Array.isArray(data?.items)
      ? data.items
      : []
  const total = !Array.isArray(data) && typeof data?.total === 'number' ? data.total : items.length
  return { items, total }
}

/** Extracts the backend error code from a thrown API error, if any. */
export function advanceErrorCode(err: unknown): string | undefined {
  const e = err as { code?: string; response?: { data?: { code?: string } } } | null
  return e?.response?.data?.code ?? e?.code
}

export const ownerAdvanceApi = {
  async listForOwner(ownerId: string, page = 1, limit = 50): Promise<AdvanceList> {
    const res = await apiClient.get(`/owners/${ownerId}/advances`, { params: { page, limit } })
    return toList(res.data)
  },
  async listAll(params: AdvanceListParams = {}): Promise<AdvanceList> {
    const res = await apiClient.get('/owners/advances', { params })
    return toList(res.data)
  },
  async statistics(): Promise<AdvanceStatistics | null> {
    const res = await apiClient.get('/owners/advances/statistics')
    return res.data?.data ?? null
  },
  async fundsCheck(ownerId: string, amount: number, currency: string): Promise<FundsCheck | null> {
    const res = await apiClient.get(`/owners/${ownerId}/advances/funds-check`, {
      params: { amount, currency },
    })
    return res.data?.data ?? null
  },
  async create(ownerId: string, payload: CreateAdvancePayload): Promise<OwnerAdvance> {
    const res = await apiClient.post(`/owners/${ownerId}/advances`, payload)
    return res.data?.data
  },
  async approve(ownerId: string, advanceId: string): Promise<OwnerAdvance> {
    const res = await apiClient.patch(`/owners/${ownerId}/advances/${advanceId}`, { action: 'approve' })
    return res.data?.data
  },
  async reject(ownerId: string, advanceId: string, reason: string): Promise<OwnerAdvance> {
    const res = await apiClient.patch(`/owners/${ownerId}/advances/${advanceId}`, { action: 'reject', reason })
    return res.data?.data
  },
  async writeOff(ownerId: string, advanceId: string, reason: string): Promise<OwnerAdvance> {
    const res = await apiClient.patch(`/owners/${ownerId}/advances/${advanceId}`, { action: 'write-off', reason })
    return res.data?.data
  },
  async recoupments(ownerId: string, advanceId: string): Promise<AdvanceRecoupment[]> {
    const res = await apiClient.get(`/owners/${ownerId}/advances/${advanceId}/recoupments`)
    const data = res.data?.data
    return Array.isArray(data) ? data : []
  },
  // Owner portal (self-service)
  async listMine(page = 1, limit = 20): Promise<AdvanceList> {
    const res = await apiClient.get('/owners/me/financial/advances', { params: { page, limit } })
    return toList(res.data)
  },
  async createMine(payload: CreateAdvancePayload): Promise<OwnerAdvance> {
    const res = await apiClient.post('/owners/me/financial/advances', payload)
    return res.data?.data
  },
}
