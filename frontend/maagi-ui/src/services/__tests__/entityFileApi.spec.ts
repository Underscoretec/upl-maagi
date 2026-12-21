import { describe, it, expect, vi, beforeEach } from 'vitest'

// Use vi.hoisted to define mocks that are referenced in vi.mock factory
const { mockGet, mockDelete } = vi.hoisted(() => ({
  mockGet: vi.fn(),
  mockDelete: vi.fn(),
}))

vi.mock('../apiClient', () => ({
  createApiClient: () => ({
    get: mockGet,
    delete: mockDelete,
  }),
  handleApiResponse: (response: { data?: { success: boolean; data: unknown } }) => {
    if (response.data?.success) {
      return response.data.data
    }
    throw new Error('API request failed')
  },
}))

// Import after mocking
import { entityFileApi } from '../entityFileApi'
import type { EntityFile } from '../entityFileApi'

describe('EntityFileApiService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getFilesByEntity', () => {
    it('should call correct endpoint with entity type and ID', async () => {
      const mockFiles: EntityFile[] = [
        {
          id: 'file-1',
          file_name: 'contract.pdf',
          original_name: 'contract.pdf',
          content_type: 'application/pdf',
          file_size: 1024,
          file_category: 'contract_document',
          entity_type: 'property',
          entity_id: 'prop-123',
          storage_provider: 'minio',
          is_public: false,
          uploaded_by: 'user-1',
          tenant_id: 'tenant-1',
          created_at: '2026-02-16T00:00:00Z',
          updated_at: '2026-02-16T00:00:00Z',
        },
      ]

      mockGet.mockResolvedValue({
        data: { success: true, data: { files: mockFiles } },
      })

      const result = await entityFileApi.getFilesByEntity('property', 'prop-123')

      expect(mockGet).toHaveBeenCalledWith('/files/entity/property/prop-123')
      expect(result).toEqual(mockFiles)
    })

    it('should handle different entity types', async () => {
      mockGet.mockResolvedValue({
        data: { success: true, data: [] },
      })

      await entityFileApi.getFilesByEntity('owner', 'owner-456')
      expect(mockGet).toHaveBeenCalledWith('/files/entity/owner/owner-456')

      await entityFileApi.getFilesByEntity('lease', 'lease-789')
      expect(mockGet).toHaveBeenCalledWith('/files/entity/lease/lease-789')
    })
  })

  describe('getDownloadUrl', () => {
    it('should call correct endpoint with default expiry', async () => {
      mockGet.mockResolvedValue({
        data: {
          success: true,
          data: { url: 'https://storage.example.com/signed-url' },
        },
      })

      const url = await entityFileApi.getDownloadUrl('file-123')

      expect(mockGet).toHaveBeenCalledWith('/files/file-123/url', {
        params: { expiry: 60 },
      })
      expect(url).toBe('https://storage.example.com/signed-url')
    })

    it('should call correct endpoint with custom expiry', async () => {
      mockGet.mockResolvedValue({
        data: {
          success: true,
          data: { url: 'https://storage.example.com/signed-url-30' },
        },
      })

      const url = await entityFileApi.getDownloadUrl('file-456', 30)

      expect(mockGet).toHaveBeenCalledWith('/files/file-456/url', {
        params: { expiry: 30 },
      })
      expect(url).toBe('https://storage.example.com/signed-url-30')
    })
  })

  describe('getFileMetadata', () => {
    it('should call correct endpoint', async () => {
      const mockFile: EntityFile = {
        id: 'file-1',
        file_name: 'photo.jpg',
        original_name: 'photo.jpg',
        content_type: 'image/jpeg',
        file_size: 2048,
        file_category: 'property_image',
        entity_type: 'property',
        entity_id: 'prop-123',
        storage_provider: 'minio',
        is_public: false,
        uploaded_by: 'user-1',
        tenant_id: 'tenant-1',
        created_at: '2026-02-16T00:00:00Z',
        updated_at: '2026-02-16T00:00:00Z',
      }

      mockGet.mockResolvedValue({
        data: { success: true, data: mockFile },
      })

      const result = await entityFileApi.getFileMetadata('file-1')

      expect(mockGet).toHaveBeenCalledWith('/files/file-1')
      expect(result).toEqual(mockFile)
    })
  })

  describe('deleteFile', () => {
    it('should call correct endpoint', async () => {
      mockDelete.mockResolvedValue({ status: 204 })

      await entityFileApi.deleteFile('file-789')

      expect(mockDelete).toHaveBeenCalledWith('/files/file-789')
    })
  })

  describe('error handling', () => {
    it('should propagate API errors for getFilesByEntity', async () => {
      mockGet.mockRejectedValue(new Error('Network error'))

      await expect(entityFileApi.getFilesByEntity('property', 'prop-123')).rejects.toThrow(
        'Network error',
      )
    })

    it('should propagate API errors for getDownloadUrl', async () => {
      mockGet.mockRejectedValue(new Error('File not found'))

      await expect(entityFileApi.getDownloadUrl('nonexistent')).rejects.toThrow('File not found')
    })

    it('should propagate API errors for deleteFile', async () => {
      mockDelete.mockRejectedValue(new Error('Permission denied'))

      await expect(entityFileApi.deleteFile('file-protected')).rejects.toThrow('Permission denied')
    })
  })
})
