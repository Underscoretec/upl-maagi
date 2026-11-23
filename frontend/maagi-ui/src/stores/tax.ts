import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

// Property Tax Account Types (from tax imports)
export interface PropertyTaxAccount {
  id: string
  tenant_id: string
  owner_id: string
  owner_code?: string
  has_account_number: boolean
  account_number_last4?: string
  tax_center?: string
  accounting_post?: string
  jurisdiction_code: string
  jurisdiction_name: string
  status: 'active' | 'suspended' | 'closed' | 'pending_verification'
  registration_date?: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface PropertyTaxAccountListResponse {
  accounts: PropertyTaxAccount[]
  total: number
  offset: number
  limit: number
  has_more: boolean
}

// Tax Assessment Types
export interface TaxAssessment {
  id: string
  property_id: string
  assessment_number: string
  tax_year: number
  tax_period: string
  assessed_value: number
  tax_rate: number
  tax_amount: number
  currency: string
  tax_authority: string
  tax_authority_reference?: string
  tax_jurisdiction?: string
  property_tax_id?: string
  assessment_date: string
  issued_date: string
  due_date: string
  delinquent_date?: string
  exemption_amount: number
  adjustment_amount: number
  final_tax_amount: number
  payment_status: 'pending' | 'partial' | 'paid' | 'overdue' | 'delinquent' | 'waived'
  total_paid: number
  balance_due: number
  owner_id?: string
  owner_share_percentage?: number
  appeal_status?: 'none' | 'pending' | 'approved' | 'denied' | 'in_review'
  appeal_date?: string
  notes?: string
  created_at: string
  updated_at: string
}

export interface CreateTaxAssessmentRequest {
  property_id: string
  assessment_number: string
  tax_year: number
  tax_period: 'annual' | 'semi_annual' | 'quarterly' | 'monthly'
  assessed_value: number
  tax_rate: number
  currency: string
  tax_authority: string
  tax_authority_reference?: string
  tax_jurisdiction?: string
  property_tax_id?: string
  assessment_date: string
  issued_date: string
  due_date: string
  delinquent_date?: string
  owner_id?: string
  owner_share_percentage?: number
  property_type?: string
  property_use?: string
  land_area?: number
  building_area?: number
  notes?: string
  metadata?: Record<string, any>
}

// Tax Payment Types
export interface TaxPayment {
  id: string
  assessment_id: string
  property_id: string
  payment_number: string
  payment_type: 'regular' | 'installment' | 'penalty' | 'interest' | 'adjustment' | 'refund'
  payment_amount: number
  currency: string
  payment_date: string
  payment_method: 'bank_transfer' | 'check' | 'cash' | 'online' | 'credit_card' | 'other'
  transaction_reference?: string
  bank_reference?: string
  check_number?: string
  receipt_number?: string
  receipt_date?: string
  receipt_url?: string
  paid_by: 'owner' | 'agency' | 'tenant' | 'other'
  payer_name?: string
  payer_id?: string
  allocated_to_principal?: number
  allocated_to_penalty?: number
  allocated_to_interest?: number
  status: 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled' | 'refunded'
  processed_date?: string
  confirmation_number?: string
  created_at: string
  updated_at: string
}

export interface CreateTaxPaymentRequest {
  assessment_id: string
  property_id: string
  payment_number: string
  payment_type: 'regular' | 'installment' | 'penalty' | 'interest' | 'adjustment' | 'refund'
  payment_amount: number
  currency: string
  payment_date: string
  payment_method: 'bank_transfer' | 'check' | 'cash' | 'online' | 'credit_card' | 'other'
  transaction_reference?: string
  bank_reference?: string
  check_number?: string
  receipt_number?: string
  receipt_date?: string
  receipt_url?: string
  paid_by: 'owner' | 'agency' | 'tenant' | 'other'
  payer_name?: string
  payer_id?: string
  allocated_to_principal?: number
  allocated_to_penalty?: number
  allocated_to_interest?: number
  notes?: string
  metadata?: Record<string, any>
}

// Tax Exemption Types
export interface TaxExemption {
  id: string
  property_id: string
  exemption_type: string
  exemption_name: string
  exemption_category?: 'senior' | 'veteran' | 'disability' | 'homestead' | 'agricultural' | 'historical' | 'religious' | 'other'
  start_date: string
  end_date?: string
  tax_years?: number[]
  exemption_percentage?: number
  exemption_amount?: number
  max_exemption_amount?: number
  eligibility_criteria?: string
  requires_renewal: boolean
  renewal_frequency?: string
  next_renewal_date?: string
  certificate_number?: string
  certificate_url?: string
  supporting_documents?: string[]
  status: 'pending' | 'approved' | 'active' | 'expired' | 'suspended' | 'revoked'
  approval_date?: string
  approved_by?: string
  notes?: string
  created_at: string
  updated_at: string
}

export interface CreateTaxExemptionRequest {
  property_id: string
  exemption_type: string
  exemption_name: string
  exemption_category?: 'senior' | 'veteran' | 'disability' | 'homestead' | 'agricultural' | 'historical' | 'religious' | 'other'
  start_date: string
  end_date?: string
  tax_years?: number[]
  exemption_percentage?: number
  exemption_amount?: number
  max_exemption_amount?: number
  eligibility_criteria?: string
  requires_renewal: boolean
  renewal_frequency?: string
  next_renewal_date?: string
  certificate_number?: string
  certificate_url?: string
  supporting_documents?: string[]
  notes?: string
}

// Tax Summary Types
export interface TaxSummary {
  total_assessed: number
  total_paid: number
  total_exemptions: number
  total_owed: number
  assessment_count: number
}

export const useTaxStore = defineStore('tax', () => {
  // State
  const propertyTaxAccounts = ref<PropertyTaxAccount[]>([])
  const propertyTaxAccountsTotal = ref(0)
  const assessments = ref<TaxAssessment[]>([])
  const payments = ref<TaxPayment[]>([])
  const exemptions = ref<TaxExemption[]>([])
  const overdueAssessments = ref<TaxAssessment[]>([])
  const currentAssessment = ref<TaxAssessment | null>(null)
  const currentPayment = ref<TaxPayment | null>(null)
  const taxSummary = ref<TaxSummary | null>(null)

  const loading = ref(false)
  const error = ref<string | null>(null)

  // Getters
  const getAssessmentById = computed(() => {
    return (id: string) => assessments.value.find(a => a.id === id)
  })

  const getPaymentById = computed(() => {
    return (id: string) => payments.value.find(p => p.id === id)
  })

  const getAssessmentsByProperty = computed(() => {
    return (propertyId: string) => assessments.value.filter(a => a.property_id === propertyId)
  })

  const getPaymentsByAssessment = computed(() => {
    return (assessmentId: string) => payments.value.filter(p => p.assessment_id === assessmentId)
  })

  const getPendingAssessments = computed(() => {
    return assessments.value.filter(a => a.payment_status === 'pending')
  })

  const getOverdueAssessments = computed(() => {
    return assessments.value.filter(a => a.payment_status === 'overdue')
  })

  // Actions

  // Property Tax Account Actions
  async function fetchPropertyTaxAccounts(limit = 20, offset = 0): Promise<PropertyTaxAccountListResponse> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/accounts?limit=${limit}&offset=${offset}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch property tax accounts: ${response.statusText}`)
      }

      const result: ApiResponse<PropertyTaxAccountListResponse> = await response.json()
      const data = result.data

      propertyTaxAccounts.value = data.accounts
      propertyTaxAccountsTotal.value = data.total

      return data
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch property tax accounts'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchPropertyTaxAccountsByOwner(ownerId: string): Promise<PropertyTaxAccount[]> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/accounts/owner/${ownerId}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch property tax accounts for owner: ${response.statusText}`)
      }

