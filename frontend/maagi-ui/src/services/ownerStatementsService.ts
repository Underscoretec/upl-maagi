/**
 * Owner statements for agency staff: preview any period (nothing saved), the
 * month overview of every active owner, generating and sending.
 *
 * Backend: internal/modules/owner (owner_statement_*.go). Permission:
 * agency_financials:view. See docs/proposals/agency/owner-statement-generation.md.
 */

import { apiClient, handleApiResponse } from './apiClient'
import type { OwnerStatementPreview } from '@/types/ownerPortal'

export interface StatementMoney {
  amount: number
  currency: string
}

export type ReviewReasonCode =
  | 'owner_owes_agency'
  | 'net_change'
  | 'held_lines'
  | 'advance_or_adjustment'
  | 'no_rent'
  | 'review_all'
  | 'amendment'

export interface ReviewReason {
  code: ReviewReasonCode
  percent?: number
  count?: number
  /** amendment: why the sent statement was corrected, and its number. */
  note?: string
  replaces?: string
}

/** Backend statuses: draft → pending_review → finalized → sent (also discarded, reopened, superseded). */
export type OwnerStatementStatus = 'draft' | 'pending_review' | 'finalized' | 'sent' | string

export interface OwnerMonthStatement {
  id: string
  statement_number: string
  status: OwnerStatementStatus
  gross_rental_income: StatementMoney
  net_amount: StatementMoney
  review_reasons: ReviewReason[]
  sent_at?: string
}

export interface OwnerMonthRow {
  owner_id: string
  owner_name: string
  /** The owner's title code when a person; absent for a represented owner or none. */
  salutation?: string | null
  /** The owner's code (e.g. P-F4N6J); empty when none was assigned. */
  owner_code?: string
  has_email: boolean
  statement: OwnerMonthStatement | null
}

export interface OwnerMonthOverview {
  period: string
  owners: OwnerMonthRow[]
}

export interface OwnerMonthEstimate {
  gross_rental_income: StatementMoney
  net_amount: StatementMoney
}

export interface GenerateMonthRun {
  generated: number
  ready_to_send: number
  needs_review: number
  skipped: number
  failed: number
}

export interface SendMonthRun {
  sent: number
  no_email: number
  failed: number
}

/** A preview period: inclusive days, YYYY-MM-DD. */
export interface PreviewRange {
  start: string
  end: string
}

/** Statement as returned by the per-owner list and generation. */
export interface OwnerStatementRecord {
  id: string
  statement_number: string
  status: OwnerStatementStatus
  period: { start_date: string; end_date: string; month?: number; year?: number }
  net_amount: StatementMoney
  gross_rental_income?: StatementMoney
  sent_at?: string | null
  metadata?: { review_reasons?: ReviewReason[] } | null
}

export class OwnerStatementsService {
  /** Every active owner with the state of their statement for the month (YYYY-MM). */
  async month(period: string): Promise<OwnerMonthOverview> {
    const res = await apiClient.get('/owners/statements', { params: { period } })
    const data = handleApiResponse<OwnerMonthOverview>(res)
    return {
      period: data?.period ?? period,
      owners: (data?.owners ?? []).map((o) => ({
        ...o,
        statement: o.statement ? { ...o.statement, review_reasons: o.statement.review_reasons ?? [] } : null,
      })),
    }
  }

  /** Generate the month's statement for every active owner without one, or only for ownerIds. */
  async generateMonth(period: string, ownerIds?: string[]): Promise<GenerateMonthRun> {
    const body = ownerIds && ownerIds.length ? { period, owner_ids: ownerIds } : { period }
    return handleApiResponse<GenerateMonthRun>(await apiClient.post('/owners/statements', body))
  }

  /** What each owner's statement for the month would show, computed now (nothing saved). */
  async estimates(period: string, ownerIds: string[]): Promise<Record<string, OwnerMonthEstimate>> {
    if (ownerIds.length === 0) return {}
    const params = new URLSearchParams({ period })
    ownerIds.forEach((id) => params.append('owner_id', id))
    const res = await apiClient.get(`/owners/statements/estimates?${params.toString()}`)
    return handleApiResponse<{ estimates?: Record<string, OwnerMonthEstimate> | null }>(res)?.estimates ?? {}
  }

