/**
 * Unit tests for Owner Service API integration
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ownerService } from '../ownerService'
import { apiClient } from '../apiClient'
import type { OwnerFilters, CreateOwnerData, UpdateOwnerData } from '@/types/owner'

// Mock the apiClient
vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn()
  },
  handleApiResponse: vi.fn()
}))

describe('OwnerService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getOwners', () => {
    it('should fetch owners without filters', async () => {
      const mockResponse = {
        owners: [
          {
            id: '1',
            email: 'test@example.com',
            first_name: 'John',
            last_name: 'Doe',
            owner_type: 'individual',
            status: 'active'
          }
        ],
        total: 1,
        page: 1,
        page_size: 10
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockResponse
        }
      }

      ;(apiClient.get as any).mockResolvedValue(mockApiResponse)
      
      // Mock handleApiResponse to return the data directly
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockResponse)

      const result = await ownerService.getOwners()

      expect(apiClient.get).toHaveBeenCalledWith('/owners', { params: undefined })
      expect(result.owners).toHaveLength(1)
      expect(result.owners[0].id).toBe('1')
      expect(result.total).toBe(1)
    })

    it('should fetch owners with filters', async () => {
      const filters: OwnerFilters = {
        status: 'active',
        owner_type: 'individual',
        search: 'john',
        page: 2,
        page_size: 20,
        sort_by: 'created_at',
        sort_order: 'desc'
      }

      const mockResponse = {
        owners: [],
        total: 0,
        page: 2,
        page_size: 20
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockResponse
        }
      }

      ;(apiClient.get as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockResponse)

      const result = await ownerService.getOwners(filters)

      expect(apiClient.get).toHaveBeenCalledWith('/owners', { params: filters })
      expect(result.owners).toHaveLength(0)
      expect(result.page).toBe(2)
    })

    it('should handle API errors gracefully', async () => {
      const mockError = new Error('Network error')
      ;(apiClient.get as any).mockRejectedValue(mockError)

      await expect(ownerService.getOwners()).rejects.toThrow('Network error')
      expect(apiClient.get).toHaveBeenCalledWith('/owners', { params: undefined })
    })
  })

  describe('getOwner', () => {
    it('should fetch owner by id successfully', async () => {
      const ownerId = '11111111-2222-3333-4444-555555555555'
      const mockOwnerData = {
        id: ownerId,
        email: 'owner@example.com',
        first_name: 'Jane',
        last_name: 'Smith',
        owner_type: 'individual',
        status: 'active'
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockOwnerData
        }
      }

      ;(apiClient.get as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockOwnerData)

      const result = await ownerService.getOwner(ownerId)

      expect(apiClient.get).toHaveBeenCalledWith(`/owners/${ownerId}`)
      expect(result.id).toBe(ownerId)
      expect(result.email).toBe('owner@example.com')
    })

    it('should handle owner not found', async () => {
      const ownerId = 'non-existent-id'
      const mockError = {
        response: {
          status: 404,
          data: { message: 'Owner not found' }
        }
      }

      ;(apiClient.get as any).mockRejectedValue(mockError)

      await expect(ownerService.getOwner(ownerId)).rejects.toThrow()
      expect(apiClient.get).toHaveBeenCalledWith(`/owners/${ownerId}`)
    })
  })

  describe('createOwner', () => {
    it('should create individual owner successfully', async () => {
      const createData: CreateOwnerData = {
        email: 'new@example.com',
        first_name: 'New',
        last_name: 'Owner',
        phone: '+1234567890',
        owner_type: 'individual',
        address: {
          street: '123 Test St',
          city: 'Test City',
          region: 'Test Region',
          postal_code: '12345',
          country: 'Test Country'
        }
      }

      const mockCreatedOwner = {
        id: 'new-owner-id',
        ...createData,
        status: 'active',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z'
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockCreatedOwner
        }
      }

      ;(apiClient.post as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockCreatedOwner)

      const result = await ownerService.createOwner(createData)

      expect(apiClient.post).toHaveBeenCalledWith('/owners', createData)
      expect(result.id).toBe('new-owner-id')
      expect(result.email).toBe(createData.email)
      expect(result.owner_type).toBe('individual')
    })

    it('should create corporate owner successfully', async () => {
      const createData: CreateOwnerData = {
        email: 'corp@example.com',
        company_name: 'Test Corp',
        manager_name: 'Corp Manager',
        phone: '+1234567890',
        owner_type: 'corporate',
        address: {
          street: '456 Business Ave',
          city: 'Business City',
          region: 'Business Region',
          postal_code: '54321',
          country: 'Business Country'
        }
      }

      const mockCreatedOwner = {
        id: 'corp-owner-id',
        ...createData,
        status: 'active',
        created_at: '2023-01-01T00:00:00Z',
        updated_at: '2023-01-01T00:00:00Z'
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockCreatedOwner
        }
      }

      ;(apiClient.post as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockCreatedOwner)

      const result = await ownerService.createOwner(createData)

      expect(apiClient.post).toHaveBeenCalledWith('/owners', createData)
      expect(result.id).toBe('corp-owner-id')
      expect(result.company_name).toBe('Test Corp')
      expect(result.owner_type).toBe('corporate')
    })

    it('should handle validation errors', async () => {
      const createData: CreateOwnerData = {
        email: 'invalid-email',
        first_name: '',
        last_name: '',
        owner_type: 'individual'
      }

      const mockError = {
        response: {
          status: 400,
          data: { message: 'Validation failed', errors: ['Email is invalid'] }
        }
      }

      ;(apiClient.post as any).mockRejectedValue(mockError)

      await expect(ownerService.createOwner(createData)).rejects.toThrow()
      expect(apiClient.post).toHaveBeenCalledWith('/owners', createData)
    })
  })

  describe('updateOwner', () => {
    it('should update owner successfully', async () => {
      const ownerId = '11111111-2222-3333-4444-555555555555'
      const updateData: UpdateOwnerData = {
        email: 'updated@example.com',
        first_name: 'Updated',
        last_name: 'Name',
        phone: '+9876543210',
        status: 'inactive'
      }

      const mockUpdatedOwner = {
        id: ownerId,
        ...updateData,
        owner_type: 'individual',
        updated_at: '2023-01-02T00:00:00Z'
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockUpdatedOwner
        }
      }

      ;(apiClient.put as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockUpdatedOwner)

      const result = await ownerService.updateOwner(ownerId, updateData)

      expect(apiClient.put).toHaveBeenCalledWith(`/owners/${ownerId}`, updateData)
      expect(result.id).toBe(ownerId)
      expect(result.email).toBe(updateData.email)
      expect(result.status).toBe('inactive')
    })

    it('should handle update with address and tax info', async () => {
      const ownerId = '11111111-2222-3333-4444-555555555555'
      const updateData: UpdateOwnerData = {
        address: {
          street: 'Updated Street',
          city: 'Updated City',
          region: 'Updated Region',
          postal_code: '99999',
          country: 'Updated Country'
        },
        tax_info: {
          tax_management_preference: 'self_managed',
          default_commission_type: 'flat_fee',
          default_commission_value: 500
        }
      }

      const mockUpdatedOwner = {
        id: ownerId,
        email: 'owner@example.com',
        owner_type: 'individual',
        status: 'active',
        ...updateData,
        updated_at: '2023-01-02T00:00:00Z'
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockUpdatedOwner
        }
      }

      ;(apiClient.put as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockUpdatedOwner)

      const result = await ownerService.updateOwner(ownerId, updateData)

      expect(apiClient.put).toHaveBeenCalledWith(`/owners/${ownerId}`, updateData)
      expect(result.address).toEqual(updateData.address)
      expect(result.tax_info).toEqual(updateData.tax_info)
    })
  })

  describe('deleteOwner', () => {
    it('should delete owner successfully', async () => {
      const ownerId = '11111111-2222-3333-4444-555555555555'

      const mockApiResponse = {
        data: {
          success: true,
          message: 'Owner deleted successfully'
        }
      }

      ;(apiClient.delete as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(undefined)

      const result = await ownerService.deleteOwner(ownerId)

      expect(apiClient.delete).toHaveBeenCalledWith(`/owners/${ownerId}`)
      expect(result).toBeUndefined()
    })

    it('should handle delete errors', async () => {
      const ownerId = 'non-existent-id'
      const mockError = {
        response: {
          status: 404,
          data: { message: 'Owner not found' }
        }
      }

      ;(apiClient.delete as any).mockRejectedValue(mockError)

      await expect(ownerService.deleteOwner(ownerId)).rejects.toThrow()
      expect(apiClient.delete).toHaveBeenCalledWith(`/owners/${ownerId}`)
    })
  })

  describe('getOwnersForSelector', () => {
    it('should fetch owners for selector component', async () => {
      const mockOwnersResponse = {
        owners: [
          {
            id: '1',
            tenant_id: '1',
            email: 'test@example.com',
            first_name: 'John',
            last_name: 'Doe',
            owner_type: 'individual',
            status: 'active',
            verification_status: 'verified',
            created_at: '2023-01-01T00:00:00Z',
            updated_at: '2023-01-01T00:00:00Z'
          }
        ],
        total: 1,
        page: 1,
        page_size: 10
      }

      const mockApiResponse = {
        data: {
          success: true,
          data: mockOwnersResponse
        }
      }

      ;(apiClient.get as any).mockResolvedValue(mockApiResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockReturnValue(mockOwnersResponse)

      const result = await ownerService.getOwnersForSelector()

      expect(apiClient.get).toHaveBeenCalledWith('/owners', { params: undefined })
      expect(result).toHaveLength(1)
      expect(result[0].name).toBe('John Doe')
      expect(result[0].id).toBe('1')
      expect(typeof result[0].propertyCount).toBe('number')
    })
  })

  describe('computeOwnerName', () => {
    it('returns first_name + last_name for an individual owner', () => {
      const owner = {
        id: '1', email: 'a@b.com', owner_type: 'individual' as const,
        first_name: 'Adjoua', last_name: 'KOFFI',
        status: 'active' as const, verification_status: 'verified' as const,
        tenant_id: 't1', created_at: '', updated_at: '', created_by: '', updated_by: '', version: 1
      }
      expect(ownerService.computeOwnerName(owner)).toBe('Adjoua KOFFI')
    })

    it('returns company_name for a company-type owner', () => {
      const owner = {
        id: '2', email: 'sci@b.com', owner_type: 'company' as const,
        company_name: 'SCI Eternity',
        status: 'active' as const, verification_status: 'verified' as const,
        tenant_id: 't1', created_at: '', updated_at: '', created_by: '', updated_by: '', version: 1
      }
      expect(ownerService.computeOwnerName(owner)).toBe('SCI Eternity')
    })

    it('returns company_name when both company_name and first/last_name are present', () => {
      const owner = {
        id: '3', email: 'both@b.com', owner_type: 'company' as const,
        company_name: 'SCI Eternity', first_name: 'Jean', last_name: 'Dupont',
        status: 'active' as const, verification_status: 'verified' as const,
        tenant_id: 't1', created_at: '', updated_at: '', created_by: '', updated_by: '', version: 1
      }
      expect(ownerService.computeOwnerName(owner)).toBe('SCI Eternity')
    })

    it('returns empty string when all name fields are absent', () => {
      const owner = {
        id: '4', email: 'empty@b.com', owner_type: 'company' as const,
        status: 'active' as const, verification_status: 'verified' as const,
        tenant_id: 't1', created_at: '', updated_at: '', created_by: '', updated_by: '', version: 1
      }
      expect(ownerService.computeOwnerName(owner)).toBe('')
    })
  })

  describe('Error handling', () => {
    it('should handle network errors', async () => {
      const networkError = new Error('Network Error')
      ;(apiClient.get as any).mockRejectedValue(networkError)

      await expect(ownerService.getOwners()).rejects.toThrow('Network Error')
    })

    it('should handle API error responses', async () => {
      const apiError = {
        response: {
          status: 500,
          data: { message: 'Internal Server Error' }
        }
      }
      ;(apiClient.get as any).mockRejectedValue(apiError)

      await expect(ownerService.getOwners()).rejects.toThrow()
    })

    it('should handle malformed response data', async () => {
      const malformedResponse = {
        data: null
      }
      ;(apiClient.get as any).mockResolvedValue(malformedResponse)
      
      const { handleApiResponse } = await import('../apiClient')
      ;(handleApiResponse as any).mockImplementation(() => {
        throw new Error('Invalid response format')
      })

      await expect(ownerService.getOwners()).rejects.toThrow('Invalid response format')
    })
  })

  // ────────────────────────────────────────────────────────────────────────
  // createBankAccount — owner banking-details capture at setup time.
  // Backend DTO `CreateBankAccountRequest` is snake_case; service maps from
  // camelCase at the wire boundary. Tests pin the contract.
  // ────────────────────────────────────────────────────────────────────────
  describe('createBankAccount', () => {
    it('posts to /owners/:id/bank-accounts with snake_case body', async () => {
      const ownerId = 'owner-uuid-123'
      const { handleApiResponse } = await import('../apiClient')
      ;(apiClient.post as any).mockResolvedValue({ data: { success: true, data: { id: 'ba-1' } } })
      ;(handleApiResponse as any).mockReturnValue({ id: 'ba-1' })

      await ownerService.createBankAccount(ownerId, {
        accountHolderName: 'Jane Owner',
        bankName: 'NSIA Bank',
        accountNumber: 'CI001234567890',
        iban: 'CI93CI0010010100000000000123',
        swift: 'NSIACIAB',
        currency: 'XOF',
        isPrimary: true,
      })

      expect(apiClient.post).toHaveBeenCalledWith(
        `/owners/${ownerId}/bank-accounts`,
        expect.objectContaining({
          account_holder_name: 'Jane Owner',
          bank_name: 'NSIA Bank',
          account_number: 'CI001234567890',
          iban: 'CI93CI0010010100000000000123',
          swift: 'NSIACIAB',
          currency: 'XOF',
          is_primary: true,
        }),
      )
    })

    it('defaults optional fields to empty strings / false when omitted', async () => {
      const { handleApiResponse } = await import('../apiClient')
      ;(apiClient.post as any).mockResolvedValue({ data: { success: true, data: { id: 'ba-2' } } })
      ;(handleApiResponse as any).mockReturnValue({ id: 'ba-2' })

      await ownerService.createBankAccount('owner-2', {
        accountHolderName: 'A',
        bankName: 'B',
        accountNumber: 'C',
      })

      const callBody = (apiClient.post as any).mock.calls[0][1]
      expect(callBody.bank_code).toBe('')
      expect(callBody.iban).toBe('')
      expect(callBody.swift).toBe('')
      expect(callBody.account_type).toBe('')
      expect(callBody.currency).toBe('')
      expect(callBody.is_primary).toBe(false)
      expect(callBody.notes).toBe('')
    })

    it('surfaces backend errors to the caller', async () => {
      ;(apiClient.post as any).mockRejectedValue(new Error('ACCOUNT_NUMBER_INVALID'))

      await expect(
        ownerService.createBankAccount('owner-x', {
          accountHolderName: 'A',
          bankName: 'B',
          accountNumber: 'C',
        }),
      ).rejects.toThrow('ACCOUNT_NUMBER_INVALID')
    })
  })
})