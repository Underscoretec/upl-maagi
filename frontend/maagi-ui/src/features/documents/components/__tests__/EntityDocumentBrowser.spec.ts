import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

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

import EntityDocumentBrowser from '../EntityDocumentBrowser.vue'
import type { EntityFile } from '@/services/entityFileApi'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      documents: {
        browser: {
          title: 'Documents',
          empty: 'No documents found',
          loading: 'Loading documents...',
          error: 'Failed to load documents',
          retry: 'Retry',
          filter: {
            all: 'All types',
            contract_document: 'Contracts',
            property_image: 'Property Images',
            property_document: 'Property Documents',
            financial_document: 'Financial Documents',
            lease_document: 'Lease Documents',
            legal_document: 'Legal Documents',
            maintenance_photo: 'Maintenance Photos',
            tenant_document: 'Tenant Documents',
            owner_document: 'Owner Documents',
            property_inspection: 'Inspections',
            marketing_material: 'Marketing Materials',
            user_document: 'User Documents',
            other: 'Other',
          },
          columns: {
            name: 'Name',
            category: 'Category',
            size: 'Size',
            uploadedAt: 'Uploaded',
            actions: 'Actions',
          },
          actions: {
            download: 'Download',
            preview: 'Preview',
            delete: 'Delete',
            confirmDelete: 'Are you sure you want to delete this document?',
          },
          preview: {
            title: 'File Preview',
            unsupported: 'Preview not available',
            downloadInstead: 'Download to view',
          },
          sort: { name: 'Name', date: 'Date', size: 'Size' },
        },
      },
    },
  },
})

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

function mountComponent(props = {}) {
  return mount(EntityDocumentBrowser, {
    props: {
      entityType: 'property' as const,
      entityId: 'prop-1',
      ...props,
    },
    global: {
      plugins: [i18n],
      stubs: {
        Teleport: true,
        FilePreviewModal: true,
      },
    },
  })
}

