/**
 * Unit tests for Owner Store
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerStore, type Owner, type CreateOwnerRequest, type UpdateOwnerRequest } from '@/stores/owner'

// Mock the apiClient
vi.mock('@/services/apiClient', () => ({
  isSessionExpiredRedirect: vi.fn(() => false),
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn()
  }
}))

// Mock the auth store
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    token: 'mock-token',
    isAuthenticated: true
  })
}))

describe('Owner Store', () => {
  let ownerStore: ReturnType<typeof useOwnerStore>
  let mockApiClient: any

  const mockOwner: Owner = {
    id: '11111111-2222-3333-4444-555555555555',
    email: 'test@example.com',
    firstName: 'John',
    lastName: 'Doe',
    userType: 'owner',
    status: 'active',
    ownerType: 'individual',
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
    version: 0
  }

  const mockApiResponse = {
    data: {
      success: true,
      data: {
        ...mockOwner,
        first_name: mockOwner.firstName,
        last_name: mockOwner.lastName,
        owner_type: mockOwner.ownerType,
        created_at: mockOwner.createdAt,
        updated_at: mockOwner.updatedAt
      }
    },
    status: 200
  }

  beforeEach(async () => {
    setActivePinia(createPinia())
    const { apiClient } = await import('@/services/apiClient')
    mockApiClient = apiClient
    ownerStore = useOwnerStore()
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.resetAllMocks()
  })

  describe('fetchOwners', () => {
    it('should fetch owners successfully', async () => {
      const mockOwnersResponse = {
        data: {
          success: true,
          data: {
            owners: [mockApiResponse.data.data],
            total: 1,
            page: 1,
            page_size: 10
          }
        },
        status: 200
      }

      mockApiClient.get.mockResolvedValueOnce(mockOwnersResponse)

      const result = await ownerStore.fetchOwners()

      expect(mockApiClient.get).toHaveBeenCalledWith('/owners', {
        params: { page_size: 100, page: 1 }
      })
      expect(result).toHaveLength(1)
      expect(result[0].id).toBe(mockOwner.id)
      expect(result[0].firstName).toBe(mockOwner.firstName)
      expect(ownerStore.owners).toHaveLength(1)
    })

    it('should handle fetch owners error', async () => {
      const errorResponse = {
        response: {
          status: 500,
          data: { message: 'Server error' }
        }
      }

      mockApiClient.get.mockRejectedValueOnce(errorResponse)

      const result = await ownerStore.fetchOwners()

      expect(result).toEqual([])
      expect(ownerStore.error).toBe('Server error')
      expect(ownerStore.owners).toHaveLength(0)
    })

    it('should handle 404 error with specific message', async () => {
      const errorResponse = {
        response: {
          status: 404,
          data: { message: 'Not found' }
        }
      }

      mockApiClient.get.mockRejectedValueOnce(errorResponse)

      await ownerStore.fetchOwners()

      expect(ownerStore.error).toBe('The owners API endpoint is not yet implemented in the backend. Please check with the development team.')
    })
  })

  describe('getOwnerById', () => {
    it('should get owner by id successfully', async () => {
      mockApiClient.get.mockResolvedValueOnce(mockApiResponse)

      const result = await ownerStore.getOwnerById(mockOwner.id)

      expect(mockApiClient.get).toHaveBeenCalledWith(`/owners/${mockOwner.id}`)
      expect(result).not.toBeNull()
      expect(result?.id).toBe(mockOwner.id)
      expect(result?.firstName).toBe(mockOwner.firstName)
    })

    it('should return null when owner not found', async () => {
      const errorResponse = {
        response: {
          status: 404,
          data: { message: 'Owner not found' }
        }
      }

      mockApiClient.get.mockRejectedValueOnce(errorResponse)

      const result = await ownerStore.getOwnerById(mockOwner.id)

      expect(result).toBeNull()
      expect(ownerStore.error).toBe('Owner not found')
    })
  })

  describe('createOwner', () => {
    it('should create individual owner successfully', async () => {
      const createRequest: CreateOwnerRequest = {
        email: 'new@example.com',
        firstName: 'Jane',
        lastName: 'Smith',
        ownerType: 'individual',
        phone: '+1234567890'
      }

      const createdOwner = {
        ...mockOwner,
        id: '22222222-3333-4444-5555-666666666666',
        email: createRequest.email,
        firstName: createRequest.firstName,
        lastName: createRequest.lastName,
        phone: createRequest.phone
      }

      const createResponse = {
        data: {
          success: true,
          data: {
            ...createdOwner,
            first_name: createdOwner.firstName,
            last_name: createdOwner.lastName,
            owner_type: createdOwner.ownerType,
            created_at: createdOwner.createdAt,
            updated_at: createdOwner.updatedAt
          }
        },
        status: 201
      }

      mockApiClient.post.mockResolvedValueOnce(createResponse)

      const result = await ownerStore.createOwner(createRequest)

      expect(mockApiClient.post).toHaveBeenCalledWith('/owners', {
        email: createRequest.email,
        phone: createRequest.phone,
        secondary_phone: '',
        owner_type: createRequest.ownerType,
        status: 'active',
        send_invitation: true,
        address: {
          street: '',
          city: '',
          region: '',
          postal_code: '',
          country: ''
        },
        first_name: createRequest.firstName,
        last_name: createRequest.lastName
      })

      expect(result.id).toBe(createdOwner.id)
      expect(result.email).toBe(createRequest.email)
      expect(ownerStore.owners).toContainEqual(result)
    })

    it('should create corporate owner successfully', async () => {
      const createRequest: CreateOwnerRequest = {
        email: 'company@example.com',
        firstName: '',
        lastName: '',
        companyName: 'Test Corp',
        managerName: 'Manager Name',
        ownerType: 'company'
      }

      const createdOwner = {
        ...mockOwner,
        id: '33333333-4444-5555-6666-777777777777',
        email: createRequest.email,
        companyName: createRequest.companyName,
        managerName: createRequest.managerName,
        ownerType: 'company' as const
      }

      const createResponse = {
        data: {
          success: true,
          data: {
            ...createdOwner,
            company_name: createdOwner.companyName,
            manager_name: createdOwner.managerName,
            owner_type: createdOwner.ownerType,
            created_at: createdOwner.createdAt,
            updated_at: createdOwner.updatedAt
          }
        }
      }

      mockApiClient.post.mockResolvedValueOnce(createResponse)

      const result = await ownerStore.createOwner(createRequest)

      expect(mockApiClient.post).toHaveBeenCalledWith('/owners', {
        email: createRequest.email,
        phone: undefined,
        secondary_phone: '',
        owner_type: createRequest.ownerType,
        status: 'active',
        send_invitation: true,
        address: {
          street: '',
          city: '',
          region: '',
          postal_code: '',
          country: ''
        },
        company_name: createRequest.companyName,
        manager_name: createRequest.managerName
      })

      expect(result.ownerType).toBe('company')
      expect(result.companyName).toBe(createRequest.companyName)
    })

    it('should handle create owner error', async () => {
      const createRequest: CreateOwnerRequest = {
        email: 'invalid@example.com',
        firstName: 'Test',
        lastName: 'User',
        ownerType: 'individual'
      }

      const errorResponse = {
        response: {
          status: 400,
          data: { message: 'Invalid data' }
        }
      }

      mockApiClient.post.mockRejectedValueOnce(errorResponse)

      await expect(ownerStore.createOwner(createRequest)).rejects.toThrow()
      expect(ownerStore.error).toBe('Invalid data')
    })
  })

  describe('updateOwner', () => {
    beforeEach(() => {
      // Set initial owners in store
      ownerStore.owners = [mockOwner]
    })

    it('should update owner successfully', async () => {
      const updateRequest: UpdateOwnerRequest = {
        firstName: 'Updated John',
        email: 'updated@example.com',
        status: 'inactive'
      }

      const updatedOwner = {
        ...mockOwner,
        firstName: updateRequest.firstName,
        email: updateRequest.email!,
        status: updateRequest.status!
      }

      const updateResponse = {
        data: {
          success: true,
          data: {
            ...updatedOwner,
            first_name: updatedOwner.firstName,
            last_name: updatedOwner.lastName,
            owner_type: updatedOwner.ownerType,
            created_at: updatedOwner.createdAt,
            updated_at: updatedOwner.updatedAt
          }
        }
      }

      mockApiClient.put.mockResolvedValueOnce(updateResponse)

      const result = await ownerStore.updateOwner(mockOwner.id, updateRequest)

      expect(mockApiClient.put).toHaveBeenCalledWith(`/owners/${mockOwner.id}`, {
        first_name: updateRequest.firstName,
        email: updateRequest.email,
        status: updateRequest.status
      })

      expect(result).not.toBeNull()
      expect(result?.firstName).toBe(updateRequest.firstName)
      expect(result?.email).toBe(updateRequest.email)
      expect(result?.status).toBe(updateRequest.status)
      
      // Check that the owner was updated in the store
      const storeOwner = ownerStore.owners.find(o => o.id === mockOwner.id)
      expect(storeOwner?.firstName).toBe(updateRequest.firstName)
    })

    it('should update owner with address and tax info', async () => {
      const updateRequest: UpdateOwnerRequest = {
        address: {
          street: '123 New Street',
          city: 'New City',
          region: 'New Region',
          postalCode: '12345',
          country: 'Country'
        },
        taxInfo: {
          taxManagementPreference: 'agency_managed',
          defaultCommissionType: 'percentage',
          defaultCommissionValue: 10
        }
      }

      const updateResponse = {
        data: {
          success: true,
          data: {
            ...mockOwner,
            address: { ...updateRequest.address, postal_code: updateRequest.address?.postalCode },
            tax_info: {
              tax_management_preference: updateRequest.taxInfo?.taxManagementPreference,
              default_commission_type: updateRequest.taxInfo?.defaultCommissionType,
              default_commission_value: updateRequest.taxInfo?.defaultCommissionValue
            },
            first_name: mockOwner.firstName,
            last_name: mockOwner.lastName,
            owner_type: mockOwner.ownerType,
            created_at: mockOwner.createdAt,
            updated_at: mockOwner.updatedAt
          }
        }
      }

      mockApiClient.put.mockResolvedValueOnce(updateResponse)

      const result = await ownerStore.updateOwner(mockOwner.id, updateRequest)

      expect(mockApiClient.put).toHaveBeenCalledWith(`/owners/${mockOwner.id}`, {
        address: {
          street: '123 New Street',
          city: 'New City',
          region: 'New Region',
          postal_code: '12345',
          country: 'Country'
        },
        tax_info: {
          tax_management_preference: 'agency_managed',
          default_commission_type: 'percentage',
          default_commission_value: 10
        }
      })

      expect(result?.address).toEqual(updateRequest.address)
    })

    it('should handle update owner error', async () => {
      const updateRequest: UpdateOwnerRequest = {
        email: 'invalid-email'
      }

      const errorResponse = {
        response: {
          status: 400,
          data: { message: 'Invalid email format' }
        }
      }

      mockApiClient.put.mockRejectedValueOnce(errorResponse)

      const result = await ownerStore.updateOwner(mockOwner.id, updateRequest)

      expect(result).toBeNull()
      expect(ownerStore.error).toBe('Invalid email format')
    })
  })

  describe('deleteOwner', () => {
    beforeEach(() => {
      // Set initial owners in store
      ownerStore.owners = [mockOwner]
    })

    it('should delete owner successfully', async () => {
      const deleteResponse = {
        data: {
          success: true,
          message: 'Owner deleted successfully'
        }
      }

      mockApiClient.delete.mockResolvedValueOnce(deleteResponse)

      const result = await ownerStore.deleteOwner(mockOwner.id, 'Test reason')

      expect(mockApiClient.delete).toHaveBeenCalledWith(`/owners/${mockOwner.id}`, {
        params: { reason: 'Test reason' }
      })

      expect(result).toBe(true)
      expect(ownerStore.owners).not.toContainEqual(mockOwner)
      expect(ownerStore.owners).toHaveLength(0)
    })

    it('should delete owner without reason', async () => {
      const deleteResponse = {
        data: {
          success: true,
          message: 'Owner deleted successfully'
        }
      }

      mockApiClient.delete.mockResolvedValueOnce(deleteResponse)

      const result = await ownerStore.deleteOwner(mockOwner.id)

      expect(mockApiClient.delete).toHaveBeenCalledWith(`/owners/${mockOwner.id}`, {
        params: {}
      })

      expect(result).toBe(true)
    })

    it('should handle delete owner error', async () => {
      const errorResponse = {
        response: {
          status: 404,
          data: { message: 'Owner not found' }
        }
      }

      mockApiClient.delete.mockRejectedValueOnce(errorResponse)

      const result = await ownerStore.deleteOwner(mockOwner.id)

      expect(result).toBe(false)
      expect(ownerStore.error).toBe('Owner not found')
      expect(ownerStore.owners).toContainEqual(mockOwner) // Should still be in store
    })
  })

  describe('computed properties', () => {
    beforeEach(() => {
      const owners: Owner[] = [
        { ...mockOwner, id: '1', status: 'active', ownerType: 'individual' },
        { ...mockOwner, id: '2', status: 'inactive', ownerType: 'individual' },
        { ...mockOwner, id: '3', status: 'active', ownerType: 'company' }
      ]
      ownerStore.owners = owners
    })

    it('should calculate total owners correctly', () => {
      expect(ownerStore.totalOwners).toBe(3)
    })

    it('should filter active owners correctly', () => {
      expect(ownerStore.activeOwners).toHaveLength(2)
      expect(ownerStore.activeOwners.every(o => o.status === 'active')).toBe(true)
    })

    it('should filter individual owners correctly', () => {
      expect(ownerStore.individualOwners).toHaveLength(2)
      expect(ownerStore.individualOwners.every(o => o.ownerType === 'individual')).toBe(true)
    })

    it('should filter corporate owners correctly', () => {
      expect(ownerStore.corporateOwners).toHaveLength(1)
      expect(ownerStore.corporateOwners.every(o => o.ownerType === 'company')).toBe(true)
    })
  })
})