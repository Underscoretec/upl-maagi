import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { ownerApi } from '@/services/ownerApi'
import { apiClient } from '@/services/apiClient'
import { eventBus } from '@/utils/event-bus'

vi.mock('@/services/apiClient')
vi.mock('@/utils/event-bus')

describe('OwnerApiService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getOwners', () => {
    it('should fetch owners successfully', async () => {
      const mockOwners = [
        {
          id: '1',
          first_name: 'John',
          last_name: 'Doe',
          email: 'john@example.com',
          phone: '+2250123456789',
        },
      ]

      const mockResponse = {
        data: {
          data: {
            owners: mockOwners,
            total: 1,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await ownerApi.getOwners()

      expect(result.owners).toHaveLength(1)
      expect(result.total).toBe(1)
      expect(apiClient.get).toHaveBeenCalledWith('/owners', {
        params: { page: 1, page_size: 10 },
      })
    })

    it('should apply filters correctly', async () => {
      const mockResponse = {
        data: {
          data: {
            owners: [],
            total: 0,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      await ownerApi.getOwners({
        search: 'John',
        page: 1,
        page_size: 20,
      })

      expect(apiClient.get).toHaveBeenCalledWith('/owners', {
        params: {
          search: 'John',
          page: 1,
          page_size: 20,
        },
      })
    })
  })

  describe('getOwnerById', () => {
    it('should fetch a single owner', async () => {
      const mockOwner = {
        id: '123',
        first_name: 'John',
        last_name: 'Doe',
        email: 'john@example.com',
      }

      const mockResponse = {
        data: {
          data: mockOwner,
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await ownerApi.getOwnerById('123')

      expect(result.id).toBe('123')
      expect(result.first_name).toBe('John')
      expect(apiClient.get).toHaveBeenCalledWith('/owners/123')
    })
  })

  describe('createOwner', () => {
    it('should create owner and emit events', async () => {
      const mockInput = {
        first_name: 'Jane',
        last_name: 'Smith',
        email: 'jane@example.com',
        phone: '+2250123456789',
        address: {
          street: '123 Main St',
          city: 'Abidjan',
          district: 'Cocody',
          postal_code: '00225',
          country: "Côte d'Ivoire",
        },
      }

      const mockCreatedOwner = {
        id: 'new-owner-123',
        ...mockInput,
      }

      const mockResponse = {
        data: {
          data: mockCreatedOwner,
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await ownerApi.createOwner(mockInput)

      expect(result.id).toBe('new-owner-123')
      expect(apiClient.post).toHaveBeenCalledWith('/owners', mockInput)
      expect(eventBus.emit).toHaveBeenCalledWith('owner:created', {
        ownerId: 'new-owner-123',
        owner: mockCreatedOwner,
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:owners', {})
    })

    it('should emit error event on failure', async () => {
      const mockInput = {
        first_name: 'Jane',
        last_name: 'Smith',
      } as any

      vi.mocked(apiClient.post).mockRejectedValue(new Error('Validation failed'))

      await expect(ownerApi.createOwner(mockInput)).rejects.toThrow()
      expect(eventBus.emit).toHaveBeenCalledWith('error:api', {
        error: expect.any(Error),
        context: 'ownerApi.createOwner',
      })
    })
  })

  describe('updateOwner', () => {
    it('should update owner and emit events', async () => {
      const mockUpdate = {
        first_name: 'Updated Name',
      }

      const mockUpdatedOwner = {
        id: 'owner-123',
        ...mockUpdate,
        last_name: 'Doe',
      }

      const mockResponse = {
        data: {
          data: mockUpdatedOwner,
        },
      }

      vi.mocked(apiClient.put).mockResolvedValue(mockResponse)

      const result = await ownerApi.updateOwner('owner-123', mockUpdate)

      expect(result.first_name).toBe('Updated Name')
      expect(apiClient.put).toHaveBeenCalledWith('/owners/owner-123', mockUpdate)
      expect(eventBus.emit).toHaveBeenCalledWith('owner:updated', {
        ownerId: 'owner-123',
        owner: mockUpdatedOwner,
      })
    })

    it('should emit verified event when status changes to verified', async () => {
      const mockUpdate = {
        verification_status: 'verified' as const,
      }

      const mockUpdatedOwner = {
        id: 'owner-123',
        verification_status: 'verified' as const,
      }

      const mockResponse = {
        data: {
          data: mockUpdatedOwner,
        },
      }

      vi.mocked(apiClient.put).mockResolvedValue(mockResponse)

      await ownerApi.updateOwner('owner-123', mockUpdate)

      expect(eventBus.emit).toHaveBeenCalledWith('owner:verified', {
        ownerId: 'owner-123',
      })
    })
  })

  describe('deactivateOwner', () => {
    it('should deactivate owner and emit events', async () => {
      const mockOwner = {
        id: 'owner-123',
        status: 'inactive',
        first_name: 'Test',
        last_name: 'Owner',
        email: 'test@example.com',
        phone: '+225123456789',
        owner_type: 'individual' as const,
        verification_status: 'pending' as const,
        properties_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        created_by: 'user-1',
        updated_by: 'user-1',
        tenant_id: 'tenant-1',
        version: 1,
      }

      vi.mocked(apiClient.put).mockResolvedValue({
        data: {
          success: true,
          message: 'Owner updated',
          data: mockOwner,
        },
      })

      const result = await ownerApi.deactivateOwner('owner-123')

      expect(apiClient.put).toHaveBeenCalledWith('/owners/owner-123', {
        status: 'inactive',
      })
      expect(eventBus.emit).toHaveBeenCalledWith('owner:deactivated', {
        ownerId: 'owner-123',
      })
      expect(result).toEqual(mockOwner)
    })
  })

  describe('getOwnersCount', () => {
    it('should return total count', async () => {
      const mockResponse = {
        data: {
          data: {
            owners: [],
            total: 25,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await ownerApi.getOwnersCount()

      expect(result).toBe(25)
    })

    it('should return 0 on error', async () => {
      vi.mocked(apiClient.get).mockRejectedValue(new Error('Failed'))

      const result = await ownerApi.getOwnersCount()

      expect(result).toBe(0)
    })
  })
})
