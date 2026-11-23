import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export type AttributionMode = 'clearance' | 'deposit'

export interface AccountingSettings {
  attributionMode: AttributionMode
}

interface TenantCurrentResponse {
  settings?: {
    accounting?: {
      owner_statement_attribution_mode?: string
    }
  }
}

interface UpdateAccountingSettingsResponse {
  accounting: {
    attribution_mode: AttributionMode
  }
}

class AccountingSettingsApiService {
  async getAccountingSettings(): Promise<AccountingSettings> {
    const response = await apiClient.get<ApiResponse<TenantCurrentResponse>>('/tenants/current')
    const tenant = handleApiResponse(response)
    const raw = tenant?.settings?.accounting?.owner_statement_attribution_mode
    return {
      attributionMode: (raw === 'deposit' ? 'deposit' : 'clearance') as AttributionMode
    }
  }

  async updateAccountingSettings(
    attributionMode: AttributionMode,
    reason: string
  ): Promise<AccountingSettings> {
    const response = await apiClient.patch<ApiResponse<UpdateAccountingSettingsResponse>>(
      '/settings/accounting-settings',
      { attribution_mode: attributionMode, reason }
    )
    const data = handleApiResponse(response)
    return {
      attributionMode: data.accounting.attribution_mode
    }
  }
}

export const accountingSettingsApi = new AccountingSettingsApiService()
