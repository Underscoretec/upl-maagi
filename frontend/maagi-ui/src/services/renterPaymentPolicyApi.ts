import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// Renter pay-toward-account policy (proposal #988). Both flags default ON
// platform-wide; an agency opts OUT here. Backed by
// TenantSettings.RenterPayment (PATCH /settings/renter-payment-policy).
export interface RenterPaymentPolicy {
  allowPartialPayments: boolean
  allowOverpayment: boolean
}

interface TenantCurrentResponse {
  settings?: {
    renter_payment?: {
      allow_partial_payments?: boolean
      allow_overpayment?: boolean
    }
  }
}

interface UpdateRenterPaymentPolicyResponse {
  allow_partial_payments: boolean
  allow_overpayment: boolean
}

class RenterPaymentPolicyApiService {
  async get(): Promise<RenterPaymentPolicy> {
    const response = await apiClient.get<ApiResponse<TenantCurrentResponse>>('/tenants/current')
    const tenant = handleApiResponse(response)
    const rp = tenant?.settings?.renter_payment ?? {}
    // nil / unset → default ON; only an explicit false disables.
    return {
      allowPartialPayments: rp.allow_partial_payments !== false,
      allowOverpayment: rp.allow_overpayment !== false,
    }
  }

  async update(policy: RenterPaymentPolicy, reason: string): Promise<RenterPaymentPolicy> {
    const response = await apiClient.patch<ApiResponse<UpdateRenterPaymentPolicyResponse>>(
      '/settings/renter-payment-policy',
      {
        allow_partial_payments: policy.allowPartialPayments,
        allow_overpayment: policy.allowOverpayment,
        reason,
      },
    )
    const data = handleApiResponse(response)
    return {
      allowPartialPayments: data.allow_partial_payments,
      allowOverpayment: data.allow_overpayment,
    }
  }
}

export const renterPaymentPolicyApi = new RenterPaymentPolicyApiService()
