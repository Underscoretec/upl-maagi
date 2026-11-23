/**
 * Disbursement API — outbound payments (owner payouts, vendor invoices, renter
 * refunds, tax payments, "other"). Each disbursement is a first-class entity
 * with a 6-state lifecycle:
 *   draft → pending_signature → deposited → confirmed → validated
 *   plus terminal states cancelled / failed
 *
 * Backend source of truth:
 *   - internal/modules/financial/presentation/dto/disbursement_dto.go
 *   - docs/api/paths/disbursements.yaml
 *
 * Wire convention is snake_case; we mirror that in our TS types so callers can
 * pass payloads directly and avoid a boilerplate field-by-field mapping layer.
 * This matches every other service in this app (propertyApi, leaseApi, etc.).
 */
import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

// ─── Enums (mirror backend) ─────────────────────────────────────────────────

export type DisbursementPayeeType =
  | 'owner'
  | 'vendor'
  | 'renter'
  | 'tax_authority'
  | 'other'

/**
 * `mobile_money` is the single enum value; the specific provider (Wave,
 * Orange, MTN, Moov, …) lives on the destination's `details.provider` snapshot
 * and on the destination_kind.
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

// ─── Domain types ────────────────────────────────────────────────────────────

export interface Money {
  amount: number
  currency: string
}

export interface Disbursement {
  id: string
  tenant_id: string
  payee_type: DisbursementPayeeType
  payee_id: string
  payee_snapshot: Record<string, unknown>
  amount: Money
  method: DisbursementMethod
  destination_id: string | null
  destination_snapshot: Record<string, unknown> | null
  reference_period_start: string | null
  reference_period_end: string | null
  linked_artefact_type: string | null
  linked_artefact_id: string | null
  status: DisbursementStatus
  notes: string
  // lifecycle audit
  signature_requested_at: string | null
  signature_requested_by: string | null
  deposited_at: string | null
  deposited_by: string | null
  /** Free-text reference captured when the operator marks the disbursement as
   *  deposited (e.g. bank slip number, transfer reference). NOT a UUID. */
  deposit_reference: string | null
  confirmed_at: string | null
  confirmed_by: string | null
  /** Free-text reference captured when the bank confirmation is received. */
  confirmation_reference: string | null
  validated_at: string | null
  validated_by: string | null
  cancelled_at: string | null
  cancellation_reason: string | null
  failed_at: string | null
  failure_reason: string | null
  created_at: string
  updated_at: string
}

export interface CreateDisbursementInput {
  payee_type: DisbursementPayeeType
  payee_id: string
  amount: Money
  method: DisbursementMethod
  destination_id?: string | null
  reference_period_start?: string | null
  reference_period_end?: string | null
  linked_artefact_type?: string
  linked_artefact_id?: string | null
  notes?: string
}

export interface DisbursementFilters {
  payee_type?: DisbursementPayeeType
  payee_id?: string
  status?: DisbursementStatus
  method?: DisbursementMethod
  date_from?: string
  date_to?: string
  amount_min?: number
  amount_max?: number
  q?: string
  page?: number
  page_size?: number
}

export interface DisbursementListResponse {
  items: Disbursement[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface DisbursementKPIs {
  pending_signature_count: number
  pending_signature_total: number
  pending_deposit_count: number
  pending_deposit_total: number
  pending_confirmation_count: number
  pending_confirmation_total: number
  pending_validation_count: number
  pending_validation_total: number
  due_within_7d_count: number
  due_within_7d_total: number
  currency: string
}

export interface TransitionInput {
  action: TransitionAction
  /** Free-text bank slip / transfer ref carried when transitioning to deposited. */
  deposit_reference?: string
  /** Free-text bank confirmation ref carried when transitioning to confirmed. */
  confirmation_reference?: string
  reason?: string
}

export interface DraftEditInput {
  amount?: Money
  notes?: string
  destination_id?: string | null
}

// ─── Helpers ────────────────────────────────────────────────────────────────

function unwrap<T>(payload: ApiResponse<T> | T): T {
  if (payload && typeof payload === 'object' && 'data' in payload) {
    return (payload as ApiResponse<T>).data
  }
  return payload as T
}

// ─── Service ────────────────────────────────────────────────────────────────

const BASE = '/disbursements'

export const disbursementApi = {
  /** POST /disbursements — create a draft disbursement. */
  async create(input: CreateDisbursementInput): Promise<Disbursement> {
    const res = await apiClient.post<ApiResponse<Disbursement>>(BASE, input)
    return unwrap(res.data)
  },

  /** GET /disbursements — paginated list with optional filters. */
  async list(filters?: DisbursementFilters): Promise<DisbursementListResponse> {
    const params: Record<string, unknown> = {}
    if (filters) {
      for (const [k, v] of Object.entries(filters)) {
        if (v !== undefined && v !== null && v !== '') params[k] = v
      }
    }
    const res = await apiClient.get<ApiResponse<DisbursementListResponse>>(BASE, { params })
    const data = unwrap(res.data)
    return {
      items: data.items ?? [],
      total: data.total ?? 0,
      page: data.page ?? 1,
      page_size: data.page_size ?? 25,
      total_pages: data.total_pages ?? 0,
      has_next: data.has_next ?? false,
      has_previous: data.has_previous ?? false,
    }
  },

  /** GET /disbursements/:id — fetch a single disbursement. */
  async getById(id: string): Promise<Disbursement> {
    const res = await apiClient.get<ApiResponse<Disbursement>>(`${BASE}/${id}`)
    return unwrap(res.data)
  },

  /** PATCH /disbursements/:id — transition (body has `action`). */
  async transition(id: string, input: TransitionInput): Promise<Disbursement> {
    const res = await apiClient.patch<ApiResponse<Disbursement>>(`${BASE}/${id}`, input)
    return unwrap(res.data)
  },

  /** PATCH /disbursements/:id — draft edit (body omits `action`). */
  async updateDraft(id: string, edits: DraftEditInput): Promise<Disbursement> {
    const res = await apiClient.patch<ApiResponse<Disbursement>>(`${BASE}/${id}`, edits)
    return unwrap(res.data)
  },

  /** GET /disbursements/kpis — action-oriented counters. */
  async getKPIs(): Promise<DisbursementKPIs> {
    const res = await apiClient.get<ApiResponse<DisbursementKPIs>>(`${BASE}/kpis`)
    return unwrap(res.data)
  },
}

export default disbursementApi
