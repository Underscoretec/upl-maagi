import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiClient, isSessionExpiredRedirect } from '@/services/apiClient'
import { useAuthStore } from './auth'
import type { Property } from '@/types/property'

// Owner types as defined in the backend domain model
export type OwnerType = 'individual' | 'company' | 'trust' | 'partnership' | 'joint_tenancy'

// Helper to check if owner type is non-individual (uses companyName)
export function isNonIndividualOwnerType(ownerType: OwnerType): boolean {
  return ownerType === 'company' || ownerType === 'trust' || ownerType === 'partnership' || ownerType === 'joint_tenancy'
}

export interface Owner {
  id: string
  email: string
  firstName: string
  lastName: string
  companyName?: string
  managerName?: string
  salutation?: string // title code (mr, mrs, miss, dr, me, pr); '' = none
  managerSalutation?: string // the manager's title code
  phone?: string
  secondaryPhone?: string
  userType: 'owner'
  status: string
  ownerType: OwnerType
  ownerCode?: string // Human-readable code (format: P-XXXXX)
  verificationStatus?: string
  invitationStatus?: 'none' | 'pending' | 'accepted' | 'expired'
  hasLinkedUser?: boolean
  profession?: string
  nationality?: string
  dateOfBirth?: string
  placeOfBirth?: string
  address?: {
    street?: string
    city?: string
    region?: string
    postalCode?: string
    country?: string
  }
  taxInfo?: {
    taxManagementPreference?: string
    defaultCommissionType?: string
    defaultCommissionValue?: number
  }
  // Identity documents (masked for security)
  passportNumber?: string  // Masked value from API
  nationalId?: string      // Masked value from API
  taxId?: string           // Masked value from API
  hasIdentityDocs?: boolean
  // Financial fields (from backend)
  properties_count?: number
  propertiesCount?: number
  metadata?: any
  createdAt: string
  updatedAt: string
  version?: number
}

export interface CreateOwnerRequest {
  email: string
  firstName: string
  lastName: string
  companyName?: string
  managerName?: string
  salutation?: string // title code (mr, mrs, miss, dr, me, pr); '' = none
  managerSalutation?: string // the manager's title code
  phone?: string
  secondaryPhone?: string
  ownerType: OwnerType
  sendInvitation?: boolean
  // Identity documents (will be encrypted at rest)
  passportNumber?: string
  nationalId?: string
  taxId?: string
  metadata?: any
}

export interface UpdateOwnerRequest {
  firstName?: string
  lastName?: string
  companyName?: string
  managerName?: string
  salutation?: string // title code (mr, mrs, miss, dr, me, pr); '' = none
  managerSalutation?: string // the manager's title code
  email?: string
  phone?: string
  secondaryPhone?: string
  status?: string
  verificationStatus?: string
  profession?: string
  nationality?: string
  dateOfBirth?: string
  placeOfBirth?: string
  // Identity documents (will be encrypted at rest)
  passportNumber?: string
  nationalId?: string
  taxId?: string
  address?: {
    street?: string
    city?: string
    region?: string
    postalCode?: string
    country?: string
  }
  taxInfo?: {
    taxManagementPreference?: string
    defaultCommissionType?: string
    defaultCommissionValue?: number
  }
  metadata?: any
}

