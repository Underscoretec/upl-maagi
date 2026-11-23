/**
 * Payment Destination API — reusable payee destinations (bank accounts, mobile
 * money wallets, cash pickup contacts, etc.) used by disbursements. One
 * destination can be reused across many disbursements; the snapshot is frozen
 * on the disbursement at creation time so later destination edits don't
 * rewrite history.
 *
 * Backend source of truth:
 *   - internal/modules/financial/presentation/dto/payment_destination_dto.go
 *   - docs/api/paths/disbursements.yaml (payment-destinations section)
 */
import { apiClient } from './apiClient'
import type { DisbursementPayeeType } from './disbursementApi'

interface ApiResponse<T> {
  success: boolean
  message?: string
  data: T
}

// ─── Enums ──────────────────────────────────────────────────────────────────

export type DestinationKind =
  | 'bank_transfer'
  | 'mobile_money'
  | 'cash_pickup'
  | 'check_to_payee'
  | 'wire_swift'
  | 'other'

// ─── Domain types ────────────────────────────────────────────────────────────
// Wire is snake_case; we expose snake_case to callers (see disbursementApi for
// rationale on this convention vs the PoC's camelCase boundary).

export interface PaymentDestination {
  id: string
  tenant_id: string
  payee_type: DisbursementPayeeType
  payee_id: string
  /** Backend may emit either `kind` or `destination_kind` depending on version. */
  kind: DestinationKind
  /** Human-readable label — backend may emit `label` or `display_label`. */
  label: string
  is_primary: boolean
  verified: boolean
  verification_method: string | null
  verified_at: string | null
  details: Record<string, unknown>
  active: boolean
  created_at: string
  updated_at: string
}

export interface CreatePaymentDestinationInput {
  payee_type: DisbursementPayeeType
  payee_id: string
  /** Backend requires the human name of the payee — used for the payee
   *  snapshot frozen onto disbursements at creation time. */
  payee_name: string
  destination_kind: DestinationKind
  display_label: string
  is_primary?: boolean
  /** Optional ISO 4217 currency code (e.g. "XOF"). */
  currency?: string
  details: Record<string, unknown>
}

export interface UpdatePaymentDestinationInput {
  display_label?: string
  is_primary?: boolean
  details?: Record<string, unknown>
}

// ─── Helpers ────────────────────────────────────────────────────────────────

function unwrap<T>(payload: ApiResponse<T> | T): T {
  if (payload && typeof payload === 'object' && 'data' in payload) {
    return (payload as ApiResponse<T>).data
  }
  return payload as T
}

/**
 * Normalise either of the two backend response shapes
 * (`{ kind, label }` vs `{ destination_kind, display_label }`) to a single
 * canonical shape consumers can rely on.
 */
function normalise(raw: Record<string, unknown>): PaymentDestination {
  return {
    id: raw.id as string,
    tenant_id: (raw.tenant_id as string) ?? '',
    payee_type: raw.payee_type as DisbursementPayeeType,
    payee_id: (raw.payee_id as string) ?? '',
    kind: ((raw.kind as DestinationKind) ?? (raw.destination_kind as DestinationKind)),
    label: ((raw.label as string) ?? (raw.display_label as string) ?? ''),
    is_primary: (raw.is_primary as boolean) ?? false,
    verified: ((raw.verified as boolean) ?? (raw.is_verified as boolean) ?? false),
    verification_method: (raw.verification_method as string | null) ?? null,
    verified_at: (raw.verified_at as string | null) ?? null,
    details: (raw.details as Record<string, unknown>) ?? {},
    active: (raw.active as boolean) ?? true,
    created_at: (raw.created_at as string) ?? '',
    updated_at: (raw.updated_at as string) ?? '',
  }
}

// ─── Service ────────────────────────────────────────────────────────────────

const BASE = '/payment-destinations'

export const paymentDestinationApi = {
  /** POST /payment-destinations — create a destination. */
  async create(input: CreatePaymentDestinationInput): Promise<PaymentDestination> {
    const res = await apiClient.post<ApiResponse<Record<string, unknown>>>(BASE, input)
    return normalise(unwrap(res.data))
  },

  /** GET /payment-destinations?payee_type=…&payee_id=… */
  async listForPayee(
    payee_type: DisbursementPayeeType,
    payee_id: string,
  ): Promise<PaymentDestination[]> {
    const res = await apiClient.get<ApiResponse<Record<string, unknown> | Record<string, unknown>[]>>(
      BASE,
      { params: { payee_type, payee_id } },
    )
    const data = unwrap(res.data)
    if (Array.isArray(data)) return data.map(normalise)
    const items = (data as { items?: Record<string, unknown>[] }).items ?? []
    return items.map(normalise)
  },

  /** GET /payment-destinations/:id */
  async getById(id: string): Promise<PaymentDestination> {
    const res = await apiClient.get<ApiResponse<Record<string, unknown>>>(`${BASE}/${id}`)
    return normalise(unwrap(res.data))
  },

  /** PATCH /payment-destinations/:id */
  async update(id: string, edits: UpdatePaymentDestinationInput): Promise<PaymentDestination> {
    const res = await apiClient.patch<ApiResponse<Record<string, unknown>>>(`${BASE}/${id}`, edits)
    return normalise(unwrap(res.data))
  },

  /** POST /payment-destinations/:id/verify */
  async verify(id: string, method: string): Promise<PaymentDestination> {
    const res = await apiClient.post<ApiResponse<Record<string, unknown>>>(
      `${BASE}/${id}/verify`,
      { method },
    )
    return normalise(unwrap(res.data))
  },

  /** DELETE /payment-destinations/:id — soft delete (sets active=false). */
  async softDelete(id: string): Promise<void> {
    await apiClient.delete(`${BASE}/${id}`)
  },
}

export default paymentDestinationApi
