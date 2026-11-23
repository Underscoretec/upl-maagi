/**
 * Payment Destination API Service
 *
 * Typed wrapper over apiClient for the payment destination domain.
 * All camelCase TS types are mapped to snake_case at the wire boundary — explicit
 * field-by-field (no recursive transform library).
 *
 * Backend source of truth:
 *   internal/modules/financial/presentation/dto/payment_destination_dto.go
 *   docs/api/paths/disbursements.yaml (payment-destinations section)
 */

import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { DisbursementPayeeType } from './disbursementApi'

// ─── Enum types ───────────────────────────────────────────────────────────────

// Note: 'bank_transfer' is the backend canonical name; 'bank_account' is the
// older FE label kept for backwards compat. Both describe the same destination
// type — the i18n dictionary maps both to the same human-readable label, and
// destinationKind.ts treats them the same in component renderers.
export type DestinationKind =
  | 'bank_account'
  | 'bank_transfer'
  | 'mobile_money'
  | 'cash_pickup'
  | 'check_to_payee'
  | 'wire_swift'
  | 'other'

// ─── Domain types (camelCase) ─────────────────────────────────────────────────

export interface PaymentDestination {
  id: string
  tenantId: string
  payeeType: DisbursementPayeeType
  payeeId: string
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary: boolean
  isVerified: boolean
  verificationMethod: string | null
  verifiedAt: string | null
  details: Record<string, unknown>
  active: boolean
  createdAt: string
  updatedAt: string
}

export interface CreatePaymentDestinationInput {
  payeeType: DisbursementPayeeType
  payeeId: string
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary?: boolean
  details: Record<string, unknown>
}

export interface UpdatePaymentDestinationInput {
  displayLabel?: string
  isPrimary?: boolean
  details?: Record<string, unknown>
}

// ─── Wire-shape helper ────────────────────────────────────────────────────────

/**
 * Maps a raw snake_case API response object to the camelCase PaymentDestination type.
 * All field mappings are explicit.
 *
 * Backend field name notes (from payment_destination_dto.go):
 *   - kind        → destinationKind
 *   - label       → displayLabel
 *   - verified    → isVerified
 */
function toPaymentDestination(raw: Record<string, unknown>): PaymentDestination {
  return {
    id: raw.id as string,
    tenantId: (raw.tenant_id as string) ?? '',
    payeeType: raw.payee_type as DisbursementPayeeType,
    payeeId: (raw.payee_id as string) ?? '',
    destinationKind: (raw.kind as DestinationKind) ?? (raw.destination_kind as DestinationKind),
    displayLabel: (raw.label as string) ?? (raw.display_label as string) ?? '',
    isPrimary: (raw.is_primary as boolean) ?? false,
    isVerified: (raw.verified as boolean) ?? false,
    verificationMethod: (raw.verification_method as string | null) ?? null,
    verifiedAt: (raw.verified_at as string | null) ?? null,
    details: (raw.details as Record<string, unknown>) ?? {},
    active: (raw.active as boolean) ?? true,
    createdAt: (raw.created_at as string) ?? '',
    updatedAt: (raw.updated_at as string) ?? '',
  }
}

// ─── Service class ────────────────────────────────────────────────────────────

class PaymentDestinationApi {
  private readonly baseUrl = '/payment-destinations'

  /**
   * POST /payment-destinations — create a payment destination.
   * Maps camelCase input → snake_case wire body explicitly.
   */
  async create(input: CreatePaymentDestinationInput): Promise<PaymentDestination> {
    const wireBody: Record<string, unknown> = {
      payee_type: input.payeeType,
      payee_id: input.payeeId,
      destination_kind: input.destinationKind,
      display_label: input.displayLabel,
      details: input.details,
    }
    if (input.isPrimary !== undefined) wireBody.is_primary = input.isPrimary

    const response = await apiClient.post<ApiResponse<Record<string, unknown>>>(
      this.baseUrl,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toPaymentDestination(raw)
  }

  /**
   * GET /payment-destinations?payee_type=…&payee_id=… — list for one payee.
   * Returns the items array directly (backend wraps in { items, total }).
   */
  async listForPayee(
    payeeType: DisbursementPayeeType,
    payeeId: string,
  ): Promise<PaymentDestination[]> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      this.baseUrl,
      { params: { payee_type: payeeType, payee_id: payeeId } },
    )
    const raw = handleApiResponse(response)
    const rawItems = (raw.items as Record<string, unknown>[]) ?? (raw as unknown as Record<string, unknown>[])
    if (Array.isArray(rawItems)) {
      return rawItems.map(toPaymentDestination)
    }
    // Fallback: the response itself might be an array
    if (Array.isArray(raw)) {
      return (raw as unknown as Record<string, unknown>[]).map(toPaymentDestination)
    }
    return []
  }

  /**
   * GET /payment-destinations/:id — fetch a single destination.
   */
  async getById(id: string): Promise<PaymentDestination> {
    const response = await apiClient.get<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
    )
    const raw = handleApiResponse(response)
    return toPaymentDestination(raw)
  }

  /**
   * PATCH /payment-destinations/:id — update label, primary flag, or details.
   * Maps camelCase input → snake_case wire body explicitly.
   */
  async update(id: string, edits: UpdatePaymentDestinationInput): Promise<PaymentDestination> {
    const wireBody: Record<string, unknown> = {}
    if (edits.displayLabel !== undefined) wireBody.display_label = edits.displayLabel
    if (edits.isPrimary !== undefined) wireBody.is_primary = edits.isPrimary
    if (edits.details !== undefined) wireBody.details = edits.details

    const response = await apiClient.patch<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toPaymentDestination(raw)
  }

  /**
   * PATCH /payment-destinations/:id { action: "verify" } — mark as verified.
   * Maps the method string to snake_case wire body.
   */
  async verify(id: string, method: string): Promise<PaymentDestination> {
    const wireBody = { action: 'verify', method }

    const response = await apiClient.patch<ApiResponse<Record<string, unknown>>>(
      `${this.baseUrl}/${id}`,
      wireBody,
    )
    const raw = handleApiResponse(response)
    return toPaymentDestination(raw)
  }

  /**
   * DELETE /payment-destinations/:id — soft delete (sets active=false).
   * Backend returns 204 No Content.
   */
  async softDelete(id: string): Promise<void> {
    await apiClient.delete<ApiResponse<void>>(
      `${this.baseUrl}/${id}`,
    )
  }
}

export const paymentDestinationApi = new PaymentDestinationApi()
export default paymentDestinationApi
