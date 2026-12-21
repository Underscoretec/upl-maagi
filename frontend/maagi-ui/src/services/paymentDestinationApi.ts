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

export type DestinationKind =
  | 'bank_transfer'
  | 'mobile_money'
  | 'cash_pickup'
  | 'check_to_payee'
  | 'wire_swift'
  | 'other'

/** Payees, plus the agency itself for its own collection accounts (payeeId = the agency's id). */
export type AccountHolderType = DisbursementPayeeType | 'agency'

/** collection: renters pay the agency into it; payout: the agency pays the holder into it. */
export type AccountPurpose = 'collection' | 'payout'

// ─── Domain types (camelCase) ─────────────────────────────────────────────────

export interface PaymentDestination {
  id: string
  tenantId: string
  payeeType: AccountHolderType
  payeeId: string
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary: boolean
  purposes: AccountPurpose[]
  bankId: string | null
  showOnDocuments: boolean
  sortOrder: number
  notes: string
  isVerified: boolean
  verificationMethod: string | null
  verifiedAt: string | null
  /** Numbers (account number, IBAN, RIB key, routing number) come masked: "••••0008". */
  details: Record<string, unknown>
  active: boolean
  createdAt: string
  updatedAt: string
  /** When the account's number was last changed after it was created; null when it never was. */
  numberChangedAt: string | null
}

export interface CreatePaymentDestinationInput {
  payeeType: AccountHolderType
  payeeId: string
  /** The payee's name as shown on payouts (required by the API). */
  payeeName: string
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary?: boolean
  details: Record<string, unknown>
  purposes?: AccountPurpose[]
  bankId?: string | null
  showOnDocuments?: boolean
  sortOrder?: number
  notes?: string
}

export interface UpdatePaymentDestinationInput {
  displayLabel?: string
  isPrimary?: boolean
  details?: Record<string, unknown>
  bankId?: string | null
  showOnDocuments?: boolean
  sortOrder?: number
  notes?: string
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
    payeeType: raw.payee_type as AccountHolderType,
    payeeId: (raw.payee_id as string) ?? '',
    destinationKind: (raw.kind as DestinationKind) ?? (raw.destination_kind as DestinationKind),
    displayLabel: (raw.label as string) ?? (raw.display_label as string) ?? '',
    isPrimary: (raw.is_primary as boolean) ?? false,
    purposes: (raw.purposes as AccountPurpose[] | null) ?? [],
    bankId: (raw.bank_id as string | null) ?? null,
    showOnDocuments: (raw.show_on_documents as boolean) ?? false,
    sortOrder: (raw.sort_order as number) ?? 0,
    notes: (raw.notes as string) ?? '',
    isVerified: (raw.verified as boolean) ?? false,
    verificationMethod: (raw.verification_method as string | null) ?? null,
    verifiedAt: (raw.verified_at as string | null) ?? null,
    details: (raw.details as Record<string, unknown>) ?? {},
    active: (raw.active as boolean) ?? true,
    createdAt: (raw.created_at as string) ?? '',
    updatedAt: (raw.updated_at as string) ?? '',
    numberChangedAt: (raw.number_changed_at as string | undefined) ?? null,
  }
}

/** What happened to an account in one history entry. */
export type AccountChangeAction = 'created' | 'updated' | 'verified' | 'removed' | 'viewed'

/** One entry of an account's history (GET /payment-destinations/:id/history). */
export interface AccountChange {
  id: string
  action: AccountChangeAction
  changedBy: string | null
  /** The user's name; empty when unknown. */
  changedByName: string
  changedAt: string
  /** field → { from, to }; numbers are masked ("••••0008"). Empty for a view or a removal. */
  changes: Record<string, { from: unknown; to: unknown }>
}

/** One payment a collection account received (GET /payment-destinations/:id/payments). */
export interface CollectionAccountPayment {
  id: string
  payment_number: string
  payment_date: string
  amount: { amount: number; currency: string }
  method: string
  status: string
  receipt_ref?: string
  invoice_id?: string
  invoice_number?: string
  payer_name?: string
  /** The payer's title code; none for a company. */
  payer_salutation?: string
}

/** What a collection account received over a period. */
export interface CollectionAccountPayments {
  account_id: string
  from: string
  to: string
  items: CollectionAccountPayment[]
  count: number
  total_received: Array<{ amount: number; currency: string }>
  pending_count: number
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
      payee_name: input.payeeName,
      destination_kind: input.destinationKind,
      display_label: input.displayLabel,
      details: input.details,
    }
    if (input.isPrimary !== undefined) wireBody.is_primary = input.isPrimary
    if (input.purposes !== undefined) wireBody.purposes = input.purposes
    if (input.bankId) wireBody.bank_id = input.bankId
    if (input.showOnDocuments !== undefined) wireBody.show_on_documents = input.showOnDocuments
    if (input.sortOrder !== undefined) wireBody.sort_order = input.sortOrder
    if (input.notes) wireBody.notes = input.notes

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
    payeeType: AccountHolderType,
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
    if (edits.bankId) wireBody.bank_id = edits.bankId
    if (edits.showOnDocuments !== undefined) wireBody.show_on_documents = edits.showOnDocuments
    if (edits.sortOrder !== undefined) wireBody.sort_order = edits.sortOrder
    if (edits.notes !== undefined) wireBody.notes = edits.notes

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
   * GET /payment-destinations/:id/payments?from=&to= — what a collection account
   * received between two dates (YYYY-MM-DD, inclusive), to tick off against its statement.
   */
  async listPayments(id: string, from: string, to: string): Promise<CollectionAccountPayments> {
    const response = await apiClient.get<ApiResponse<CollectionAccountPayments>>(
      `${this.baseUrl}/${id}/payments`,
      { params: { from, to } },
    )
    const data = handleApiResponse(response)
    return { ...data, items: data.items ?? [], total_received: data.total_received ?? [] }
  }

  /**
   * GET /payment-destinations/:id/history — who changed or viewed the account, newest first.
   */
  async history(id: string): Promise<AccountChange[]> {
    const response = await apiClient.get<ApiResponse<Array<Record<string, unknown>>>>(
      `${this.baseUrl}/${id}/history`,
    )
    const raw = handleApiResponse(response) ?? []
    return raw.map((r) => ({
      id: r.id as string,
      action: r.action as AccountChangeAction,
      changedBy: (r.changed_by as string | undefined) ?? null,
      changedByName: (r.changed_by_name as string | undefined) ?? '',
      changedAt: (r.changed_at as string) ?? '',
      changes: (r.changes as AccountChange['changes'] | null) ?? {},
    }))
  }

  /**
   * GET /payment-destinations/:id/details — the account's numbers in full. The
   * server records the view in the account's history.
   */
  async getDetails(id: string): Promise<Record<string, unknown>> {
    const response = await apiClient.get<ApiResponse<{ id: string; details: Record<string, unknown> | null }>>(
      `${this.baseUrl}/${id}/details`,
    )
    return handleApiResponse(response)?.details ?? {}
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
