/**
 * Review bucket API: paid lines that cannot be placed yet.
 * All JSON is snake_case, as returned by the backend.
 */
import { apiClient } from '@/services/apiClient'

export interface ReviewMoney {
  amount: number
  amount_major: number
  currency: string
}

export type ReviewStatus = 'pending' | 'asked' | 'decided'
export type ReviewReason =
  | 'no_rule'
  | 'purpose_conflict'
  | 'outside_period'
  | 'statement_total_mismatch'
  | 'party_mismatch'
  | 'manual'
export type ReviewOutcome = 'owner_cost' | 'agency_cost' | 'owner_advance'

export interface ReviewItem {
  id: string
  reason: ReviewReason | string
  reason_detail?: string
  status: ReviewStatus
  source_type: 'import' | 'manual' | string
  source_ref?: string
  owner_id?: string | null
  /** The owner's display name; empty when the line has no owner or the owner has no account. */
  owner_name?: string
  property_id?: string | null
  amount: ReviewMoney
  occurred_on: string
  description: string
  proposed?: Record<string, unknown> | null
  decision?: Record<string, unknown> | null
  decided_at?: string | null
  created_at: string
}

export interface ReviewSummaryRow {
  reason: ReviewReason | string
  count: number
  total: ReviewMoney | { amount: number; currency: string }
}

export interface ReviewList {
  items: ReviewItem[]
  total: number
  summary: ReviewSummaryRow[]
}

export interface ReviewListParams {
  /** 'open' = pending and asked together. */
  status?: ReviewStatus | 'open'
  reason?: string
  owner_id?: string
  page?: number
  limit?: number
}

export interface HoldLinePayload {
  amount: { amount: number; currency: string }
  occurred_on: string
  description: string
  reason_detail?: string
  owner_id?: string
  property_id?: string
}

export type ReviewPatch =
  | { action: 'decide'; outcome: ReviewOutcome; owner_id?: string; category?: string; note?: string }
  | { action: 'move'; owner_id: string; note?: string }
  | { action: 'ask'; question: string }

/** Extracts the backend error code from a thrown API error, if any. */
export function reviewErrorCode(err: unknown): string | undefined {
  const e = err as { code?: string; response?: { data?: { code?: string; error?: { code?: string } } } } | null
  return e?.response?.data?.code ?? e?.response?.data?.error?.code ?? e?.code
}

function unwrap<T>(body: unknown): T | undefined {
  const b = body as { data?: T } | null
  return (b?.data ?? (body as T)) || undefined
}

export const reviewItemApi = {
  async list(params: ReviewListParams = {}): Promise<ReviewList> {
    const res = await apiClient.get('/financial/review-items', { params })
    const d = unwrap<Partial<ReviewList>>(res.data)
    return {
      items: d?.items ?? [],
      total: typeof d?.total === 'number' ? d.total : (d?.items ?? []).length,
      summary: d?.summary ?? [],
    }
  },
  async hold(payload: HoldLinePayload): Promise<ReviewItem | undefined> {
    const res = await apiClient.post('/financial/review-items', payload)
    return unwrap<ReviewItem>(res.data)
  },
  async patch(id: string, body: ReviewPatch): Promise<ReviewItem | undefined> {
    const res = await apiClient.patch(`/financial/review-items/${id}`, body)
    return unwrap<ReviewItem>(res.data)
  },
}