describe('EntityDocumentBrowser', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('should show loading skeleton during fetch', async () => {
    // Make the promise never resolve to keep loading state
    mockGetFilesByEntity.mockReturnValue(new Promise(() => {}))

    const wrapper = mountComponent()
    // Wait for onMounted to fire and fetchFiles to set isLoading = true
    await nextTick()

    expect(wrapper.text()).toContain('Loading documents...')
  })

  it('should show empty state when no files', async () => {
    mockGetFilesByEntity.mockResolvedValue([])

    const wrapper = mountComponent()
    await flushPromises()

    expect(wrapper.text()).toContain('No documents found')
  })

  it('should render file list from data', async () => {
    const files = [
      createMockFile({ id: '1', file_name: 'contract.pdf', original_name: 'contract.pdf', file_size: 2048 }),
      createMockFile({ id: '2', file_name: 'photo.jpg', original_name: 'photo.jpg', content_type: 'image/jpeg', file_size: 4096 }),
    ]
    mockGetFilesByEntity.mockResolvedValue(files)

    const wrapper = mountComponent()
    await flushPromises()

    expect(wrapper.text()).toContain('contract.pdf')
    expect(wrapper.text()).toContain('photo.jpg')
    expect(wrapper.text()).toContain('(2)')
  })

  it('should show error state with retry on failure', async () => {
    mockGetFilesByEntity.mockRejectedValue(new Error('Network error'))

    const wrapper = mountComponent()
    await flushPromises()

    expect(wrapper.text()).toContain('Failed to load documents')
    expect(wrapper.text()).toContain('Retry')
  })

  it('should show error and allow retry', async () => {
    mockGetFilesByEntity.mockRejectedValueOnce(new Error('error'))
    mockGetFilesByEntity.mockResolvedValueOnce([createMockFile()])

    const wrapper = mountComponent()
    await flushPromises()

    // Click retry
    const retryBtn = wrapper.find('button')
    await retryBtn.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('test.pdf')
  })

  it('should respect showDelete prop', async () => {
    mockGetFilesByEntity.mockResolvedValue([createMockFile()])

    // Without showDelete
    const wrapper = mountComponent({ showDelete: false })
    await flushPromises()

    const deleteButtons = wrapper.findAll('[aria-label="Delete"]')
    expect(deleteButtons).toHaveLength(0)
  })

  it('should show delete button when showDelete is true', async () => {
    mockGetFilesByEntity.mockResolvedValue([createMockFile()])

    const wrapper = mountComponent({ showDelete: true })
    await flushPromises()

    const deleteButtons = wrapper.findAll('[aria-label="Delete"]')
    expect(deleteButtons.length).toBeGreaterThan(0)
  })

  it("searches an entity's files by name, ignoring accents", async () => {
    const files = [
      createMockFile({ id: '1', file_name: 'etat-des-lieux.pdf', original_name: 'État des lieux.pdf' }),
      createMockFile({ id: '2', file_name: 'photo.jpg', original_name: 'photo.jpg' }),
    ]
    mockGetFilesByEntity.mockResolvedValue(files)

    const wrapper = mountComponent()
    await flushPromises()
    expect(wrapper.text()).toContain('(2)')

    await wrapper.setProps({ searchQuery: 'etat' })
    await flushPromises()
    expect(wrapper.text()).toContain('(1)')
    expect(wrapper.text()).toContain('État des lieux.pdf')
    expect(wrapper.text()).not.toContain('photo.jpg')
  })

  it('asks the server for an entity section filtered by kind of document', async () => {
    mockSearchFiles.mockResolvedValue({ files: [createMockFile()], total: 1 })
    mountComponent({ documentTypes: ['rent_notices', 'invoices'] })
    await flushPromises()

    expect(mockGetFilesByEntity).not.toHaveBeenCalled()
    expect(mockSearchFiles).toHaveBeenCalledWith(
      expect.objectContaining({ entityType: 'property', entityId: 'prop-1', types: ['rent_notices', 'invoices'] }),
    )
  })
})

describe('EntityDocumentBrowser without an entity (documents hub)', () => {
  beforeEach(() => vi.clearAllMocks())

  function mountHub(props: Record<string, unknown> = {}) {
    return mount(EntityDocumentBrowser, {
      props: { title: 'All Documents', ...props },
      global: { plugins: [i18n], stubs: { Teleport: true, FilePreviewModal: true } },
    })
  }

  it('shows the server total, not the size of the page', async () => {
    mockSearchFiles.mockResolvedValue({
      files: [createMockFile({ id: 'a' }), createMockFile({ id: 'b' })],
      total: 4099,
    })
    const wrapper = mountHub()
    await flushPromises()

    expect(mockSearchFiles).toHaveBeenCalledWith(expect.objectContaining({ limit: 20, offset: 0, sort: 'date', order: 'desc' }))
    expect(wrapper.text()).toContain('(4099)')
  })

  it('sends the search to the server once the user stops typing', async () => {
    vi.useFakeTimers()
    try {
      mockSearchFiles.mockResolvedValue({ files: [], total: 0 })
      const wrapper = mountHub()
      await flushPromises()
      mockSearchFiles.mockClear()

      await wrapper.setProps({ searchQuery: 'hel' })
      await wrapper.setProps({ searchQuery: 'helene' })
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      const calls = mockSearchFiles.mock.calls.map((c) => c[0].q)
      expect(calls.at(-1)).toBe('helene')
      expect(calls).not.toContain('hel')
    } finally {
      vi.useRealTimers()
    }
  })

  it('passes the type filter to the server', async () => {
    mockSearchFiles.mockResolvedValue({ files: [], total: 0 })
    mountHub({ documentTypes: ['rent_notices'] })
    await flushPromises()
    expect(mockSearchFiles).toHaveBeenCalledWith(expect.objectContaining({ types: ['rent_notices'] }))
  })
})