  /** Email every ready (finalized) statement of the month. */
  async sendReady(period: string): Promise<SendMonthRun> {
    return handleApiResponse<SendMonthRun>(await apiClient.post('/owners/statements/deliveries', { period }))
  }

  /** What the owner's statement for the period would say (nothing saved). */
  async preview(ownerId: string, range: PreviewRange): Promise<OwnerStatementPreview> {
    const res = await apiClient.get(`/owners/${ownerId}/statements/preview`, { params: range })
    return handleApiResponse<OwnerStatementPreview>(res)
  }

  /** The statement template for the period as HTML marked PREVIEW (for an iframe srcdoc). */
  async previewHtml(ownerId: string, range: PreviewRange, lang?: string): Promise<string> {
    const res = await apiClient.get(`/owners/${ownerId}/statements/preview/html`, {
      params: { ...range, lang },
      responseType: 'text',
    })
    return res.data as string
  }

  /** The preview as a PDF marked PREVIEW (no number). */
  async previewPdf(ownerId: string, range: PreviewRange, lang?: string): Promise<Blob> {
    const res = await apiClient.get(`/owners/${ownerId}/statements/preview/pdf`, {
      params: { ...range, lang },
      responseType: 'blob',
    })
    return res.data as Blob
  }

  /** Email the preview PDF to the owner. */
  async emailPreview(ownerId: string, range: PreviewRange, lang?: string): Promise<void> {
    await apiClient.post(`/owners/${ownerId}/statements/preview/emails`, { ...range, lang })
  }

  /** The owner's saved statements, newest first. */
  async listForOwner(ownerId: string): Promise<OwnerStatementRecord[]> {
    const res = await apiClient.get(`/owners/${ownerId}/statements`, { params: { limit: 50 } })
    const data = handleApiResponse<{ statements?: OwnerStatementRecord[] | null } | OwnerStatementRecord[] | null>(res)
    const rows = Array.isArray(data) ? data : (data?.statements ?? [])
    return [...rows].sort((a, b) => (b.period?.start_date ?? '').localeCompare(a.period?.start_date ?? ''))
  }

  /** Save the month's statement for one owner (then the review rules apply). */
  async generateForOwner(ownerId: string, range: PreviewRange): Promise<OwnerStatementRecord> {
    // The end runs to the last second of its day, as the monthly run does.
    const res = await apiClient.post(`/owners/${ownerId}/statements`, {
      period_start: `${range.start}T00:00:00Z`,
      period_end: `${range.end}T23:59:59Z`,
      statement_type: 'monthly',
    })
    return handleApiResponse<OwnerStatementRecord>(res)
  }

  /** Approve a statement held for review: it becomes ready to send. */
  async approve(ownerId: string, statementId: string): Promise<void> {
    await apiClient.post(`/owners/${ownerId}/statements/${statementId}/finalize`, {})
  }

  /** Take a ready statement not sent yet back to review, to correct it. */
  async returnToReview(ownerId: string, statementId: string, reason: string): Promise<void> {
    await apiClient.patch(`/owners/${ownerId}/statements/${statementId}`, { action: 'return_to_review', reason })
  }

  /** Amend a sent statement: it is kept as sent and a corrected revision waits for review. */
  async amend(ownerId: string, statementId: string, reason: string): Promise<void> {
    await apiClient.post(`/owners/${ownerId}/statements/${statementId}/revisions`, { reason })
  }

  /** Email a ready (or already sent) statement to its owner. */
  async send(ownerId: string, statementId: string): Promise<void> {
    await apiClient.post(`/owners/${ownerId}/statements/${statementId}/send`, {})
  }

  /** The saved statement's PDF. */
  async pdf(ownerId: string, statementId: string): Promise<Blob> {
    const res = await apiClient.get(`/owners/${ownerId}/statements/${statementId}/pdf`, { responseType: 'blob' })
    return res.data as Blob
  }
}

export const ownerStatementsService = new OwnerStatementsService()

/** The calendar month YYYY-MM as an inclusive day range. */
export function monthRange(period: string): PreviewRange {
  const [y, m] = period.split('-').map(Number)
  const last = new Date(Date.UTC(y, m, 0)).getUTCDate()
  return { start: `${period}-01`, end: `${period}-${String(last).padStart(2, '0')}` }
}

/** The current month as YYYY-MM (local calendar). */
export function currentMonth(now = new Date()): string {
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}
