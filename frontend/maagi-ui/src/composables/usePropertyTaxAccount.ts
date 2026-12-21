/**
 * Property Tax Account Composable
 *
 * Provides API service functions and reactive state management for
 * property tax accounts (e.g., NCC registration numbers in Ivory Coast)
 */

import { ref, computed } from 'vue'
import { apiClient, handleApiResponse } from '@/services/apiClient'
import type { AxiosResponse } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  PropertyTaxAccountResponse,
  PropertyTaxAccountFullResponse,
  CreatePropertyTaxAccountRequest,
  UpdatePropertyTaxAccountRequest,
  SetAccountNumberRequest,
  LookupOrCreateRequest,
  PropertyTaxAccountFilters,
  PropertyTaxAccountListResponse
} from '@/types/propertyTaxAccount'

// Reactive state
const accounts = ref<PropertyTaxAccountResponse[]>([])
const currentAccount = ref<PropertyTaxAccountResponse | PropertyTaxAccountFullResponse | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

export function usePropertyTaxAccount() {
  /**
   * Get list of property tax accounts with optional filtering
   */
  const getAccounts = async (filters?: PropertyTaxAccountFilters): Promise<PropertyTaxAccountListResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountListResponse>> =
        await apiClient.get('/tax/accounts', {
          params: { ...filters, page_size: filters?.limit, limit: undefined }
        })

      const data = handleApiResponse(response)

      // Backend returns the standard paginated shape { items, total, page, page_size, has_next }
      accounts.value = data.items ?? data.accounts ?? []
      total.value = data.total || 0
      pageSize.value = data.page_size || data.limit || 10
      currentPage.value = data.page || 1

      return {
        accounts: accounts.value,
        total: total.value,
        page: currentPage.value,
        limit: pageSize.value,
        hasMore: data.has_next ?? data.has_more ?? false
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch property tax accounts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Get a single property tax account by ID (masked)
   */
  const getAccount = async (id: string): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.get(`/tax/accounts/${id}`)

      const data = handleApiResponse(response)
      currentAccount.value = data

      return data
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Get a single property tax account with full unmasked data (AUDITED)
   * Use this endpoint with caution - it is audited for security
   */
  const getAccountFull = async (id: string): Promise<PropertyTaxAccountFullResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountFullResponse>> =
        await apiClient.get(`/tax/accounts/${id}/full`)

      const data = handleApiResponse(response)
      currentAccount.value = data

      return data
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch full property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Create a new property tax account
   */
  const createAccount = async (data: CreatePropertyTaxAccountRequest): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.post('/tax/accounts', data)

      const newAccount = handleApiResponse(response)

      // Add to local state
      accounts.value.unshift(newAccount)
      total.value += 1

      return newAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to create property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Update an existing property tax account
   */
  const updateAccount = async (
    id: string,
    data: UpdatePropertyTaxAccountRequest
  ): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.patch(`/tax/accounts/${id}`, data)

      const updatedAccount = handleApiResponse(response)

      // Update local state
      const index = accounts.value.findIndex(a => a.id === id)
      if (index !== -1) {
        accounts.value[index] = updatedAccount
      }

      if (currentAccount.value?.id === id) {
        currentAccount.value = updatedAccount
      }

      return updatedAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to update property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Delete a property tax account
   */
  const deleteAccount = async (id: string): Promise<void> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<void>> =
        await apiClient.delete(`/tax/accounts/${id}`)

      handleApiResponse(response)

      // Remove from local state
      accounts.value = accounts.value.filter(a => a.id !== id)
      total.value = Math.max(0, total.value - 1)

      if (currentAccount.value?.id === id) {
        currentAccount.value = null
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to delete property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Set or update the account number for an existing account
   */
  const setAccountNumber = async (
    id: string,
    data: SetAccountNumberRequest
  ): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.put(`/tax/accounts/${id}/account-number`, data)

      const updatedAccount = handleApiResponse(response)

      // Update local state
      const index = accounts.value.findIndex(a => a.id === id)
      if (index !== -1) {
        accounts.value[index] = updatedAccount
      }

      if (currentAccount.value?.id === id) {
        currentAccount.value = updatedAccount
      }

      return updatedAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to set account number'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Suspend a property tax account
   */
  const suspendAccount = async (id: string): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.patch(`/tax/accounts/${id}`, { action: 'suspend' })

      const updatedAccount = handleApiResponse(response)

      // Update local state
      const index = accounts.value.findIndex(a => a.id === id)
      if (index !== -1) {
        accounts.value[index] = updatedAccount
      }

      if (currentAccount.value?.id === id) {
        currentAccount.value = updatedAccount
      }

      return updatedAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to suspend property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Activate a property tax account
   */
  const activateAccount = async (id: string): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.patch(`/tax/accounts/${id}`, { action: 'activate' })

      const updatedAccount = handleApiResponse(response)

      // Update local state
      const index = accounts.value.findIndex(a => a.id === id)
      if (index !== -1) {
        accounts.value[index] = updatedAccount
      }

      if (currentAccount.value?.id === id) {
        currentAccount.value = updatedAccount
      }

      return updatedAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to activate property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Close a property tax account
   */
  const closeAccount = async (id: string): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.patch(`/tax/accounts/${id}`, { action: 'close' })

      const updatedAccount = handleApiResponse(response)

      // Update local state
      const index = accounts.value.findIndex(a => a.id === id)
      if (index !== -1) {
        accounts.value[index] = updatedAccount
      }

      if (currentAccount.value?.id === id) {
        currentAccount.value = updatedAccount
      }

      return updatedAccount
    } catch (err: any) {
      error.value = err.message || 'Failed to close property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Get accounts by owner ID
   */
  const getAccountsByOwner = async (ownerId: string): Promise<PropertyTaxAccountListResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse[] | PaginatedResponse<PropertyTaxAccountResponse>>> =
        await apiClient.get(`/tax/accounts/owner/${ownerId}`)

      const data = handleApiResponse(response)

      // Backend returns a plain array for this endpoint (not paginated)
      const accountList = Array.isArray(data) ? data : (data.data || [])

      return {
        accounts: accountList,
        total: accountList.length,
        page: 1,
        limit: accountList.length,
        hasMore: false
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch owner property tax accounts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Lookup or create property tax account by owner code
   */
  const lookupOrCreate = async (data: LookupOrCreateRequest): Promise<PropertyTaxAccountResponse> => {
    try {
      isLoading.value = true
      error.value = null

      const response: AxiosResponse<ApiResponse<PropertyTaxAccountResponse>> =
        await apiClient.post('/tax/accounts/lookup', data)

      const account = handleApiResponse(response)

      return account
    } catch (err: any) {
      error.value = err.message || 'Failed to lookup/create property tax account'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Reset state
   */
  const reset = () => {
    accounts.value = []
    currentAccount.value = null
    error.value = null
    total.value = 0
    currentPage.value = 1
  }

  // Computed properties
  const hasAccounts = computed(() => accounts.value.length > 0)
  const hasNextPage = computed(() => currentPage.value * pageSize.value < total.value)
  const hasPrevPage = computed(() => currentPage.value > 1)

  return {
    // State
    accounts,
    currentAccount,
    isLoading,
    error,
    total,
    currentPage,
    pageSize,

    // Computed
    hasAccounts,
    hasNextPage,
    hasPrevPage,

    // Methods
    getAccounts,
    getAccount,
    getAccountFull,
    createAccount,
    updateAccount,
    deleteAccount,
    setAccountNumber,
    suspendAccount,
    activateAccount,
    closeAccount,
    getAccountsByOwner,
    lookupOrCreate,
    reset
  }
}
