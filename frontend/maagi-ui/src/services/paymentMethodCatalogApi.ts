import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { PaymentMethodRequiredField } from '@/types/payments'

/**
 * Payment Method Catalog Phase 2, Stage C — tenant editor read/write.
 *
 * Distinct from the `paymentMethods` store (GET /payments/methods, financial
 * module): this service backs the agency-facing editor, which needs the FULL
 * resolved L0+L1 baseline overlaid with the tenant's L2 override, INCLUDING
 * disabled methods, each tagged with its provenance (default | override |
 * custom). See internal/shared/customizations/payment_method.go for the
 * backend-side contract this mirrors field-for-field (already snake_case on
 * both sides — no camelCase mapping layer needed, unlike leaseDefaultsApi).
 */

export type PaymentMethodCatalogSource = 'default' | 'override' | 'custom'

export interface PaymentMethodCatalogEntry {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
  settles_async: boolean
  requires_fields: PaymentMethodRequiredField[]
  enabled: boolean
  source: PaymentMethodCatalogSource
}

/** One entry of the PUT payload — wire-identical to customizations.PaymentMethodDef (no `source`, it's not part of the write contract). */
export interface PaymentMethodCatalogPutEntry {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
  settles_async: boolean
  requires_fields: PaymentMethodRequiredField[]
  enabled: boolean
}

interface GetPaymentMethodCatalogResponseWire {
  methods: PaymentMethodCatalogEntry[]
}

interface ReplacePaymentMethodCatalogResponseWire {
  payment_method_catalog: PaymentMethodCatalogPutEntry[]
}

class PaymentMethodCatalogApiService {
  /**
   * GET /settings/payment-method-catalog — the provenance-tagged
   * read. Returns the tenant's full inherited baseline including disabled
   * methods. Callers should be ready to catch a MAAGIApiError with code
   * TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE (HTTP 503) — the catalog
   * feature not being wired in a given deployment is a soft-error condition,
   * not a hard failure.
   */
  async get(): Promise<PaymentMethodCatalogEntry[]> {
    const response = await apiClient.get<ApiResponse<GetPaymentMethodCatalogResponseWire>>(
      '/settings/payment-method-catalog'
    )
    const data = handleApiResponse(response)
    return data.methods ?? []
  }

  /**
   * PUT /settings/payment-method-catalog — full-replace of the
   * tenant's L2 override list. Callers are responsible for building `entries`
   * as the override diff (see paymentMethodCatalogDiff.buildPaymentMethodCatalogPayload) —
   * this method sends exactly what it's given, no additional filtering.
   */
  async replace(
    entries: PaymentMethodCatalogPutEntry[],
    reason: string
  ): Promise<PaymentMethodCatalogPutEntry[]> {
    const response = await apiClient.put<ApiResponse<ReplacePaymentMethodCatalogResponseWire>>(
      '/settings/payment-method-catalog',
      { payment_method_catalog: entries, reason }
    )
    const data = handleApiResponse(response)
    return data.payment_method_catalog ?? []
  }
}

export const paymentMethodCatalogApi = new PaymentMethodCatalogApiService()
