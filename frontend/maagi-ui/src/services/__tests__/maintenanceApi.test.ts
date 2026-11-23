/**
 * Tests confirming that maintenanceApi propagates errors instead of returning mock data.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'

const mockGet = vi.fn()
const mockPost = vi.fn()
const mockPatch = vi.fn()
const mockDelete = vi.fn()

vi.mock('../apiClient', () => ({
  createApiClient: () => ({
    get: mockGet,
    post: mockPost,
    patch: mockPatch,
    delete: mockDelete,
  }),
  handleApiResponse: vi.fn((response) => response.data.data),
  buildQueryParams: vi.fn(() => new URLSearchParams()),
  uploadFiles: vi.fn(),
}))

const { maintenanceApi } = await import('../maintenanceApi')

describe('maintenanceApi — no mock fallback on error', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getMaintenanceRequests', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('401 Unauthorized'))

      await expect(maintenanceApi.getMaintenanceRequests()).rejects.toThrow('401 Unauthorized')
    })
  })

  describe('getMaintenanceRequest', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))

      await expect(maintenanceApi.getMaintenanceRequest('maint-1')).rejects.toThrow('404 Not Found')
    })
  })

  describe('updateMaintenanceRequest', () => {
    it('rejects when the API call throws', async () => {
      mockPatch.mockRejectedValueOnce(new Error('500 Internal Server Error'))

      await expect(
        maintenanceApi.updateMaintenanceRequest('maint-1', { title: 'Updated' })
      ).rejects.toThrow('500 Internal Server Error')
    })
  })

  describe('assignMaintenanceRequest', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('Network error'))

      await expect(
        maintenanceApi.assignMaintenanceRequest({
          maintenanceRequestId: 'maint-1',
          contractorId: 'c1',
        })
      ).rejects.toThrow('Network error')
    })
  })

  describe('addMaintenanceNote', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('timeout'))

      await expect(
        maintenanceApi.addMaintenanceNote('maint-1', 'Test note')
      ).rejects.toThrow('timeout')
    })
  })

  describe('getMaintenanceNotes', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('CORS error'))

      await expect(maintenanceApi.getMaintenanceNotes('maint-1')).rejects.toThrow('CORS error')
    })
  })

  describe('updateMaintenanceStatus', () => {
    it('rejects when the API call throws', async () => {
      mockPatch.mockRejectedValueOnce(new Error('409 Conflict'))

      await expect(
        maintenanceApi.updateMaintenanceStatus('maint-1', 'completed')
      ).rejects.toThrow('409 Conflict')
    })
  })

  describe('bulkUpdateMaintenanceRequests', () => {
    it('rejects when the API call throws', async () => {
      mockPatch.mockRejectedValueOnce(new Error('400 Bad Request'))

      await expect(
        maintenanceApi.bulkUpdateMaintenanceRequests({
          requestIds: ['maint-1'],
          updates: { status: 'closed' },
        })
      ).rejects.toThrow('400 Bad Request')
    })
  })

  describe('getMaintenanceStatistics', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Service Unavailable'))

      await expect(maintenanceApi.getMaintenanceStatistics()).rejects.toThrow('Service Unavailable')
    })
  })

  describe('getOverdueMaintenanceRequests', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(maintenanceApi.getOverdueMaintenanceRequests()).rejects.toThrow()
    })
  })

  describe('getUrgentMaintenanceRequests', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(maintenanceApi.getUrgentMaintenanceRequests()).rejects.toThrow()
    })
  })

  describe('generateMaintenanceReport', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('timeout'))

      await expect(
        maintenanceApi.generateMaintenanceReport('month')
      ).rejects.toThrow('timeout')
    })
  })

  describe('deleteMaintenanceImage', () => {
    it('rejects when the API call throws', async () => {
      mockDelete.mockRejectedValueOnce(new Error('404 Not Found'))

      await expect(
        maintenanceApi.deleteMaintenanceImage('maint-1', 'img-1')
      ).rejects.toThrow('404 Not Found')
    })
  })
})
