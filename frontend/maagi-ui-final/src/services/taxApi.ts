/**
 * Property tax API: accounts (owner-level NCC/tax ID per jurisdiction) and assessments.
 * Backend: /api/v1/tax/accounts, /api/v1/tax/assessments (internal/modules/tax).
 */
import { apiClient } from './apiClient'
import type { AxiosInstance } from 'axios'
import type {
  PropertyTaxAccount,
  PropertyTaxAccountListResponse,
  CreatePropertyTaxAccountRequest,
  UpdatePropertyTaxAccountRequest,
  PropertyTaxAssessment,
  TaxAssessmentsPaginatedResponse,
  CreatePropertyTaxAssessmentRequest,
  CreatePropertyLevelTaxAccountRequest,
  TaxDashboardSummary,
  TaxDeclarationListResponse,
  TaxDeclarationDetail,
  TaxPaymentListResponse,
  TaxPaymentResponse,
  CreateTaxPaymentRequest,
  LegalProceedingListResponse,
  LegalProceedingStats,
  CollectionSummaryReport,
  DelinquencyReport,
  PaymentTrendsReport,
  OwnerStatusReport,
} from '@/types/tax'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

class TaxApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  // —— Property Tax Accounts (owner-level) ——

  async listAccounts(params?: {
    limit?: number
    offset?: number
  }): Promise<PropertyTaxAccountListResponse> {
    const response = await this.client.get<ApiResponse<PropertyTaxAccountListResponse>>(
      '/tax/accounts',
      {
        params: { limit: params?.limit ?? 20, offset: params?.offset ?? 0 },
      },
    )
    return response.data.data
  }

  async getAccount(id: string): Promise<PropertyTaxAccount> {
    const response = await this.client.get<ApiResponse<PropertyTaxAccount>>(`/tax/accounts/${id}`)
    return response.data.data
  }

  async createAccount(payload: CreatePropertyTaxAccountRequest): Promise<PropertyTaxAccount> {
    const response = await this.client.post<ApiResponse<PropertyTaxAccount>>(
      '/tax/accounts',
      payload,
    )
    return response.data.data
  }

  async updateAccount(
    id: string,
    payload: UpdatePropertyTaxAccountRequest,
  ): Promise<PropertyTaxAccount> {
    const response = await this.client.patch<ApiResponse<PropertyTaxAccount>>(
      `/tax/accounts/${id}`,
      payload,
    )
    return response.data.data
  }

  async deleteAccount(id: string): Promise<void> {
    await this.client.delete(`/tax/accounts/${id}`)
  }

  async listAccountsByOwner(ownerId: string): Promise<PropertyTaxAccount[]> {
    const response = await this.client.get<ApiResponse<PropertyTaxAccount[]>>(
      `/tax/accounts/owner/${ownerId}`,
    )
    const data = response.data.data
    return Array.isArray(data) ? data : []
  }

  async suspendAccount(id: string): Promise<PropertyTaxAccount> {
    const response = await this.client.post<ApiResponse<PropertyTaxAccount>>(
      `/tax/accounts/${id}/suspend`,
    )
    return response.data.data
  }

  async activateAccount(id: string): Promise<PropertyTaxAccount> {
    const response = await this.client.post<ApiResponse<PropertyTaxAccount>>(
      `/tax/accounts/${id}/activate`,
    )
    return response.data.data
  }

  async setAccountNumber(id: string, accountNumber: string): Promise<PropertyTaxAccount> {
    const response = await this.client.put<ApiResponse<PropertyTaxAccount>>(
      `/tax/accounts/${id}/account-number`,
      { account_number: accountNumber },
    )
    return response.data.data
  }

  /**
   * Create a property-level tax account (tax.tax_accounts).
   * Backend required: POST /api/v1/tax/property-accounts must be implemented (ConsolidatedTaxHandler.CreateTaxAccount).
   */
  async createPropertyLevelAccount(
    payload: CreatePropertyLevelTaxAccountRequest,
  ): Promise<{ id: string; property_id: string; owner_id: string }> {
    const response = await this.client.post<
      ApiResponse<{ id: string; property_id: string; owner_id: string }>
    >('/tax/property-accounts', payload)
    return response.data.data
  }

  // —— Property Tax Assessments ——

  async getAssessment(id: string): Promise<PropertyTaxAssessment> {
    const response = await this.client.get<ApiResponse<PropertyTaxAssessment>>(
      `/tax/assessments/${id}`,
    )
    return response.data.data
  }

  async createAssessment(payload: CreatePropertyTaxAssessmentRequest): Promise<PropertyTaxAssessment> {
    const response = await this.client.post<ApiResponse<PropertyTaxAssessment>>(
      '/tax/assessments',
      payload,
    )
    return response.data.data
  }

  async listAssessmentsByOwner(
    ownerId: string,
    params?: { limit?: number; offset?: number; property_manager_id?: string },
  ): Promise<TaxAssessmentsPaginatedResponse> {
    const response = await this.client.get<ApiResponse<TaxAssessmentsPaginatedResponse>>(
      `/tax/assessments/owner/${ownerId}`,
      {
        params: {
          limit: params?.limit ?? 20,
          offset: params?.offset ?? 0,
          property_manager_id: params?.property_manager_id,
        },
      },
    )
    const raw = response.data.data as {
      data?: PropertyTaxAssessment[]
      total?: number
      limit?: number
      offset?: number
    }
    return {
      data: Array.isArray(raw?.data) ? raw.data : [],
      total: typeof raw?.total === 'number' ? raw.total : 0,
      limit: typeof raw?.limit === 'number' ? raw.limit : 20,
      offset: typeof raw?.offset === 'number' ? raw.offset : 0,
    }
  }

  // —— Agency Tax Center (dashboard, declarations, payments) ——
  // Backend: GET /api/v1/tax/dashboard, /tax/declarations, /tax/payments

  async getTaxDashboard(year?: number): Promise<TaxDashboardSummary> {
    const response = await this.client.get<ApiResponse<TaxDashboardSummary>>('/tax/dashboard', {
      params: year ? { year } : {},
    })
    return response.data.data
  }

  async listDeclarations(params?: {
    year?: number
    limit?: number
    offset?: number
  }): Promise<TaxDeclarationListResponse> {
    const year = params?.year ?? new Date().getFullYear()
    const response = await this.client.get<ApiResponse<TaxDeclarationListResponse>>(
      '/tax/declarations',
      {
        params: {
          year,
          limit: params?.limit ?? 20,
          offset: params?.offset ?? 0,
        },
      },
    )
    const raw = response.data.data as TaxDeclarationListResponse
    return {
      declarations: raw?.declarations ?? [],
      total: typeof raw?.total === 'number' ? raw.total : 0,
      limit: typeof raw?.limit === 'number' ? raw.limit : 20,
      offset: typeof raw?.offset === 'number' ? raw.offset : 0,
    }
  }

  async listPayments(params?: {
    limit?: number
    offset?: number
    tax_year?: number
    start_date?: string
    end_date?: string
    payment_method?: string
  }): Promise<TaxPaymentListResponse> {
    const response = await this.client.get<ApiResponse<TaxPaymentListResponse>>('/tax/payments', {
      params: params ?? { limit: 50, offset: 0 },
    })
    const raw = response.data.data as TaxPaymentListResponse & {
      payments?: TaxPaymentListResponse['payments']
    }
    return {
      payments: raw?.payments ?? [],
      total: typeof raw?.total === 'number' ? raw.total : 0,
    }
  }

  async getDeclaration(id: string): Promise<TaxDeclarationDetail> {
    const response = await this.client.get<ApiResponse<TaxDeclarationDetail>>(
      `/tax/declarations/${id}`,
    )
    return response.data.data
  }

  async recordPayment(payload: CreateTaxPaymentRequest): Promise<TaxPaymentResponse> {
    const response = await this.client.post<ApiResponse<TaxPaymentResponse>>(
      '/tax/payments',
      payload,
    )
    return response.data.data
  }

  // —— Legal proceedings ——
  // Backend: GET /api/v1/tax/legal-proceedings, GET /tax/legal-proceedings/stats

  async listLegalProceedings(params?: {
    status?: string
    proceeding_type?: string
    tax_account_id?: string
    limit?: number
    offset?: number
  }): Promise<LegalProceedingListResponse> {
    const response = await this.client.get<ApiResponse<LegalProceedingListResponse>>(
      '/tax/legal-proceedings',
      { params: params ?? {} },
    )
    const raw = response.data.data as LegalProceedingListResponse
    return {
      proceedings: raw?.proceedings ?? [],
      total: typeof raw?.total === 'number' ? raw.total : 0,
      limit: typeof raw?.limit === 'number' ? raw.limit : 20,
      offset: typeof raw?.offset === 'number' ? raw.offset : 0,
    }
  }

  async getLegalProceedingStats(): Promise<LegalProceedingStats> {
    const response = await this.client.get<ApiResponse<LegalProceedingStats>>(
      '/tax/legal-proceedings/stats',
    )
    return response.data.data
  }

  // —— Tax reports ——
  // Backend: GET /api/v1/tax/reports/collection-summary, delinquency, payment-trends, owner-status

  async getCollectionSummary(year: number): Promise<CollectionSummaryReport> {
    const response = await this.client.get<ApiResponse<CollectionSummaryReport>>(
      '/tax/reports/collection-summary',
      { params: { year } },
    )
    return response.data.data
  }

  async getDelinquencyReport(year: number): Promise<DelinquencyReport> {
    const response = await this.client.get<ApiResponse<DelinquencyReport>>(
      '/tax/reports/delinquency',
      { params: { year } },
    )
    return response.data.data
  }

  async getPaymentTrends(year: number): Promise<PaymentTrendsReport> {
    const response = await this.client.get<ApiResponse<PaymentTrendsReport>>(
      '/tax/reports/payment-trends',
      { params: { year } },
    )
    return response.data.data
  }

  async getOwnerStatusReport(
    year: number,
    params?: { limit?: number; offset?: number },
  ): Promise<OwnerStatusReport> {
    const response = await this.client.get<ApiResponse<OwnerStatusReport>>(
      '/tax/reports/owner-status',
      { params: { year, ...params } },
    )
    return response.data.data
  }
}

export const taxApi = new TaxApiService()
