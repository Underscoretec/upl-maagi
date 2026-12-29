/**
 * Disbursement API Service
 *
 * Typed wrapper over apiClient for the disbursement domain.
 * All camelCase TS types are mapped to snake_case at the wire boundary — explicit
 * field-by-field (no recursive transform library) so every sent/received field is
 * visible to future readers.
 *
 * Backend source of truth:
 *   internal/modules/financial/presentation/dto/disbursement_dto.go
 *   docs/api/paths/disbursements.yaml
 */

import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { TaxAllocationInput, TaxPaymentAllocation } from './taxPaymentApi'

// ─── Enum types ───────────────────────────────────────────────────────────────

export type DisbursementPayeeType =
  | 'owner'
  | 'vendor'
  | 'renter'
  | 'tax_authority'
  | 'other'

/**
 * Disbursement method — matches `internal/modules/financial/domain/disbursement.go`
 * and the migration CHECK constraint on `financial.disbursement.method`.
 *
 * Note: `mobile_money` is the single enum value; the specific provider (Wave,
 * Orange, MTN, Moov, …) lives on the destination snapshot
 * (`destination.details.provider`) and on the destination_kind.
 */
export type DisbursementMethod =
  | 'bank_transfer'
  | 'mobile_money'
  | 'cash'
  | 'check'
  | 'wire_swift'
  | 'other'

export type DisbursementStatus =
  | 'draft'
  | 'pending_signature'
  | 'deposited'
  | 'confirmed'
  | 'cancelled'
  | 'failed'

export type TransitionAction =
  | 'request_signature'
  | 'mark_deposited'
  | 'confirm'
  | 'cancel'
  | 'fail'

// ─── Domain types (camelCase) ─────────────────────────────────────────────────

export interface MoneyLike {
  amount: number
  currency: string
}

/** Where the money for a disbursement comes from; filled on list reads. Advance is minor units. */
export interface DisbursementFunding {
  source: 'owner_funds' | 'agency_funds' | 'deposit' | 'tax_reserve'
  advance: number
  advanceStatus: string
  batchId: string | null
  batchReference: string
}

/** A ledger leg a disbursement posted (History detail). Amount is minor units. */
export interface DisbursementLedgerEntry {
  accountType: string
  entryType: 'debit' | 'credit' | string
  category: string
  agencyBucket: string
  amount: number
  currency: string
  occurredAt: string
}

/** The owner statement a payout is on. */
export interface DisbursementOwnerStatement {
  id: string
  statementNumber: string
  periodStart: string | null
  periodEnd: string | null
  status: string
}

export interface Disbursement {
  id: string
  tenantId: string
  payeeType: DisbursementPayeeType
  payeeId: string
  payeeSnapshot: Record<string, unknown>
  /** The payee's title code (owner or renter person), read live; none for a company. */
  payeeSalutation?: string
  amount: MoneyLike
  method: DisbursementMethod
  destinationId: string | null
  destinationSnapshot: Record<string, unknown> | null
  referencePeriodStart: string | null
  referencePeriodEnd: string | null
  linkedArtefactType: string | null
  linkedArtefactId: string | null
  status: DisbursementStatus
  notes: string
  // lifecycle audit (ISO timestamps + UUIDs)
  pendingSignatureAt: string | null
  depositedAt: string | null
  depositDocumentId: string | null
  confirmedAt: string | null
  confirmationDocumentId: string | null
  /** Set on payouts validated before that step was removed. */
  validatedAt: string | null
  validatedBy: string | null
  cancelledAt: string | null
  cancelReason: string | null
  failedAt: string | null
  failureReason: string | null
  createdAt: string
  updatedAt: string
  funding: DisbursementFunding | null
  // Proof of payment and the History detail (single reads).
  depositReference: string
  confirmationReference: string
  ledgerEntries: DisbursementLedgerEntry[]
  ownerStatement: DisbursementOwnerStatement | null
  /** Bills a vendor payment pays (released ones included, flagged). */
  bills: DisbursementBill[]
  /** Tax instalments a payment to the tax authority pays (released ones included). */
  taxAllocations: TaxPaymentAllocation[]
}

/** A bill a vendor payment pays. `amount` in minor units. */
export interface DisbursementBill {
  expenseId: string
  reference: string
  description: string
  amount: number
  currency: string
  expenseStatus: string
  released: boolean
}

