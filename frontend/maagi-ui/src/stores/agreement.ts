import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiClient } from '@/services/apiClient'
import { useAuthStore } from './auth'

// Agreement types
export type AgreementType = 'standard' | 'exclusive' | 'non_exclusive' | 'custom'
export type AgreementStatus = 'draft' | 'pending_signature' | 'active' | 'expired' | 'terminated' | 'cancelled'
export type ManagementFeeType = 'percentage' | 'fixed' | 'hybrid'
export type PaymentFrequency = 'monthly' | 'quarterly' | 'annually' | 'per_transaction'
export type PropertyScope = 'all_current' | 'all_future' | 'specific' | 'portfolio'

export interface ManagementAgreement {
  id: string
  tenantId: string
  ownerId: string
  agencyId: string
  agreementNumber: string
  agreementType: AgreementType
  propertyScope: PropertyScope
  propertyIds: string[]
  startDate: string
  endDate?: string
  durationMonths?: number
  autoRenewal: boolean
  renewalNoticeDays: number
  managementFeeType: ManagementFeeType
  managementFeePercentage?: number
  managementFeeFixedAmount?: number
  managementFeeCurrency: string
  lettingCommissionPercentage?: number
  renewalCommissionPercentage?: number
  saleCommissionPercentage?: number
  servicesIncluded: Record<string, any>
  serviceExclusions: Record<string, any>
  paymentFrequency: PaymentFrequency
  paymentDueDays: number
  latePaymentFee?: number
  terminationNoticeDays: number
  earlyTerminationFee?: number
  terminationConditions?: string
  governingLaw: string
  disputeResolution: string
  regulatoryCompliance: Record<string, any>
  status: AgreementStatus
  signedByOwnerAt?: string
  signedByAgencyAt?: string
  effectiveDate?: string
  templateId?: string
  documentUrl?: string
  ownerSignatureUrl?: string
  agencySignatureUrl?: string
  witnessSignatures: Record<string, any>
  parentAgreementId?: string
  supersedesAgreementId?: string
  notes?: string
  specialTerms?: string
  metadata: Record<string, any>
  version: number
  createdAt: string
  updatedAt: string
  createdBy: string
  updatedBy: string
  
  // Calculated fields
  isActive: boolean
  isExpired: boolean
  isFullySigned: boolean
  daysUntilExpiry?: number
  requiresRenewal: boolean
  
  // Related entities
  owner?: any
  amendments?: any[]
  template?: any
  metrics?: any[]
}

export interface CreateAgreementRequest {
  ownerId: string
  agencyId: string
  agreementNumber: string
  agreementType: AgreementType
  propertyScope: PropertyScope
  propertyIds?: string[]
  startDate: string
  endDate?: string
  durationMonths?: number
  autoRenewal?: boolean
  renewalNoticeDays?: number
  managementFeeType: ManagementFeeType
  managementFeePercentage?: number
  managementFeeFixedAmount?: number
  managementFeeCurrency?: string
  lettingCommissionPercentage?: number
  renewalCommissionPercentage?: number
  saleCommissionPercentage?: number
  servicesIncluded?: Record<string, any>
  serviceExclusions?: Record<string, any>
  paymentFrequency?: PaymentFrequency
  paymentDueDays?: number
  latePaymentFee?: number
  terminationNoticeDays?: number
  earlyTerminationFee?: number
  terminationConditions?: string
  governingLaw?: string
  disputeResolution?: string
  regulatoryCompliance?: Record<string, any>
  templateId?: string
  notes?: string
  specialTerms?: string
  metadata?: Record<string, any>
}

export interface UpdateAgreementRequest {
  propertyIds?: string[]
  endDate?: string
  durationMonths?: number
  autoRenewal?: boolean
  renewalNoticeDays?: number
  managementFeeType?: ManagementFeeType
  managementFeePercentage?: number
  managementFeeFixedAmount?: number
  managementFeeCurrency?: string
  lettingCommissionPercentage?: number
  renewalCommissionPercentage?: number
  saleCommissionPercentage?: number
  servicesIncluded?: Record<string, any>
  serviceExclusions?: Record<string, any>
  paymentFrequency?: PaymentFrequency
  paymentDueDays?: number
  latePaymentFee?: number
  terminationNoticeDays?: number
  earlyTerminationFee?: number
  terminationConditions?: string
  notes?: string
  specialTerms?: string
  metadata?: Record<string, any>
}

export interface SignAgreementRequest {
  signatureUrl: string
}

export interface TerminateAgreementRequest {
  reason: string
}

export interface AgreementFilters {
  agreementType?: string
  status?: string
  ownerId?: string
  propertyId?: string
  startDateFrom?: string
  startDateTo?: string
  endDateFrom?: string
  endDateTo?: string
  signedOnly?: boolean
  expiringInDays?: number
  search?: string
  sortBy?: string
  sortOrder?: string
  page?: number
  limit?: number
}