      const result: ApiResponse<PropertyTaxAccount[]> = await response.json()
      return result.data
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch property tax accounts for owner'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function deletePropertyTaxAccount(id: string): Promise<void> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/accounts/${id}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to delete property tax account: ${response.statusText}`)
      }

      // Remove from local state
      propertyTaxAccounts.value = propertyTaxAccounts.value.filter(a => a.id !== id)
      propertyTaxAccountsTotal.value = Math.max(0, propertyTaxAccountsTotal.value - 1)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to delete property tax account'
      throw err
    } finally {
      loading.value = false
    }
  }

  // Tax Assessment Actions
  async function createTaxAssessment(assessmentData: CreateTaxAssessmentRequest): Promise<TaxAssessment> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch('/api/v1/tax/assessments', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        },
        body: JSON.stringify(assessmentData)
      })

      if (!response.ok) {
        throw new Error(`Failed to create tax assessment: ${response.statusText}`)
      }

      const result: ApiResponse<TaxAssessment> = await response.json()
      const assessment = result.data

      assessments.value.unshift(assessment)
      return assessment
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create tax assessment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchTaxAssessment(id: string): Promise<TaxAssessment> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/${id}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch tax assessment: ${response.statusText}`)
      }

      const result: ApiResponse<TaxAssessment> = await response.json()
      const assessment = result.data

      currentAssessment.value = assessment
      
      // Update in list if exists
      const index = assessments.value.findIndex(a => a.id === id)
      if (index !== -1) {
        assessments.value[index] = assessment
      }

      return assessment
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch tax assessment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function updateTaxAssessment(id: string, updates: Partial<TaxAssessment>): Promise<TaxAssessment> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/${id}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        },
        body: JSON.stringify(updates)
      })

      if (!response.ok) {
        throw new Error(`Failed to update tax assessment: ${response.statusText}`)
      }

      const result: ApiResponse<TaxAssessment> = await response.json()
      const assessment = result.data

      // Update in list
      const index = assessments.value.findIndex(a => a.id === id)
      if (index !== -1) {
        assessments.value[index] = assessment
      }

      if (currentAssessment.value?.id === id) {
        currentAssessment.value = assessment
      }

      return assessment
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to update tax assessment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function deleteTaxAssessment(id: string): Promise<void> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/${id}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to delete tax assessment: ${response.statusText}`)
      }

      // Remove from list
      assessments.value = assessments.value.filter(a => a.id !== id)

      if (currentAssessment.value?.id === id) {
        currentAssessment.value = null
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to delete tax assessment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchTaxAssessmentsByProperty(propertyId: string, limit = 10, offset = 0): Promise<{ assessments: TaxAssessment[], total: number }> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/properties/${propertyId}/tax/assessments?limit=${limit}&offset=${offset}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch property tax assessments: ${response.statusText}`)
      }

      const result: ApiResponse<PaginatedResponse<TaxAssessment>> = await response.json()
      const { data: propertyAssessments, total } = result.data

      // Update store with new assessments
      propertyAssessments.forEach(assessment => {
        const existingIndex = assessments.value.findIndex(a => a.id === assessment.id)
        if (existingIndex !== -1) {
          assessments.value[existingIndex] = assessment
        } else {
          assessments.value.push(assessment)
        }
      })

      return { assessments: propertyAssessments, total }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch property tax assessments'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchOverdueAssessments(limit = 10, offset = 0): Promise<{ assessments: TaxAssessment[], total: number }> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/overdue?limit=${limit}&offset=${offset}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch overdue assessments: ${response.statusText}`)
      }

      const result: ApiResponse<PaginatedResponse<TaxAssessment>> = await response.json()
      const { data: overdue, total } = result.data

      overdueAssessments.value = overdue
      return { assessments: overdue, total }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch overdue assessments'
      throw err
    } finally {
      loading.value = false
    }
  }

  // Tax Payment Actions
  async function recordTaxPayment(paymentData: CreateTaxPaymentRequest): Promise<TaxPayment> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch('/api/v1/tax/payments', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        },
        body: JSON.stringify(paymentData)
      })

      if (!response.ok) {
        throw new Error(`Failed to record tax payment: ${response.statusText}`)
      }

      const result: ApiResponse<TaxPayment> = await response.json()
      const payment = result.data

      payments.value.unshift(payment)
      
      // Refresh the related assessment to update payment status
      if (paymentData.assessment_id) {
        await fetchTaxAssessment(paymentData.assessment_id)
      }

      return payment
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to record tax payment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchTaxPayment(id: string): Promise<TaxPayment> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/payments/${id}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch tax payment: ${response.statusText}`)
      }

      const result: ApiResponse<TaxPayment> = await response.json()
      const payment = result.data

      currentPayment.value = payment
      
      // Update in list if exists
      const index = payments.value.findIndex(p => p.id === id)
      if (index !== -1) {
        payments.value[index] = payment
      }

      return payment
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch tax payment'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function fetchTaxPaymentsByAssessment(assessmentId: string): Promise<TaxPayment[]> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/${assessmentId}/payments`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch assessment payments: ${response.statusText}`)
      }

      const result: ApiResponse<{ data: TaxPayment[], count: number }> = await response.json()
      const assessmentPayments = result.data.data

      // Update store with new payments
      assessmentPayments.forEach(payment => {
        const existingIndex = payments.value.findIndex(p => p.id === payment.id)
        if (existingIndex !== -1) {
          payments.value[existingIndex] = payment
        } else {
          payments.value.push(payment)
        }
      })

      return assessmentPayments
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch assessment payments'
      throw err
    } finally {
      loading.value = false
    }
  }

  // Tax Exemption Actions
  async function createTaxExemption(exemptionData: CreateTaxExemptionRequest): Promise<void> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch('/api/v1/tax/exemptions', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        },
        body: JSON.stringify(exemptionData)
      })

      if (!response.ok) {
        throw new Error(`Failed to create tax exemption: ${response.statusText}`)
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create tax exemption'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function applyExemptionToAssessment(assessmentId: string, exemptionId: string): Promise<void> {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(`/api/v1/tax/assessments/${assessmentId}/exemptions/${exemptionId}/apply`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to apply exemption: ${response.statusText}`)
      }

      // Refresh the assessment to show updated exemption amount
      await fetchTaxAssessment(assessmentId)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to apply exemption'
      throw err
    } finally {
      loading.value = false
    }
  }

  // Tax Summary Actions
  async function fetchTaxSummaryByProperty(propertyId: string, year?: number): Promise<TaxSummary> {
    loading.value = true
    error.value = null

    try {
      const yearParam = year ? `?year=${year}` : ''
      const response = await fetch(`/api/v1/properties/${propertyId}/tax/summary${yearParam}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
        }
      })

      if (!response.ok) {
        throw new Error(`Failed to fetch tax summary: ${response.statusText}`)
      }

      const result: ApiResponse<TaxSummary> = await response.json()
      const summary = result.data

      taxSummary.value = summary
      return summary
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch tax summary'
      throw err
    } finally {
      loading.value = false
    }
  }

  // Utility Actions
  function clearError() {
    error.value = null
  }

  function resetStore() {
    assessments.value = []
    payments.value = []
    exemptions.value = []
    overdueAssessments.value = []
    currentAssessment.value = null
    currentPayment.value = null
    taxSummary.value = null
    error.value = null
    loading.value = false
  }

  return {
    // State
    propertyTaxAccounts,
    propertyTaxAccountsTotal,
    assessments,
    payments,
    exemptions,
    overdueAssessments,
    currentAssessment,
    currentPayment,
    taxSummary,
    loading,
    error,

    // Getters
    getAssessmentById,
    getPaymentById,
    getAssessmentsByProperty,
    getPaymentsByAssessment,
    getPendingAssessments,
    getOverdueAssessments,

    // Actions
    fetchPropertyTaxAccounts,
    fetchPropertyTaxAccountsByOwner,
    deletePropertyTaxAccount,
    createTaxAssessment,
    fetchTaxAssessment,
    updateTaxAssessment,
    deleteTaxAssessment,
    fetchTaxAssessmentsByProperty,
    fetchOverdueAssessments,
    recordTaxPayment,
    fetchTaxPayment,
    fetchTaxPaymentsByAssessment,
    createTaxExemption,
    applyExemptionToAssessment,
    fetchTaxSummaryByProperty,
    clearError,
    resetStore
  }
})