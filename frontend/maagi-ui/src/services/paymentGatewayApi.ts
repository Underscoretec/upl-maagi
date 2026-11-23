import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

/**
 * Payment gateway credential management — agency-facing BYO mobile-money
 * keys editor. Mirrors internal/modules/financial/presentation/handlers/
 * payment_provider_credential_handler.go field-for-field (snake_case wire,
 * no camelCase mapping layer needed).
 *
 * Endpoints (all under /api/v1/settings/payment-gateways):
 *   GET    ""            — payment_gateways:read   — list configured gateways (secrets masked)
 *   GET    "/available"  — payment_gateways:read   — platform-supported providers for the tenant's country
 *   PUT    "/:provider"  — payment_gateways:manage — upsert credentials (empty secret fields preserve the stored value)
 *   PATCH  "/:provider"  — payment_gateways:manage — enable/disable a provider
 *
 * Distinct from useMobileMoneyGateways (GET .../enabled, payments:read) —
 * that's the renter-facing "which buttons to show" projection with no
 * secrets/ids; this service is the credential-management CRUD surface.
 */

export type PaymentGatewayProvider = 'wave' | 'orange_money' | 'mtn_momo' | 'mock_momo' | 'pispi'
export type PaymentGatewayEnvironment = 'sandbox' | 'live'

export const PAYMENT_GATEWAY_PROVIDERS: PaymentGatewayProvider[] = [
  'wave',
  'orange_money',
  'mtn_momo',
  'mock_momo',
  'pispi',
]

/** A configured gateway credential row. Secrets are ALWAYS masked by the backend. */
export interface PaymentGatewayConfig {
  id: string
  provider: PaymentGatewayProvider
  environment: PaymentGatewayEnvironment
  merchant_id: string
  base_url: string
  api_key_masked: string
  secret_masked: string
  webhook_secret_masked: string
  /** Provider-specific non-secret settings (keys from the provider's field catalog). */
  settings?: Record<string, string>
  /** Provider-specific secrets, masked. */
  extra_secrets_masked?: Record<string, string>
  enabled: boolean
  rotated_at?: string | null
  updated_at: string
}

/** A provider-specific credential field beyond the five fixed ones. */
export interface ProviderField {
  key: string
  kind: 'text' | 'url' | 'pem'
  secret: boolean
  /** The provider cannot be enabled without a value. */
  required: boolean
  /** Environments the field applies to; absent means all. */
  environments?: PaymentGatewayEnvironment[]
}

export interface AvailableGatewaysResponse {
  country: string
  providers: PaymentGatewayProvider[]
  /** Provider → its extra fields (empty for providers without any). */
  fields?: Partial<Record<PaymentGatewayProvider, ProviderField[]>>
}

/**
 * PUT body. Leave api_key / secret_key / webhook_secret blank on an update to
 * keep the currently-stored value — the backend preserves empty secret fields
 * rather than overwriting them with blanks.
 */
export interface UpsertPaymentGatewayInput {
  environment: PaymentGatewayEnvironment
  merchant_id: string
  base_url: string
  api_key?: string
  secret_key?: string
  webhook_secret?: string
  /** Replaces the stored provider settings when present. */
  settings?: Record<string, string>
  /** Provider secrets to set; a blank value keeps the stored one. */
  extra_secrets?: Record<string, string>
  /** Stored provider secrets to remove. */
  clear_extra_secrets?: string[]
  enabled: boolean
}

/** One step of a connection test; step and code are localized client-side. */
export interface ConnectionCheck {
  step: string
  ok: boolean
  code?: string
  detail?: string
}

export interface ConnectionTestResult {
  provider: PaymentGatewayProvider
  environment: PaymentGatewayEnvironment
  ok: boolean
  checks: ConnectionCheck[]
}

export interface ToggleGatewayInput {
  action: 'enable' | 'disable'
  environment: PaymentGatewayEnvironment
}

class PaymentGatewayApiService {
  /**
   * GET /settings/payment-gateways — the tenant's configured gateway
   * credentials, secrets masked. Requires payment_gateways:read.
   */
  async list(): Promise<PaymentGatewayConfig[]> {
    const response = await apiClient.get<ApiResponse<PaymentGatewayConfig[]>>(
      '/settings/payment-gateways'
    )
    const data = handleApiResponse(response)
    return Array.isArray(data) ? data : []
  }

  /**
   * GET /settings/payment-gateways/available — the platform-supported
   * providers for the tenant's country. Drives the "add a gateway" picker.
   * Requires payment_gateways:read.
   */
  async available(): Promise<AvailableGatewaysResponse> {
    const response = await apiClient.get<ApiResponse<AvailableGatewaysResponse>>(
      '/settings/payment-gateways/available'
    )
    return handleApiResponse(response)
  }

  /**
   * PUT /settings/payment-gateways/:provider — create or update a
   * provider's credentials. Requires payment_gateways:manage.
   */
  async save(
    provider: PaymentGatewayProvider,
    input: UpsertPaymentGatewayInput
  ): Promise<PaymentGatewayConfig> {
    const response = await apiClient.put<ApiResponse<PaymentGatewayConfig>>(
      `/settings/payment-gateways/${provider}`,
      input
    )
    return handleApiResponse(response)
  }

  /**
   * PATCH /settings/payment-gateways/:provider — enable/disable a
   * provider without resending full credentials. Requires payment_gateways:manage.
   */
  async setEnabled(
    provider: PaymentGatewayProvider,
    input: ToggleGatewayInput
  ): Promise<PaymentGatewayConfig> {
    const response = await apiClient.patch<ApiResponse<PaymentGatewayConfig>>(
      `/settings/payment-gateways/${provider}`,
      input
    )
    return handleApiResponse(response)
  }

  /**
   * PATCH /settings/payment-gateways/:provider {action: "test_connection"} —
   * proves the stored credential against the provider with read-only calls.
   */
  async testConnection(
    provider: PaymentGatewayProvider,
    environment: PaymentGatewayEnvironment
  ): Promise<ConnectionTestResult> {
    const response = await apiClient.patch<ApiResponse<ConnectionTestResult>>(
      `/settings/payment-gateways/${provider}`,
      { action: 'test_connection', environment }
    )
    return handleApiResponse(response)
  }
}

export const paymentGatewayApi = new PaymentGatewayApiService()
export default paymentGatewayApi