export interface CreateDisbursementInput {
  payeeType: DisbursementPayeeType
  payeeId: string
  amount: MoneyLike
  method: DisbursementMethod
  destinationId?: string | null
  referencePeriodStart?: string | null
  referencePeriodEnd?: string | null
  linkedArtefactType?: string
  linkedArtefactId?: string | null
  notes?: string
  /** Free-text display name for synthetic payees (tax_authority / other). */
  payeeNameHint?: string
  /** Approved bills a vendor payment pays (required for a vendor); amount = their total. */
  billIds?: string[]
  /** Tax authority only: the accounting post paid (country pack code); the server derives the payee from it. */
  accountingPost?: string
  /** Tax authority only: the instalments paid and what each takes from the owner's reserve. */
  taxAllocations?: TaxAllocationInput[]
}

export interface DisbursementFilters {
  payeeType?: DisbursementPayeeType
  payeeId?: string
  status?: DisbursementStatus
  /** Any of these statuses (a Payment Center tab's steps); ignored when status is set. */
  statuses?: DisbursementStatus[]
  /** YYYY-MM-DD: the day the money left (or the payment was stopped), for History. */
  paidFrom?: string
  paidTo?: string
  method?: DisbursementMethod
  dateFrom?: string
  dateTo?: string
  amountMin?: number
  amountMax?: number
  q?: string
  page?: number
  pageSize?: number
}

export interface DisbursementListResponse {
  items: Disbursement[]
  total: number
  page: number
  pageSize: number
  totalPages: number
  hasNext: boolean
  hasPrevious: boolean
  /** Total of every row matching the filters (minor units), when the server sends it. */
  amountTotal: number | null
  currency: string
}

export interface DisbursementKPIs {
  pendingSignatureCount: number
  pendingSignatureTotal: number
  pendingDepositCount: number
  pendingDepositTotal: number
  pendingConfirmationCount: number
  pendingConfirmationTotal: number
  dueWithin7dCount: number
  dueWithin7dTotal: number
  currency: string
}

export interface TransitionInput {
  action: TransitionAction
  /** UUID linking to a documents.documents row, when a scan is uploaded. */
  depositDocumentId?: string
  confirmationDocumentId?: string
  /** Free-text identifier (bank slip number, transfer reference, etc.). */
  depositReference?: string
  confirmationReference?: string
  reason?: string
}

export interface DraftEditInput {
  amount?: MoneyLike
  notes?: string
  destinationId?: string | null
}

// ─── Payments (partial / instalment payments of a disbursement) ──────────────

export type DisbursementPaymentRecipientType =
  | 'owner'
  | 'third_party'
  | 'vendor'
  | 'renter'
  | 'other'

/** Money as displayed: `amount` is in major units (derived from amount_major when present). */
export interface PaymentMoney {
  amount: number
  currency: string
}

export interface DisbursementPayment {
  id: string
  disbursementId: string
  amount: PaymentMoney
  channel: string
  channelDetail: string | null
  recipientType: DisbursementPaymentRecipientType | null
  recipientName: string | null
  paidAt: string
  reference: string | null
  documentId: string | null
  transactionId: string | null
  createdAt: string
}

export interface DisbursementPaymentsSummary {
  payments: DisbursementPayment[]
  paid: PaymentMoney
  remaining: PaymentMoney
}

export interface AddDisbursementPaymentInput {
  /** Major units. */
  amount: PaymentMoney
  channel: string
  channelDetail?: string
  recipientType?: DisbursementPaymentRecipientType
  recipientName?: string
  /** YYYY-MM-DD or RFC3339. */
  paidAt?: string
  reference?: string
  documentId?: string
}

// ─── Wire-shape helpers ───────────────────────────────────────────────────────

/**
 * Maps a raw snake_case API response object to the camelCase Disbursement type.
 * All field mappings are explicit — no magic recursion.
 */
