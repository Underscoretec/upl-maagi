/**
 * Payment Method catalog API.
 *
 * Backend: GET /api/v1/payments/methods (PR #474)
 *
 * Returns the canonical list of supported payment methods with localized
 * labels (en/fr) and metadata about required fields (e.g. cheque-specific
 * inputs). Frontends should call this on mount to populate method pickers
 * — replaces the hardcoded list which omitted bank_deposit / moov_money.
 */
import { apiClient } from './apiClient'
import type { PaymentMethod } from './rentalPaymentApi'

export interface PaymentMethodFieldSpec {
  name: string
  required: boolean
  type: string
}

export interface PaymentMethodOption {
  code: PaymentMethod
  label_en: string
  label_fr: string
  requires_fields: PaymentMethodFieldSpec[]
  sort_order: number
}

interface PaymentMethodsResponse {
  data: { items: PaymentMethodOption[] }
}

/**
 * Fetch the supported payment methods, sorted by `sort_order`.
 *
 * Throws on network/permission errors so callers can fall back to a static
 * list if needed.
 */
export async function listPaymentMethods(): Promise<PaymentMethodOption[]> {
  const res = await apiClient.get<PaymentMethodsResponse>('/payments/methods')
  const items = res.data?.data?.items ?? []
  return [...items].sort((a, b) => a.sort_order - b.sort_order)
}

export const paymentMethodApi = { listPaymentMethods }