export const useAgreementStore = defineStore('agreement', () => {
  // State
  const agreements = ref<ManagementAgreement[]>([])
  const currentAgreement = ref<ManagementAgreement | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  
  // Computed
  const totalAgreements = computed(() => agreements.value.length)
  
  const activeAgreements = computed(() => 
    agreements.value.filter(agreement => agreement.status === 'active')
  )
  
  const draftAgreements = computed(() => 
    agreements.value.filter(agreement => agreement.status === 'draft')
  )
  
  const pendingSignatureAgreements = computed(() => 
    agreements.value.filter(agreement => agreement.status === 'pending_signature')
  )
  
  const expiringAgreements = computed(() => 
    agreements.value.filter(agreement => 
      agreement.requiresRenewal && agreement.status === 'active'
    )
  )
  
  const agreementsByType = computed(() => {
    const types: Record<string, ManagementAgreement[]> = {}
    agreements.value.forEach(agreement => {
      if (!types[agreement.agreementType]) {
        types[agreement.agreementType] = []
      }
      types[agreement.agreementType].push(agreement)
    })
    return types
  })

  // Actions
  async function fetchAgreements(filters: AgreementFilters = {}) {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const params = new URLSearchParams()
      
      // Add filter parameters
      Object.entries(filters).forEach(([key, value]) => {
        if (value !== undefined && value !== null && value !== '') {
          params.append(key, String(value))
        }
      })

      const response = await apiClient.get('/agreements', { params })
      
      if (response.data?.success) {
        agreements.value = response.data.data.agreements || []
        return response.data.data
      } else {
        throw new Error(response.data?.message || 'Failed to fetch agreements')
      }
    } catch (err: any) {
      console.error('Error fetching agreements:', err)
      if (err?.response?.status === 404) {
        error.value = 'The agreements API endpoint is not yet implemented in the backend. Please check with the development team.'
      } else {
        error.value = err?.response?.data?.message || err.message || 'Failed to fetch agreements'
      }
      return []
    } finally {
      loading.value = false
    }
  }

  async function getAgreementById(id: string): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.get(`/agreements/${id}`)
      
      if (response.data?.success) {
        const agreement = response.data.data
        currentAgreement.value = agreement
        
        // Update the agreement in the list if it exists
        const index = agreements.value.findIndex(a => a.id === id)
        if (index !== -1) {
          agreements.value[index] = agreement
        }
        
        return agreement
      } else {
        throw new Error(response.data?.message || 'Agreement not found')
      }
    } catch (err: any) {
      console.error('Error fetching agreement:', err)
      error.value = err?.response?.data?.message || err.message || 'Agreement not found'
      return null
    } finally {
      loading.value = false
    }
  }

  async function createAgreement(agreementData: CreateAgreementRequest): Promise<ManagementAgreement> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.post('/agreements', agreementData)
      
      if (response.data?.success) {
        const newAgreement = response.data.data
        agreements.value.unshift(newAgreement)
        return newAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to create agreement')
      }
    } catch (err: any) {
      console.error('Error creating agreement:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to create agreement'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function updateAgreement(id: string, agreementData: UpdateAgreementRequest): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.put(`/agreements/${id}`, agreementData)
      
      if (response.data?.success) {
        const updatedAgreement = response.data.data
        
        // Update the agreement in the list
        const index = agreements.value.findIndex(agreement => agreement.id === id)
        if (index !== -1) {
          agreements.value[index] = updatedAgreement
        }
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = updatedAgreement
        }
        
        return updatedAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to update agreement')
      }
    } catch (err: any) {
      console.error('Error updating agreement:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to update agreement'
      return null
    } finally {
      loading.value = false
    }
  }

  async function deleteAgreement(id: string): Promise<boolean> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.delete(`/agreements/${id}`)
      
      if (response.data?.success) {
        // Remove from the list
        agreements.value = agreements.value.filter(agreement => agreement.id !== id)
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = null
        }
        
        return true
      } else {
        throw new Error(response.data?.message || 'Failed to delete agreement')
      }
    } catch (err: any) {
      console.error('Error deleting agreement:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to delete agreement'
      return false
    } finally {
      loading.value = false
    }
  }

  async function submitAgreementForSignature(id: string): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.patch(`/agreements/${id}`, { action: 'submit' })
      
      if (response.data?.success) {
        const updatedAgreement = response.data.data
        
        // Update the agreement in the list
        const index = agreements.value.findIndex(agreement => agreement.id === id)
        if (index !== -1) {
          agreements.value[index] = updatedAgreement
        }
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = updatedAgreement
        }
        
        return updatedAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to submit agreement for signature')
      }
    } catch (err: any) {
      console.error('Error submitting agreement for signature:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to submit agreement for signature'
      return null
    } finally {
      loading.value = false
    }
  }

  async function signAgreementByOwner(id: string, signatureData: SignAgreementRequest): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.patch(`/agreements/${id}`, { action: 'sign_owner', ...signatureData })
      
      if (response.data?.success) {
        const updatedAgreement = response.data.data
        
        // Update the agreement in the list
        const index = agreements.value.findIndex(agreement => agreement.id === id)
        if (index !== -1) {
          agreements.value[index] = updatedAgreement
        }
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = updatedAgreement
        }
        
        return updatedAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to sign agreement')
      }
    } catch (err: any) {
      console.error('Error signing agreement by owner:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to sign agreement'
      return null
    } finally {
      loading.value = false
    }
  }

  async function signAgreementByAgency(id: string, signatureData: SignAgreementRequest): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.patch(`/agreements/${id}`, { action: 'sign_agency', ...signatureData })
      
      if (response.data?.success) {
        const updatedAgreement = response.data.data
        
        // Update the agreement in the list
        const index = agreements.value.findIndex(agreement => agreement.id === id)
        if (index !== -1) {
          agreements.value[index] = updatedAgreement
        }
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = updatedAgreement
        }
        
        return updatedAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to sign agreement')
      }
    } catch (err: any) {
      console.error('Error signing agreement by agency:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to sign agreement'
      return null
    } finally {
      loading.value = false
    }
  }

  async function terminateAgreement(id: string, terminationData: TerminateAgreementRequest): Promise<ManagementAgreement | null> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const response = await apiClient.patch(`/agreements/${id}`, { action: 'terminate', ...terminationData })
      
      if (response.data?.success) {
        const updatedAgreement = response.data.data
        
        // Update the agreement in the list
        const index = agreements.value.findIndex(agreement => agreement.id === id)
        if (index !== -1) {
          agreements.value[index] = updatedAgreement
        }
        
        if (currentAgreement.value?.id === id) {
          currentAgreement.value = updatedAgreement
        }
        
        return updatedAgreement
      } else {
        throw new Error(response.data?.message || 'Failed to terminate agreement')
      }
    } catch (err: any) {
      console.error('Error terminating agreement:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to terminate agreement'
      return null
    } finally {
      loading.value = false
    }
  }

  async function fetchAgreementsByOwner(ownerId: string, page = 1, limit = 20): Promise<any> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const params = { page, limit }
      const response = await apiClient.get(`/owners/${ownerId}/agreements`, { params })
      
      if (response.data?.success) {
        return response.data.data
      } else {
        throw new Error(response.data?.message || 'Failed to fetch owner agreements')
      }
    } catch (err: any) {
      console.error('Error fetching owner agreements:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to fetch owner agreements'
      return { agreements: [], total: 0 }
    } finally {
      loading.value = false
    }
  }

  async function fetchExpiringAgreements(days = 30): Promise<ManagementAgreement[]> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const params = { days }
      const response = await apiClient.get('/agreements/expiring', { params })
      
      if (response.data?.success) {
        return response.data.data || []
      } else {
        throw new Error(response.data?.message || 'Failed to fetch expiring agreements')
      }
    } catch (err: any) {
      console.error('Error fetching expiring agreements:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to fetch expiring agreements'
      return []
    } finally {
      loading.value = false
    }
  }

  async function calculateManagementFee(id: string, rentalAmount: number): Promise<any> {
    loading.value = true
    error.value = null
    
    try {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) {
        throw new Error('Not authenticated')
      }

      const params = { rental_amount: rentalAmount }
      const response = await apiClient.get(`/agreements/${id}/calculate-fee`, { params })
      
      if (response.data?.success) {
        return response.data.data
      } else {
        throw new Error(response.data?.message || 'Failed to calculate management fee')
      }
    } catch (err: any) {
      console.error('Error calculating management fee:', err)
      error.value = err?.response?.data?.message || err.message || 'Failed to calculate management fee'
      return null
    } finally {
      loading.value = false
    }
  }

  // Utility methods
  function clearError() {
    error.value = null
  }

  function clearCurrentAgreement() {
    currentAgreement.value = null
  }

  function getAgreementStatusText(status: AgreementStatus): string {
    const statusMap: Record<AgreementStatus, string> = {
      draft: 'Draft',
      pending_signature: 'Pending Signature',
      active: 'Active',
      expired: 'Expired',
      terminated: 'Terminated',
      cancelled: 'Cancelled'
    }
    return statusMap[status] || status
  }

  function getAgreementTypeText(type: AgreementType): string {
    const typeMap: Record<AgreementType, string> = {
      standard: 'Standard',
      exclusive: 'Exclusive',
      non_exclusive: 'Non-Exclusive',
      custom: 'Custom'
    }
    return typeMap[type] || type
  }

  return {
    // State
    agreements,
    currentAgreement,
    loading,
    error,
    
    // Computed
    totalAgreements,
    activeAgreements,
    draftAgreements,
    pendingSignatureAgreements,
    expiringAgreements,
    agreementsByType,
    
    // Actions
    fetchAgreements,
    getAgreementById,
    createAgreement,
    updateAgreement,
    deleteAgreement,
    submitAgreementForSignature,
    signAgreementByOwner,
    signAgreementByAgency,
    terminateAgreement,
    fetchAgreementsByOwner,
    fetchExpiringAgreements,
    calculateManagementFee,
    
    // Utility methods
    clearError,
    clearCurrentAgreement,
    getAgreementStatusText,
    getAgreementTypeText
  }
})