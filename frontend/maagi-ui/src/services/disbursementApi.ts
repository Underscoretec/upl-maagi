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
  | 'validated'
  | 'cancelled'
  | 'failed'

export type TransitionAction =
  | 'request_signature'
  | 'mark_deposited'
  | 'confirm'
  | 'validate'
  | 'cancel'
  | 'fail'

// ─── Domain types (camelCase) ─────────────────────────────────────────────────

export interface MoneyLike {
  amount: number
  currency: string
}

export interface Disbursement {
  id: string
  tenantId: string
  payeeType: DisbursementPayeeType
  payeeId: string
  payeeSnapshot: Record<string, unknown>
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
  validatedAt: string | null
  validatedBy: string | null
  cancelledAt: string | null
  cancelReason: string | null
  failedAt: string | null
  failureReason: string | null
  createdAt: string
  updatedAt: string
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
}

export interface DisbursementFilters {
  payeeType?: DisbursementPayeeType
  payeeId?: string
  status?: DisbursementStatus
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
}

export interface DisbursementKPIs {
  pendingSignatureCount: number
  pendingSignatureTotal: number
  pendingDepositCount: number
  pendingDepositTotal: number
  pendingConfirmationCount: number
  pendingConfirmationTotal: number
  pendingValidationCount: number
  pendingValidationTotal: number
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
    pendingValidationCount: (raw.pending_validation_count as number) ?? 0,
    pendingValidationTotal: (raw.pending_validation_total as number) ?? 0,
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
   * GET /disbursements/kpis — action-oriented counters for the payment center.
   */
  async getKPIs(): Promise<DisbursementKPIs> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/kpis`,
    )
    const raw = handleApiResponse(response)
    return toKPIs(raw)
  }
}

export const disbursementApi = new DisbursementApi()
export default disbursementApi