function toDisbursement(raw: Record<string, unknown>): Disbursement {
  const amount = raw.amount as Record<string, unknown>
  return {
    id: raw.id as string,
    tenantId: (raw.tenant_id as string) ?? '',
    payeeType: raw.payee_type as DisbursementPayeeType,
    payeeId: (raw.payee_id as string) ?? '',
    payeeSnapshot: (raw.payee_snapshot as Record<string, unknown>) ?? {},
    payeeSalutation: (raw.payee_salutation as string | undefined) || undefined,
    amount: {
      amount: amount?.amount as number,
      currency: amount?.currency as string,
    },
    method: raw.method as DisbursementMethod,
    destinationId: (raw.destination_id as string | null) ?? null,
    destinationSnapshot: (raw.destination_snapshot as Record<string, unknown> | null) ?? null,
    referencePeriodStart: (raw.reference_period_start as string | null) ?? null,
    referencePeriodEnd: (raw.reference_period_end as string | null) ?? null,
    linkedArtefactType: (raw.linked_artefact_type as string | null) ?? null,
    linkedArtefactId: (raw.linked_artefact_id as string | null) ?? null,
    status: raw.status as DisbursementStatus,
    notes: (raw.notes as string) ?? '',
    // lifecycle
    pendingSignatureAt: (raw.signature_requested_at as string | null) ?? null,
    depositedAt: (raw.deposited_at as string | null) ?? null,
    depositDocumentId: (raw.deposit_document_id as string | null) ?? null,
    confirmedAt: (raw.confirmed_at as string | null) ?? null,
    confirmationDocumentId: (raw.confirmation_document_id as string | null) ?? null,
    validatedAt: (raw.validated_at as string | null) ?? null,
    validatedBy: (raw.validated_by as string | null) ?? null,
    cancelledAt: (raw.cancelled_at as string | null) ?? null,
    cancelReason: (raw.cancellation_reason as string | null) ?? null,
    failedAt: (raw.failed_at as string | null) ?? null,
    failureReason: (raw.failure_reason as string | null) ?? null,
    createdAt: (raw.created_at as string) ?? '',
    updatedAt: (raw.updated_at as string) ?? '',
    funding: toFunding(raw.funding),
    depositReference: (raw.deposit_reference as string) ?? '',
    confirmationReference: (raw.confirmation_reference as string) ?? '',
    ledgerEntries: ((raw.ledger_entries as Record<string, unknown>[] | null) ?? []).map(e => ({
      accountType: (e.account_type as string) ?? '',
      entryType: (e.entry_type as string) ?? '',
      category: (e.category as string) ?? '',
      agencyBucket: (e.agency_bucket as string) ?? '',
      amount: typeof e.amount === 'number' ? e.amount : 0,
      currency: (e.currency as string) ?? 'XOF',
      occurredAt: (e.occurred_at as string) ?? '',
    })),
    bills: Array.isArray(raw.bills)
      ? (raw.bills as Record<string, unknown>[]).map(b => ({
          expenseId: (b.expense_id as string) ?? '',
          reference: (b.reference as string) ?? '',
          description: (b.description as string) ?? '',
          amount: typeof b.amount === 'number' ? b.amount : 0,
          currency: (b.currency as string) ?? '',
          expenseStatus: (b.expense_status as string) ?? '',
          released: b.released === true,
        }))
      : [],
    taxAllocations: (raw.tax_allocations as TaxPaymentAllocation[] | null | undefined) ?? [],
    ownerStatement: raw.owner_statement
      ? {
          id: ((raw.owner_statement as Record<string, unknown>).id as string) ?? '',
          statementNumber: ((raw.owner_statement as Record<string, unknown>).statement_number as string) ?? '',
          periodStart: ((raw.owner_statement as Record<string, unknown>).period_start as string | null) ?? null,
          periodEnd: ((raw.owner_statement as Record<string, unknown>).period_end as string | null) ?? null,
          status: ((raw.owner_statement as Record<string, unknown>).status as string) ?? '',
        }
      : null,
  }
}

function toFunding(raw: unknown): DisbursementFunding | null {
  if (!raw || typeof raw !== 'object') return null
  const f = raw as Record<string, unknown>
  return {
    source: (f.source as DisbursementFunding['source']) ?? 'agency_funds',
    advance: typeof f.advance === 'number' ? f.advance : 0,
    advanceStatus: (f.advance_status as string) ?? '',
    batchId: (f.batch_id as string | null) ?? null,
    batchReference: (f.batch_reference as string) ?? '',
  }
}

/** Money wire shape: `amount` minor units, `amount_major` major units. Prefer major. */
function toPaymentMoney(raw: unknown): PaymentMoney {
  const m = (raw ?? {}) as Record<string, unknown>
  const major = typeof m.amount_major === 'number' ? m.amount_major : (m.amount as number) ?? 0
  return { amount: major, currency: (m.currency as string) ?? '' }
}

