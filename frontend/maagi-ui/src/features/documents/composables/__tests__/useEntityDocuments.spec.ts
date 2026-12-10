import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'

const { mockGetFilesByEntity, mockGetDownloadUrl, mockDeleteFile, mockSearchFiles } = vi.hoisted(() => ({
  mockSearchFiles: vi.fn(),
  mockGetFilesByEntity: vi.fn(),
  mockGetDownloadUrl: vi.fn(),
  mockDeleteFile: vi.fn(),
}))

vi.mock('@/services/entityFileApi', () => ({
  entityFileApi: {
    getFilesByEntity: mockGetFilesByEntity,
    searchFiles: mockSearchFiles,
    getDownloadUrl: mockGetDownloadUrl,
    deleteFile: mockDeleteFile,
  },
}))

import { useEntityDocuments } from '../useEntityDocuments'
import type { EntityFile } from '@/services/entityFileApi'

const createMockFile = (overrides: Partial<EntityFile> = {}): EntityFile => ({
  id: 'file-1',
  file_name: 'test.pdf',
  original_name: 'test.pdf',
  content_type: 'application/pdf',
  file_size: 1024,
  file_category: 'contract_document',
  entity_type: 'property',
  entity_id: 'prop-1',
  storage_provider: 'minio',
  is_public: false,
  uploaded_by: 'user-1',
  tenant_id: 'tenant-1',
  created_at: '2026-02-16T10:00:00Z',
  updated_at: '2026-02-16T10:00:00Z',
  ...overrides,
})

describe('useEntityDocuments', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('fetchFiles', () => {
    it('should populate files array', async () => {
      const mockFiles = [createMockFile()]
      mockGetFilesByEntity.mockResolvedValue(mockFiles)

      const { files, fetchFiles, isLoading } = useEntityDocuments('property', 'prop-1')

      expect(files.value).toEqual([])
      expect(isLoading.value).toBe(false)

      const promise = fetchFiles()
      expect(isLoading.value).toBe(true)

      await promise
      expect(isLoading.value).toBe(false)
      expect(files.value).toEqual(mockFiles)
    })

    it('should set error on failure', async () => {
      mockGetFilesByEntity.mockRejectedValue(new Error('Network error'))

      const { error, fetchFiles } = useEntityDocuments('property', 'prop-1')

      await fetchFiles()

      expect(error.value).toBe('Network error')
    })
  })

  describe('filteredFiles', () => {
    it('should filter by category', async () => {
      const mockFiles = [
        createMockFile({ id: '1', file_name: 'doc-1.pdf', original_name: 'doc-1.pdf', file_category: 'contract_document' }),
        createMockFile({ id: '2', file_name: 'doc-2.pdf', original_name: 'doc-2.pdf', file_category: 'property_image' }),
        createMockFile({ id: '3', file_name: 'doc-3.pdf', original_name: 'doc-3.pdf', file_category: 'contract_document' }),
      ]
      mockGetFilesByEntity.mockResolvedValue(mockFiles)

      const { filteredFiles, selectedCategory, fetchFiles } = useEntityDocuments(
        'property',
        'prop-1',
      )

      await fetchFiles()

      // No filter - all files
      expect(filteredFiles.value).toHaveLength(3)

      // Filter by contract
      selectedCategory.value = 'contract_document'
      await nextTick()
      expect(filteredFiles.value).toHaveLength(2)
      expect(filteredFiles.value.every((f) => f.file_category === 'contract_document')).toBe(true)
    })

    it('should return all when no category selected', async () => {
      const mockFiles = [
        createMockFile({ id: '1', file_name: 'doc-1.pdf', original_name: 'doc-1.pdf' }),
        createMockFile({ id: '2', file_name: 'doc-2.pdf', original_name: 'doc-2.pdf' }),
      ]
      mockGetFilesByEntity.mockResolvedValue(mockFiles)

      const { filteredFiles, selectedCategory, fetchFiles } = useEntityDocuments(
        'property',
        'prop-1',
      )

      await fetchFiles()
      selectedCategory.value = null
      await nextTick()

      expect(filteredFiles.value).toHaveLength(2)
    })
  })

  describe('downloadFile', () => {
    it('should fetch pre-signed URL and open window', async () => {
      const mockOpen = vi.fn()
      vi.stubGlobal('open', mockOpen)

      mockGetDownloadUrl.mockResolvedValue('https://storage.example.com/signed-url')

      const { downloadFile } = useEntityDocuments('property', 'prop-1')

      await downloadFile('file-123')

      expect(mockGetDownloadUrl).toHaveBeenCalledWith('file-123')
      expect(mockOpen).toHaveBeenCalledWith('https://storage.example.com/signed-url', '_blank')

      vi.unstubAllGlobals()
    })
  })

  describe('deleteFile', () => {
    it('should remove file from local list', async () => {
      const mockFiles = [
        createMockFile({ id: 'file-1' }),
        createMockFile({ id: 'file-2' }),
      ]
      mockGetFilesByEntity.mockResolvedValue(mockFiles)
      mockDeleteFile.mockResolvedValue(undefined)

      const { files, fetchFiles, deleteFile } = useEntityDocuments('property', 'prop-1')

      await fetchFiles()
      expect(files.value).toHaveLength(2)

      await deleteFile('file-1')

      expect(mockDeleteFile).toHaveBeenCalledWith('file-1')
      expect(files.value).toHaveLength(1)
      expect(files.value[0].id).toBe('file-2')
    })
  })

  describe('getFileIcon', () => {
    it('should return correct icon for PDF', () => {
      const { getFileIcon } = useEntityDocuments('property', 'prop-1')
      expect(getFileIcon('application/pdf')).toBe('document-text')
    })

    it('should return correct icon for images', () => {
      const { getFileIcon } = useEntityDocuments('property', 'prop-1')
      expect(getFileIcon('image/jpeg')).toBe('photo')
      expect(getFileIcon('image/png')).toBe('photo')
    })

    it('should return correct icon for spreadsheets', () => {
      const { getFileIcon } = useEntityDocuments('property', 'prop-1')
      expect(getFileIcon('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')).toBe(
        'table-cells',
      )
    })

    it('should return fallback icon for unknown types', () => {
      const { getFileIcon } = useEntityDocuments('property', 'prop-1')
      expect(getFileIcon('application/octet-stream')).toBe('paper-clip')
    })
  })

  describe('formatFileSize', () => {
    it('should format bytes correctly', () => {
      const { formatFileSize } = useEntityDocuments('property', 'prop-1')

      expect(formatFileSize(0)).toBe('0 B')
      expect(formatFileSize(500)).toBe('500 B')
      expect(formatFileSize(1024)).toBe('1.0 KB')
      expect(formatFileSize(1536)).toBe('1.5 KB')
      expect(formatFileSize(1048576)).toBe('1.0 MB')
      expect(formatFileSize(1073741824)).toBe('1.0 GB')
    })
  })
})

