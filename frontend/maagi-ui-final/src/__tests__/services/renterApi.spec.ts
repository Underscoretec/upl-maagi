import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { renterApi } from '@/services/renterApi'
import { apiClient } from '@/services/apiClient'
import { eventBus } from '@/utils/event-bus'

vi.mock('@/services/apiClient')
vi.mock('@/utils/event-bus')

describe('RenterApiService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getRenters', () => {
    it('should fetch renters successfully', async () => {
      const mockRenters = [
        {
          id: '1',
          first_name: 'Alice',
          last_name: 'Johnson',
          email: 'alice@example.com',
          phone: '+2250987654321',
        },
      ]

      const mockResponse = {
        data: {
          tenant_profiles: mockRenters,
          total: 1,
          page: 1,
          page_size: 10,
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await renterApi.getRenters()

      expect(result.data.renters).toHaveLength(1)
      expect(result.data.total).toBe(1)
      // RenterApi doesn't pass empty filters, so params should be undefined or {}
      expect(apiClient.get).toHaveBeenCalledWith(
        '/rental/tenant-profiles',
        expect.objectContaining({}),
      )
    })

    it('should apply filters correctly', async () => {
      const mockResponse = {
        data: {
          data: {
            renters: [],
            total: 0,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      await renterApi.getRenters({
        search: 'Alice',
        page: 1,
        page_size: 10,
      })

      expect(apiClient.get).toHaveBeenCalledWith('/rental/tenant-profiles', {
        params: {
          search: 'Alice',
          page: 1,
          page_size: 10,
        },
      })
    })
  })

  describe('getRenterById', () => {
    it('should fetch a single renter', async () => {
      const mockRenter = {
        id: '123',
        first_name: 'Alice',
        last_name: 'Johnson',
        email: 'alice@example.com',
      }

      const mockResponse = {
        data: {
          data: mockRenter,
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await renterApi.getRenterById('123')

      expect(result.id).toBe('123')
      expect(result.first_name).toBe('Alice')
      expect(apiClient.get).toHaveBeenCalledWith('/rental/tenant-profiles/123')
    })
  })

  describe('createRenter', () => {
    it('should create renter and emit events', async () => {
      const mockInput = {
        first_name: 'Bob',
        last_name: 'Wilson',
        email: 'bob@example.com',
        phone: '+2250123456789',
        date_of_birth: '1990-01-01',
        preferred_move_in_date: '2024-01-01',
      }

      const mockCreatedRenter = {
        id: 'new-renter-123',
        ...mockInput,
      }

      const mockResponse = {
        data: {
          data: mockCreatedRenter,
        },
      }

      // Mock multi-step creation (tenant profile + contact + preferences)
      vi.mocked(apiClient.post)
        .mockResolvedValueOnce(mockResponse) // Create tenant
        .mockResolvedValueOnce({ data: { success: true } }) // Create contact
        .mockResolvedValueOnce({ data: { success: true } }) // Create preferences

      const result = await renterApi.createRenter(mockInput)

      expect(result.id).toBe('new-renter-123')
      expect(eventBus.emit).toHaveBeenCalledWith('renter:created', {
        renterId: 'new-renter-123',
        renter: mockCreatedRenter,
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:renters', {})
    })

    it('should emit error event on failure', async () => {
      const mockInput = {
        first_name: 'Bob',
        last_name: 'Wilson',
      } as any

      vi.mocked(apiClient.post).mockRejectedValue(new Error('Validation failed'))

      await expect(renterApi.createRenter(mockInput)).rejects.toThrow()
      expect(eventBus.emit).toHaveBeenCalledWith('error:api', {
        error: expect.any(Error),
        context: 'renterApi.createRenter',
      })
    })
  })

  describe('updateRenter', () => {
    it('should update renter and emit events', async () => {
      const mockUpdate = {
        first_name: 'Updated Name',
      }

      const mockUpdatedRenter = {
        id: 'renter-123',
        ...mockUpdate,
        last_name: 'Wilson',
      }

      const mockResponse = {
        data: {
          data: mockUpdatedRenter,
        },
      }

      vi.mocked(apiClient.put).mockResolvedValue(mockResponse)

      const result = await renterApi.updateRenter('renter-123', mockUpdate)

      expect(result.first_name).toBe('Updated Name')
      expect(apiClient.put).toHaveBeenCalledWith('/rental/tenant-profiles/renter-123', mockUpdate)
      expect(eventBus.emit).toHaveBeenCalledWith('renter:updated', {
        renterId: 'renter-123',
        renter: mockUpdatedRenter,
      })
    })
  })

  describe('deleteRenter', () => {
    it('should delete renter and emit events', async () => {
      vi.mocked(apiClient.delete).mockResolvedValue({})

      await renterApi.deleteRenter('renter-123')

      expect(apiClient.delete).toHaveBeenCalledWith('/rental/tenant-profiles/renter-123')
      expect(eventBus.emit).toHaveBeenCalledWith('renter:deleted', {
        renterId: 'renter-123',
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:renters', {})
    })
  })

  describe('getRentersCount', () => {
    it('should return total count', async () => {
      const mockResponse = {
        data: {
          data: {
            renters: [],
            total: 15,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await renterApi.getRentersCount()

      expect(result).toBe(15)
    })

    it('should return 0 on error', async () => {
      vi.mocked(apiClient.get).mockRejectedValue(new Error('Failed'))

      const result = await renterApi.getRentersCount()

      expect(result).toBe(0)
    })
  })
})