function toPayment(raw: Record<string, unknown>): DisbursementPayment {
  return {
    id: raw.id as string,
    disbursementId: (raw.disbursement_id as string) ?? '',
    amount: toPaymentMoney(raw.amount),
    channel: (raw.channel as string) ?? '',
    channelDetail: (raw.channel_detail as string | null) ?? null,
    recipientType: (raw.recipient_type as DisbursementPaymentRecipientType | null) ?? null,
    recipientName: (raw.recipient_name as string | null) ?? null,
    paidAt: (raw.paid_at as string) ?? '',
    reference: (raw.reference as string | null) ?? null,
    documentId: (raw.document_id as string | null) ?? null,
    transactionId: (raw.transaction_id as string | null) ?? null,
    createdAt: (raw.created_at as string) ?? '',
  }
}

function toKPIs(raw: Record<string, unknown>): DisbursementKPIs {
  return {
    pendingSignatureCount: (raw.pending_signature_count as number) ?? 0,
    pendingSignatureTotal: (raw.pending_signature_total as number) ?? 0,
    pendingDepositCount: (raw.pending_deposit_count as number) ?? 0,
    pendingDepositTotal: (raw.pending_deposit_total as number) ?? 0,
    pendingConfirmationCount: (raw.pending_confirmation_count as number) ?? 0,
    pendingConfirmationTotal: (raw.pending_confirmation_total as number) ?? 0,
    dueWithin7dCount: (raw.due_within_7d_count as number) ?? 0,
    dueWithin7dTotal: (raw.due_within_7d_total as number) ?? 0,
    currency: (raw.currency as string) ?? '',
  }
}

// ─── Service class ────────────────────────────────────────────────────────────

class DisbursementApi {
  private readonly baseUrl = '/disbursements'

  /**
   * POST /disbursements — create a draft disbursement.
   * Maps camelCase input → snake_case wire body explicitly.
   */
  async create(input: CreateDisbursementInput): Promise<Disbursement> {
    const wireBody: Record<string, unknown> = {
      payee_type: input.payeeType,
      payee_id: input.payeeId,
      amount: {
        amount: input.amount.amount,
        currency: input.amount.currency,
      },
      method: input.method,
    }
    if (input.destinationId !== undefined) wireBody.destination_id = input.destinationId
    if (input.referencePeriodStart !== undefined) wireBody.reference_period_start = input.referencePeriodStart
    if (input.referencePeriodEnd !== undefined) wireBody.reference_period_end = input.referencePeriodEnd
    if (input.linkedArtefactType !== undefined) wireBody.linked_artefact_type = input.linkedArtefactType
    if (input.linkedArtefactId !== undefined) wireBody.linked_artefact_id = input.linkedArtefactId
    if (input.notes !== undefined) wireBody.notes = input.notes
    if (input.payeeNameHint !== undefined) wireBody.payee_name_hint = input.payeeNameHint
    if (input.billIds?.length) wireBody.bill_ids = input.billIds
    if (input.accountingPost) wireBody.accounting_post = input.accountingPost
    if (input.taxAllocations?.length) wireBody.tax_allocations = input.taxAllocations

    const response = await apiClient.post<ApiResponse<Record<string, unknown>>>(
      this.baseUrl,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toDisbursement(raw)
  }

  /**
   * GET /disbursements — paginated list with optional filters.
   * Maps camelCase filter keys → snake_case query params explicitly.
   */
  async list(filters?: DisbursementFilters): Promise<DisbursementListResponse> {
    const params: Record<string, unknown> = {}
    if (filters) {
      if (filters.payeeType !== undefined) params.payee_type = filters.payeeType
      if (filters.payeeId !== undefined) params.payee_id = filters.payeeId
      if (filters.status !== undefined) params.status = filters.status
      else if (filters.statuses?.length) params.status = filters.statuses.join(',')
      if (filters.paidFrom) params.paid_from = filters.paidFrom
      if (filters.paidTo) params.paid_to = filters.paidTo
      if (filters.method !== undefined) params.method = filters.method
      if (filters.dateFrom !== undefined) params.date_from = filters.dateFrom
      if (filters.dateTo !== undefined) params.date_to = filters.dateTo
      if (filters.amountMin !== undefined) params.amount_min = filters.amountMin
      if (filters.amountMax !== undefined) params.amount_max = filters.amountMax
      if (filters.q !== undefined) params.q = filters.q
      if (filters.page !== undefined) params.page = filters.page
      if (filters.pageSize !== undefined) params.page_size = filters.pageSize
    }

    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      this.baseUrl,
      { params },
    )
    const raw = handleApiResponse(response)
    const rawItems = (raw.items as Record<string, unknown>[]) ?? []
    return {
      items: rawItems.map(toDisbursement),
      total: (raw.total as number) ?? 0,
      page: (raw.page as number) ?? 1,
      pageSize: (raw.page_size as number) ?? 25,
      totalPages: (raw.total_pages as number) ?? 0,
      hasNext: (raw.has_next as boolean) ?? false,
      hasPrevious: (raw.has_previous as boolean) ?? false,
      amountTotal: typeof raw.amount_total === 'number' ? raw.amount_total : null,
      currency: (raw.currency as string) ?? '',
    }
  }