export const useOwnerStore = defineStore('owner', () => {
  // State
  const owners = ref<Owner[]>([])
  const ownerProperties = ref<Map<string, Property[]>>(new Map())
  const isLoading = ref(false)
  const isCreating = ref(false)
  const error = ref<string | null>(null)
  const lastFetchTime = ref<number | null>(null)

  // Getters
  const totalOwners = computed(() => owners.value.length)
  
  const activeOwners = computed(() => 
    owners.value.filter(owner => owner.status === 'active')
  )

  const individualOwners = computed(() =>
    owners.value.filter(owner => owner.ownerType === 'individual')
  )

  const corporateOwners = computed(() =>
    owners.value.filter(owner => isNonIndividualOwnerType(owner.ownerType))
  )

  // Getter for owner properties
  const getOwnerPropertiesById = (ownerId: string) => {
    return ownerProperties.value.get(ownerId) || []
  }

  // Track if we're currently fetching to prevent race conditions
  const isFetching = ref(false)

  // Actions
  async function fetchOwners(): Promise<Owner[]> {
    // Prevent concurrent fetches which can cause race conditions
    if (isFetching.value) {
      console.log('fetchOwners: Already fetching, returning current owners')
      return owners.value
    }

    // If we have data and recently fetched, skip
    const now = Date.now()
    if (owners.value.length > 0 && lastFetchTime.value && (now - lastFetchTime.value) < 5000) {
      console.log('fetchOwners: Recently fetched, returning cached owners')
      return owners.value
    }

    isFetching.value = true
    isLoading.value = true
    error.value = null

    // Store current owners before fetch in case we need to restore
    const previousOwners = [...owners.value]

    try {
      const authStore = useAuthStore()
      console.log('fetchOwners: Auth state:', {
        token: !!authStore.token,
        isAuthenticated: authStore.isAuthenticated,
        isInitialized: authStore.isInitialized,
        user: authStore.user?.email
      })
      console.log('fetchOwners: Current owner count before fetch:', owners.value.length)

      // Wait for auth to initialize if needed (max 2 seconds)
      if (!authStore.isInitialized) {
        console.log('fetchOwners: Waiting for auth initialization...')
        const maxWait = 2000
        const startTime = Date.now()
        while (!authStore.isInitialized && Date.now() - startTime < maxWait) {
          await new Promise(resolve => setTimeout(resolve, 50))
        }
        console.log('fetchOwners: Auth initialization wait complete, isInitialized:', authStore.isInitialized)
      }

      if (!authStore.token) {
        console.warn('fetchOwners: No authentication token available after init wait')
        throw new Error('No authentication token available')
      }

      if (!authStore.isAuthenticated) {
        console.warn('fetchOwners: User not authenticated after init wait')
        throw new Error('User not authenticated')
      }

      // Fetch all owners across pages (backend caps page_size at 100)
      console.log('fetchOwners: Making API call to /owners endpoint')

      let allOwners: any[] = []
      let currentPage = 1
      const pageSize = 100
      let totalExpected = 0

      while (true) {
        const response = await apiClient.get('/owners', {
          params: { page_size: pageSize, page: currentPage }
        })

        if (!response.data.success || !response.data.data) {
          if (currentPage === 1) {
            console.warn('fetchOwners: API returned unsuccessful on first page')
          }
          break
        }

        const apiData = response.data.data
        const pageItems = apiData.items || apiData.owners || []
        allOwners = allOwners.concat(pageItems)
        totalExpected = apiData.total || allOwners.length

        console.log(`fetchOwners: Page ${currentPage} returned ${pageItems.length} owners (${allOwners.length}/${totalExpected} total)`)

        if (!apiData.has_next || pageItems.length === 0) break
        currentPage++
      }

      // Handle successful fetch
      if (allOwners.length > 0 || currentPage > 1) {
        const ownerData = allOwners.map((owner: any) => ({
          id: owner.id,
          email: owner.email,
          firstName: owner.first_name || owner.firstName || '',
          lastName: owner.last_name || owner.lastName || '',
          companyName: owner.company_name || owner.companyName || '',
          managerName: owner.manager_name || owner.managerName || '',
          salutation: owner.salutation || '',
          managerSalutation: owner.manager_salutation || '',
          phone: owner.phone || owner.phone_number || '',
          secondaryPhone: owner.secondary_phone || owner.secondaryPhone || '',
          userType: 'owner' as const,
          status: owner.status || 'active',
          // Use owner_type directly as it matches backend values
          ownerType: (owner.owner_type || 'individual') as OwnerType,
          // Owner code for human-readable identification
          ownerCode: owner.owner_code || owner.ownerCode,
          // Invitation status fields
          invitationStatus: owner.invitation_status || owner.invitationStatus || 'none',
          hasLinkedUser: owner.has_linked_user || owner.hasLinkedUser || false,
          // Preserve properties_count from API response
          properties_count: owner.properties_count,
          propertiesCount: owner.properties_count,
          metadata: owner.metadata,
          createdAt: owner.created_at || owner.createdAt,
          updatedAt: owner.updated_at || owner.updatedAt
        }))

        console.log('fetchOwners: Transformed owner data:', ownerData.length, 'owners')
        console.log('fetchOwners: Sample owner:', ownerData[0])

        owners.value = ownerData
        lastFetchTime.value = Date.now()
        console.log('fetchOwners: Updated owners list with', ownerData.length, 'owners')
        return owners.value
      } else {
        // No owners found
        if (previousOwners.length > 0) {
          console.log('fetchOwners: API returned empty, restoring previous owners')
          owners.value = previousOwners
        }
        return owners.value
      }
    } catch (err: any) {
      console.error('fetchOwners: Error occurred:', {
        error: err,
        message: err.message,
        code: err.code,
        response: err.response?.data,
        status: err.response?.status || err.status,
        previousOwnerCount: previousOwners.length,
        isSessionExpiredRedirect: isSessionExpiredRedirect()
      })

      // Check if this is a session expiry redirect - don't touch data, redirect is happening
      if (isSessionExpiredRedirect() || err.code === 'SESSION_EXPIRED_REDIRECT') {
        console.log('fetchOwners: Session expired, redirect in progress - preserving data')
        // Restore previous owners and exit gracefully
        if (previousOwners.length > 0) {
          owners.value = previousOwners
        }
        // Don't set error - the redirect will handle everything
        return owners.value
      }

      // Handle specific error cases
      const status = err.response?.status || err.status
      if (status === 404) {
        error.value = 'The owners API endpoint is not yet implemented in the backend. Please check with the development team.'
        console.error('fetchOwners: /owners endpoint not found (404). The backend may not have implemented this endpoint yet.')
        // Even on 404, keep previous data if we had it
        if (previousOwners.length > 0) {
          owners.value = previousOwners
        }
      } else if (status === 401) {
        error.value = 'Authentication failed. Please log in again.'
        console.error('fetchOwners: Authentication error (401)')
        // On auth error, don't clear - let the auth system handle redirect
        if (previousOwners.length > 0) {
          owners.value = previousOwners
        }
      } else {
        error.value = err.response?.data?.message || err.message || 'Failed to fetch owners'
        // For other errors (network issues, timeouts, etc.), preserve existing data
        // This prevents transient errors from wiping out the UI
        console.log('fetchOwners: Non-critical error, restoring previous owner data')
        if (previousOwners.length > 0) {
          owners.value = previousOwners
        }
      }
      return owners.value
    } finally {
      console.log('fetchOwners: Setting isLoading to false, final owner count:', owners.value.length)
      isLoading.value = false
      isFetching.value = false
    }
  }

  async function createOwner(ownerData: CreateOwnerRequest): Promise<Owner> {
    isCreating.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      // Build request payload based on owner type
      const requestPayload: any = {
        email: ownerData.email,
        phone: ownerData.phone, // Changed from phone_number to phone
        secondary_phone: ownerData.secondaryPhone || '', // Secondary/alternative phone
        owner_type: ownerData.ownerType, // Include owner_type field
        status: 'active', // Required field - default to active
        send_invitation: ownerData.sendInvitation ?? true, // Include invitation flag (default true)
        address: {
          street: '',
          city: '',
          region: '', // Changed from district to region
          postal_code: '',
          country: ''
        }
      }

      // Add appropriate fields based on owner type
      if (isNonIndividualOwnerType(ownerData.ownerType)) {
        // For non-individual types (company, trust, partnership, joint_tenancy), use company and manager names
        requestPayload.company_name = ownerData.companyName || ''
        requestPayload.manager_name = ownerData.managerName || ''
        // The manager's title applies only when there is a manager
        if (ownerData.managerName?.trim() && ownerData.managerSalutation) requestPayload.manager_salutation = ownerData.managerSalutation
      } else {
        // For individual, use first and last names
        requestPayload.first_name = ownerData.firstName || ''
        requestPayload.last_name = ownerData.lastName || ''
        if (ownerData.salutation) requestPayload.salutation = ownerData.salutation
      }

      // Add identity documents if provided (will be encrypted at rest)
      if (ownerData.passportNumber) requestPayload.passport_number = ownerData.passportNumber
      if (ownerData.nationalId) requestPayload.national_id = ownerData.nationalId
      if (ownerData.taxId) requestPayload.tax_id = ownerData.taxId

      const response = await apiClient.post('/owners', requestPayload)

      if (response.data.success && response.data.data) {
        const ownerResult = response.data.data
        const newOwner: Owner = {
          id: ownerResult.id,
          email: ownerResult.email,
          firstName: ownerResult.first_name || ownerResult.firstName || '',
          lastName: ownerResult.last_name || ownerResult.lastName || '',
          companyName: ownerResult.company_name || ownerResult.companyName || '',
          managerName: ownerResult.manager_name || ownerResult.managerName || '',
          salutation: ownerResult.salutation || '',
          managerSalutation: ownerResult.manager_salutation || '',
          phone: ownerResult.phone || ownerResult.phone_number,
          secondaryPhone: ownerResult.secondary_phone || ownerResult.secondaryPhone || '',
          userType: 'owner',
          status: ownerResult.status || 'active',
          ownerType: (ownerResult.owner_type || 'individual') as OwnerType,
          metadata: ownerResult.metadata,
          createdAt: ownerResult.created_at || ownerResult.createdAt,
          updatedAt: ownerResult.updated_at || ownerResult.updatedAt
        }

        owners.value.push(newOwner)
        return newOwner
      } else {
        throw new Error(response.data.message || 'Failed to create owner')
      }
    } catch (err: any) {
      console.error('Failed to create owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to create owner'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function getOwnerById(id: string): Promise<Owner | null> {
    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const response = await apiClient.get(`/owners/${id}`)

      if (response.data.success && response.data.data) {
        const ownerData = response.data.data
        return {
          id: ownerData.id,
          email: ownerData.email,
          firstName: ownerData.first_name || ownerData.firstName,
          lastName: ownerData.last_name || ownerData.lastName,
          companyName: ownerData.company_name || ownerData.companyName || '',
          managerName: ownerData.manager_name || ownerData.managerName || '',
          salutation: ownerData.salutation || '',
          managerSalutation: ownerData.manager_salutation || '',
          phone: ownerData.phone || ownerData.phone_number,
          secondaryPhone: ownerData.secondary_phone || ownerData.secondaryPhone || '',
          userType: 'owner',
          status: ownerData.status || 'active',
          ownerType: ownerData.owner_type || 'individual',
          ownerCode: ownerData.owner_code || ownerData.ownerCode,
          verificationStatus: ownerData.verification_status,
          invitationStatus: ownerData.invitation_status || ownerData.invitationStatus || 'none',
          hasLinkedUser: ownerData.has_linked_user || ownerData.hasLinkedUser || false,
          profession: ownerData.profession,
          nationality: ownerData.nationality,
          dateOfBirth: ownerData.date_of_birth,
          placeOfBirth: ownerData.place_of_birth,
          address: ownerData.address ? {
            street: ownerData.address.street,
            city: ownerData.address.city,
            region: ownerData.address.region,
            postalCode: ownerData.address.postal_code,
            country: ownerData.address.country
          } : undefined,
          taxInfo: ownerData.tax_info ? {
            taxManagementPreference: ownerData.tax_info.tax_management_preference,
            defaultCommissionType: ownerData.tax_info.default_commission_type,
            defaultCommissionValue: ownerData.tax_info.default_commission_value
          } : undefined,
          // Identity documents (masked values from API)
          passportNumber: ownerData.passport_number || ownerData.passportNumber,
          nationalId: ownerData.national_id || ownerData.nationalId,
          taxId: ownerData.tax_id || ownerData.taxId,
          hasIdentityDocs: ownerData.has_identity_docs || ownerData.hasIdentityDocs || false,
          metadata: ownerData.metadata,
          createdAt: ownerData.created_at || ownerData.createdAt,
          updatedAt: ownerData.updated_at || ownerData.updatedAt,
          version: ownerData.version
        }
      }
      return null
    } catch (err: any) {
      console.error('Failed to get owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to get owner'
      return null
    }
  }

  async function updateOwner(id: string, ownerData: UpdateOwnerRequest): Promise<Owner | null> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      // Build request payload
      const requestPayload: any = {}

      if (ownerData.firstName !== undefined) requestPayload.first_name = ownerData.firstName
      if (ownerData.lastName !== undefined) requestPayload.last_name = ownerData.lastName
      if (ownerData.companyName !== undefined) requestPayload.company_name = ownerData.companyName
      if (ownerData.managerName !== undefined) requestPayload.manager_name = ownerData.managerName
      // '' clears a title; undefined leaves it unchanged
      if (ownerData.salutation !== undefined) requestPayload.salutation = ownerData.salutation
      if (ownerData.managerSalutation !== undefined) requestPayload.manager_salutation = ownerData.managerSalutation
      if (ownerData.email !== undefined) requestPayload.email = ownerData.email
      if (ownerData.phone !== undefined) requestPayload.phone = ownerData.phone
      if (ownerData.secondaryPhone !== undefined) requestPayload.secondary_phone = ownerData.secondaryPhone
      if (ownerData.status !== undefined) requestPayload.status = ownerData.status
      if (ownerData.verificationStatus !== undefined) requestPayload.verification_status = ownerData.verificationStatus
      if (ownerData.profession !== undefined) requestPayload.profession = ownerData.profession
      if (ownerData.nationality !== undefined) requestPayload.nationality = ownerData.nationality
      if (ownerData.dateOfBirth !== undefined) requestPayload.date_of_birth = ownerData.dateOfBirth
      if (ownerData.placeOfBirth !== undefined) requestPayload.place_of_birth = ownerData.placeOfBirth
      
      if (ownerData.address) {
        requestPayload.address = {
          street: ownerData.address.street || '',
          city: ownerData.address.city || '',
          region: ownerData.address.region || '',
          postal_code: ownerData.address.postalCode || '',
          country: ownerData.address.country || ''
        }
      }

      if (ownerData.taxInfo) {
        requestPayload.tax_info = {
          tax_management_preference: ownerData.taxInfo.taxManagementPreference,
          default_commission_type: ownerData.taxInfo.defaultCommissionType,
          default_commission_value: ownerData.taxInfo.defaultCommissionValue
        }
      }

      if (ownerData.metadata !== undefined) requestPayload.metadata = ownerData.metadata

      const response = await apiClient.put(`/owners/${id}`, requestPayload)

      if (response.data.success && response.data.data) {
        const ownerResult = response.data.data
        const updatedOwner: Owner = {
          id: ownerResult.id,
          email: ownerResult.email,
          firstName: ownerResult.first_name || ownerResult.firstName || '',
          lastName: ownerResult.last_name || ownerResult.lastName || '',
          companyName: ownerResult.company_name || ownerResult.companyName || '',
          managerName: ownerResult.manager_name || ownerResult.managerName || '',
          salutation: ownerResult.salutation || '',
          managerSalutation: ownerResult.manager_salutation || '',
          phone: ownerResult.phone || ownerResult.phone_number,
          secondaryPhone: ownerResult.secondary_phone || ownerResult.secondaryPhone || '',
          userType: 'owner',
          status: ownerResult.status || 'active',
          ownerType: (ownerResult.owner_type || 'individual') as OwnerType,
          verificationStatus: ownerResult.verification_status,
          profession: ownerResult.profession,
          nationality: ownerResult.nationality,
          dateOfBirth: ownerResult.date_of_birth,
          placeOfBirth: ownerResult.place_of_birth,
          address: ownerResult.address ? {
            street: ownerResult.address.street,
            city: ownerResult.address.city,
            region: ownerResult.address.region,
            postalCode: ownerResult.address.postal_code,
            country: ownerResult.address.country
          } : undefined,
          taxInfo: ownerResult.tax_info ? {
            taxManagementPreference: ownerResult.tax_info.tax_management_preference,
            defaultCommissionType: ownerResult.tax_info.default_commission_type,
            defaultCommissionValue: ownerResult.tax_info.default_commission_value
          } : undefined,
          metadata: ownerResult.metadata,
          createdAt: ownerResult.created_at || ownerResult.createdAt,
          updatedAt: ownerResult.updated_at || ownerResult.updatedAt,
          version: ownerResult.version
        }

        // Update the local store
        const index = owners.value.findIndex(owner => owner.id === id)
        if (index !== -1) {
          owners.value[index] = updatedOwner
        }

        return updatedOwner
      } else {
        throw new Error(response.data.message || 'Failed to update owner')
      }
    } catch (err: any) {
      console.error('Failed to update owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to update owner'
      return null
    } finally {
      isLoading.value = false
    }
  }

  async function deleteOwner(id: string, reason?: string): Promise<boolean> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const params = reason ? { reason } : {}
      const response = await apiClient.delete(`/owners/${id}`, { params })

      if (response.data.success) {
        // Remove from local store
        owners.value = owners.value.filter(owner => owner.id !== id)
        return true
      } else {
        throw new Error(response.data.message || 'Failed to delete owner')
      }
    } catch (err: any) {
      console.error('Failed to delete owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to delete owner'
      return false
    } finally {
      isLoading.value = false
    }
  }

  // Fetch properties for a specific owner
  async function fetchOwnerProperties(ownerId: string): Promise<Property[]> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      // RESTful endpoint: /owners/:id/properties (new API structure)
      // Use a large limit to fetch all properties - the frontend handles pagination
      const response = await apiClient.get(`/owners/${ownerId}/properties?limit=1000`)

      // Standard MAAGI API response structure:
      // { success: true, message: "...", data: { properties: [...], total: n, page: 1, page_size: 10 } }
      if (response.data.success && response.data.data) {
        const rawProperties = response.data.data.properties || []

        // Transform API response to match frontend Property interface
        const properties = rawProperties.map((prop: any) => ({
          ...prop,
          // Map snake_case API fields to camelCase
          propertyCode: prop.property_code,
          type: prop.property_type,
          status: prop.property_status,
          // Extract price from current_value
          price: prop.current_value?.amount || 0,
          // Extract characteristics
          bedrooms: prop.characteristics?.bedrooms || 0,
          bathrooms: prop.characteristics?.bathrooms || 0,
          area: prop.characteristics?.total_area || 0,
          // Ensure we have these fields
          title: prop.title,
          city: prop.city || prop.address?.city,
          region: prop.region,
          images: prop.images || []
        }))

        // Store the properties in the cache
        ownerProperties.value.set(ownerId, properties)
        return properties
      } else if (response.status === 200) {
        // Handle the case where API returns success but no properties
        ownerProperties.value.set(ownerId, [])
        return []
      } else {
        const errorMsg = response.data?.message || 'Failed to fetch owner properties'
        console.error('fetchOwnerProperties: API response not successful:', errorMsg)
        throw new Error(errorMsg)
      }
    } catch (err: any) {
      console.error('Failed to fetch owner properties:', err)

      // Handle specific error cases
      if (err.response?.status === 404) {
        console.error('fetchOwnerProperties: Endpoint not found (404). The backend may not have implemented this endpoint yet.')
        error.value = 'The owner properties API endpoint is not yet implemented in the backend.'
      } else if (err.response?.status === 401) {
        error.value = 'Authentication failed. Please log in again.'
      } else {
        error.value = err.response?.data?.message || err.message || 'Failed to fetch owner properties'
      }

      // Store empty result on error
      ownerProperties.value.set(ownerId, [])
      return []
    } finally {
      isLoading.value = false
    }
  }

  // Send or resend invitation to an existing owner
  async function sendOwnerInvitation(ownerId: string): Promise<boolean> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const response = await apiClient.post(`/owners/${ownerId}/send-invitation`)

      if (response.data.success) {
        // Update the owner's invitation status in the local store
        const index = owners.value.findIndex(owner => owner.id === ownerId)
        if (index !== -1) {
          owners.value[index].invitationStatus = 'pending'
        }
        return true
      } else {
        throw new Error(response.data.message || 'Failed to send invitation')
      }
    } catch (err: any) {
      console.error('Failed to send owner invitation:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to send invitation'
      return false
    } finally {
      isLoading.value = false
    }
  }

  // Deactivate a single owner
  async function deactivateOwner(ownerId: string, reason?: string): Promise<boolean> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const payload: any = { status: 'inactive' }
      if (reason) {
        payload.metadata = { deactivation_reason: reason }
      }

      const response = await apiClient.put(`/owners/${ownerId}`, payload)

      if (response.data.success) {
        // Update the owner's status in the local store
        const index = owners.value.findIndex(owner => owner.id === ownerId)
        if (index !== -1) {
          owners.value[index].status = 'inactive'
          if (reason && owners.value[index].metadata) {
            owners.value[index].metadata = {
              ...owners.value[index].metadata,
              deactivation_reason: reason
            }
          }
        }
        return true
      } else {
        throw new Error(response.data.message || 'Failed to deactivate owner')
      }
    } catch (err: any) {
      console.error('Failed to deactivate owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to deactivate owner'
      return false
    } finally {
      isLoading.value = false
    }
  }

  // Reactivate a single owner
  async function reactivateOwner(ownerId: string): Promise<boolean> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const response = await apiClient.put(`/owners/${ownerId}`, { status: 'active' })

      if (response.data.success) {
        // Update the owner's status in the local store
        const index = owners.value.findIndex(owner => owner.id === ownerId)
        if (index !== -1) {
          owners.value[index].status = 'active'
        }
        return true
      } else {
        throw new Error(response.data.message || 'Failed to reactivate owner')
      }
    } catch (err: any) {
      console.error('Failed to reactivate owner:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to reactivate owner'
      return false
    } finally {
      isLoading.value = false
    }
  }

  // Bulk deactivate multiple owners
  async function bulkDeactivateOwners(ownerIds: string[], reason?: string): Promise<{ success: boolean; count: number }> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const payload: any = {
        owner_ids: ownerIds,
        status: 'inactive'
      }
      if (reason) {
        payload.metadata = { deactivation_reason: reason }
      }

      const response = await apiClient.patch('/owners/bulk-status', payload)

      if (response.data.success) {
        // Update the owners' statuses in the local store
        ownerIds.forEach(ownerId => {
          const index = owners.value.findIndex(owner => owner.id === ownerId)
          if (index !== -1) {
            owners.value[index].status = 'inactive'
            if (reason && owners.value[index].metadata) {
              owners.value[index].metadata = {
                ...owners.value[index].metadata,
                deactivation_reason: reason
              }
            }
          }
        })
        return { success: true, count: ownerIds.length }
      } else {
        throw new Error(response.data.message || 'Failed to bulk deactivate owners')
      }
    } catch (err: any) {
      console.error('Failed to bulk deactivate owners:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to bulk deactivate owners'
      return { success: false, count: 0 }
    } finally {
      isLoading.value = false
    }
  }

  // Bulk reactivate multiple owners
  async function bulkReactivateOwners(ownerIds: string[]): Promise<{ success: boolean; count: number }> {
    isLoading.value = true
    error.value = null

    try {
      const authStore = useAuthStore()
      if (!authStore.token) {
        throw new Error('No authentication token available')
      }

      const response = await apiClient.patch('/owners/bulk-status', {
        owner_ids: ownerIds,
        status: 'active'
      })

      if (response.data.success) {
        // Update the owners' statuses in the local store
        ownerIds.forEach(ownerId => {
          const index = owners.value.findIndex(owner => owner.id === ownerId)
          if (index !== -1) {
            owners.value[index].status = 'active'
          }
        })
        return { success: true, count: ownerIds.length }
      } else {
        throw new Error(response.data.message || 'Failed to bulk reactivate owners')
      }
    } catch (err: any) {
      console.error('Failed to bulk reactivate owners:', err)
      error.value = err.response?.data?.message || err.message || 'Failed to bulk reactivate owners'
      return { success: false, count: 0 }
    } finally {
      isLoading.value = false
    }
  }

  // Initialize - fetch owners on store creation
  function initialize() {
    if (owners.value.length === 0) {
      fetchOwners()
    }
  }

  return {
    // State
    owners,
    ownerProperties,
    isLoading,
    isCreating,
    error,

    // Getters
    totalOwners,
    activeOwners,
    individualOwners,
    corporateOwners,
    getOwnerPropertiesById,

    // Actions
    fetchOwners,
    createOwner,
    getOwnerById,
    updateOwner,
    deleteOwner,
    fetchOwnerProperties,
    sendOwnerInvitation,
    deactivateOwner,
    reactivateOwner,
    bulkDeactivateOwners,
    bulkReactivateOwners,
    initialize
  }
})