describe('useEntityDocuments without an entity (documents hub)', () => {
  beforeEach(() => vi.clearAllMocks())

  it('asks the server for the page and keeps its total', async () => {
    mockSearchFiles.mockResolvedValue({ files: [createMockFile()], total: 4099 })
    const query = { limit: 20, offset: 40, q: 'helene', sort: 'date' as const, order: 'desc' as const }
    const { fetchFiles, files, total } = useEntityDocuments(undefined, undefined, undefined, undefined, undefined, () => query)

    await fetchFiles()

    expect(mockSearchFiles).toHaveBeenCalledWith(query)
    expect(files.value).toHaveLength(1)
    expect(total.value).toBe(4099)
  })

  it('keeps the newest request when replies arrive out of order', async () => {
    let releaseFirst: (v: unknown) => void = () => {}
    mockSearchFiles
      .mockReturnValueOnce(new Promise((resolve) => { releaseFirst = resolve }))
      .mockResolvedValueOnce({ files: [createMockFile({ id: 'new' })], total: 1 })
    const { fetchFiles, files, total } = useEntityDocuments(undefined, undefined, undefined, undefined, undefined, () => ({ limit: 20, offset: 0 }))

    const first = fetchFiles()
    await fetchFiles()
    releaseFirst({ files: [createMockFile({ id: 'old' }), createMockFile({ id: 'old2' })], total: 2 })
    await first
    await nextTick()

    expect(files.value.map((f) => f.id)).toEqual(['new'])
    expect(total.value).toBe(1)
  })
})