  /**
   * GET /disbursements/:id — fetch a single disbursement.
   */
  async getById(id: string): Promise<Disbursement> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
    )
    const raw = handleApiResponse(response)
    return toDisbursement(raw)
  }

  /**
   * PATCH /disbursements/:id — transition mode (body includes `action`).
   * Maps camelCase input → snake_case wire body explicitly.
   */
  async transition(id: string, input: TransitionInput): Promise<Disbursement> {
    const wireBody: Record<string, unknown> = {
      action: input.action,
    }
    if (input.depositDocumentId !== undefined) wireBody.deposit_document_id = input.depositDocumentId
    if (input.confirmationDocumentId !== undefined) wireBody.confirmation_document_id = input.confirmationDocumentId
    if (input.depositReference !== undefined) wireBody.deposit_reference = input.depositReference
    if (input.confirmationReference !== undefined) wireBody.confirmation_reference = input.confirmationReference
    if (input.reason !== undefined) wireBody.reason = input.reason

    const response = await apiClient.patch<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toDisbursement(raw)
  }

  /**
   * PATCH /disbursements/:id — draft-edit mode (body omits `action`).
   * Maps camelCase input → snake_case wire body explicitly.
   */
  async updateDraft(id: string, edits: DraftEditInput): Promise<Disbursement> {
    const wireBody: Record<string, unknown> = {}
    if (edits.amount !== undefined) {
      wireBody.amount = {
        amount: edits.amount.amount,
        currency: edits.amount.currency,
      }
    }
    if (edits.notes !== undefined) wireBody.notes = edits.notes
    if (edits.destinationId !== undefined) wireBody.destination_id = edits.destinationId

    const response = await apiClient.patch<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toDisbursement(raw)
  }

  /**
   * GET /disbursements/:id/payments — payments recorded so far + paid / remaining totals.
   */
  async listPayments(id: string): Promise<DisbursementPaymentsSummary> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}/payments`,
    )
    const raw = handleApiResponse(response)
    const rawPayments = (raw.payments as Record<string, unknown>[] | null) ?? []
    return {
      payments: rawPayments.map(toPayment),
      paid: toPaymentMoney(raw.paid),
      remaining: toPaymentMoney(raw.remaining),
    }
  }

  /**
   * POST /disbursements/:id/payments — record one payment (amount in major units).
   * The disbursement becomes `deposited` automatically once payments cover the amount.
   */
  async addPayment(
    id: string,
    input: AddDisbursementPaymentInput,
  ): Promise<{ payment: DisbursementPayment; disbursement: Disbursement }> {
    const wireBody: Record<string, unknown> = {
      amount: { amount: input.amount.amount, currency: input.amount.currency },
      channel: input.channel,
    }
    if (input.channelDetail) wireBody.channel_detail = input.channelDetail
    if (input.recipientType) wireBody.recipient_type = input.recipientType
    if (input.recipientName) wireBody.recipient_name = input.recipientName
    if (input.paidAt) wireBody.paid_at = input.paidAt
    if (input.reference) wireBody.reference = input.reference
    if (input.documentId) wireBody.document_id = input.documentId

    const response = await apiClient.post<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}/payments`,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return {
      payment: toPayment(raw.payment as Record<string, unknown>),
      disbursement: toDisbursement(raw.disbursement as Record<string, unknown>),
    }
  }

  /**
   * GET /disbursements/kpis — action-oriented counters for the payment center.
   */
  async getKPIs(payeeType?: DisbursementPayeeType): Promise<DisbursementKPIs> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/kpis`,
      payeeType ? { params: { payee_type: payeeType } } : undefined,
    )
    const raw = handleApiResponse(response)
    return toKPIs(raw)
  }
}

export const disbursementApi = new DisbursementApi()
export default disbursementApi
