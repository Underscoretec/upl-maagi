import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'

const {
  mockListTemplates,
  mockGetTemplate,
  mockSetupTemplate,
  mockRollbackTemplate,
  mockListTemplateVersions,
  mockDeleteTemplate,
  mockCloneTemplate,
  mockGenerateDocument,
} = vi.hoisted(() => ({
  mockListTemplates: vi.fn(),
  mockGetTemplate: vi.fn(),
  mockSetupTemplate: vi.fn(),
  mockRollbackTemplate: vi.fn(),
  mockListTemplateVersions: vi.fn(),
  mockDeleteTemplate: vi.fn(),
  mockCloneTemplate: vi.fn(),
  mockGenerateDocument: vi.fn(),
}))

vi.mock('@/services/documentTemplatesApi', () => ({
  documentTemplatesApi: {
    listTemplates: mockListTemplates,
    getTemplate: mockGetTemplate,
    setupTemplate: mockSetupTemplate,
    rollbackTemplate: mockRollbackTemplate,
    listTemplateVersions: mockListTemplateVersions,
    deleteTemplate: mockDeleteTemplate,
    cloneTemplate: mockCloneTemplate,
    generateDocument: mockGenerateDocument,
  },
}))

import { useTemplateManagement } from '../useTemplateManagement'

const createMockTemplate = (overrides = {}) => ({
  id: 'tmpl-1',
  tenant_id: 'tenant-1',
  document_type: 'invoice',
  name: 'Invoice Template',
  description: 'Default invoice template',
  category: 'financial',
  is_system_template: false,
  is_active: true,
  is_default: false,
  version_count: 2,
  version_number: 2,
  created_at: '2026-02-15T10:00:00Z',
  updated_at: '2026-02-15T10:00:00Z',
  created_by: 'user-1',
  ...overrides,
})

describe('useTemplateManagement', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('fetchTemplates', () => {
    it('should populate templates array', async () => {
      const mockTemplates = [createMockTemplate(), createMockTemplate({ id: 'tmpl-2', name: 'Lease Template' })]
      mockListTemplates.mockResolvedValue({ templates: mockTemplates, total: 2 })

      const { templates, totalTemplates, fetchTemplates, isLoading } = useTemplateManagement()

      expect(templates.value).toEqual([])
      expect(isLoading.value).toBe(false)

      const promise = fetchTemplates()
      expect(isLoading.value).toBe(true)

      await promise
      expect(isLoading.value).toBe(false)
      expect(templates.value).toHaveLength(2)
      expect(totalTemplates.value).toBe(2)
    })

    it('should handle API error', async () => {
      mockListTemplates.mockRejectedValue(new Error('Network error'))

      const { error, fetchTemplates } = useTemplateManagement()

      await fetchTemplates()

      expect(error.value).toBe('Network error')
    })

    it('should handle empty response', async () => {
      mockListTemplates.mockResolvedValue({ templates: null, total: 0 })

      const { templates, fetchTemplates } = useTemplateManagement()
      await fetchTemplates()

      expect(templates.value).toEqual([])
    })
  })

  describe('fetchTemplate', () => {
    it('should set selectedTemplate', async () => {
      const mockTemplate = createMockTemplate()
      mockGetTemplate.mockResolvedValue(mockTemplate)

      const { selectedTemplate, fetchTemplate } = useTemplateManagement()

      await fetchTemplate('tmpl-1')

      expect(selectedTemplate.value).toEqual(mockTemplate)
      expect(mockGetTemplate).toHaveBeenCalledWith('tmpl-1')
    })

    it('should handle error', async () => {
      mockGetTemplate.mockRejectedValue(new Error('Not found'))

      const { selectedTemplate, error, fetchTemplate } = useTemplateManagement()

      await fetchTemplate('tmpl-999')

      expect(selectedTemplate.value).toBeNull()
      expect(error.value).toBe('Not found')
    })
  })

  describe('setupTemplate', () => {
    it('should call API and refresh list', async () => {
      const setupResponse = {
        template_id: 'tmpl-new',
        version_id: 'ver-1',
        version_number: 1,
        is_default: false,
        message: 'Template setup complete',
      }
      mockSetupTemplate.mockResolvedValue(setupResponse)
      mockListTemplates.mockResolvedValue({ templates: [], total: 0 })

      const { setupTemplate, successMessage } = useTemplateManagement()

      const payload = {
        template: new File(['content'], 'test.hbs'),
        document_type: 'invoice',
        name: 'Test Template',
      }
      const result = await setupTemplate(payload)

      expect(result).toEqual(setupResponse)
      expect(mockSetupTemplate).toHaveBeenCalledWith(payload)
      expect(successMessage.value).toBe('Template setup complete')
      // Should have refreshed the list
      expect(mockListTemplates).toHaveBeenCalled()
    })

    it('should handle error', async () => {
      mockSetupTemplate.mockRejectedValue(new Error('Upload failed'))

      const { setupTemplate, error } = useTemplateManagement()

      const result = await setupTemplate({
        template: new File([''], 'test.hbs'),
        document_type: 'invoice',
        name: 'Test',
      })

      expect(result).toBeNull()
      expect(error.value).toBe('Upload failed')
    })
  })

  describe('rollbackTemplate', () => {
    it('should call API and refresh list', async () => {
      const rollbackResponse = {
        template_id: 'tmpl-1',
        new_version_id: 'ver-3',
        new_version_number: 3,
        rolled_back_from: 2,
        message: 'Rolled back successfully',
      }
      mockRollbackTemplate.mockResolvedValue(rollbackResponse)
      mockListTemplates.mockResolvedValue({ templates: [], total: 0 })

      const { rollbackTemplate, successMessage } = useTemplateManagement()

      const result = await rollbackTemplate('tmpl-1', { target_version: 1 })

      expect(result).toEqual(rollbackResponse)
      expect(mockRollbackTemplate).toHaveBeenCalledWith('tmpl-1', { target_version: 1 })
      expect(successMessage.value).toBe('Rolled back successfully')
    })

    it('should handle error', async () => {
      mockRollbackTemplate.mockRejectedValue(new Error('Rollback failed'))

      const { rollbackTemplate, error } = useTemplateManagement()

      const result = await rollbackTemplate('tmpl-1')

      expect(result).toBeNull()
      expect(error.value).toBe('Rollback failed')
    })
  })

  describe('fetchVersions', () => {
    it('should populate versions array', async () => {
      const mockVersions = [
        { id: 'v-1', template_id: 'tmpl-1', version_number: 1, html_content: '<h1>v1</h1>', is_published: true, created_at: '2026-02-15T10:00:00Z' },
        { id: 'v-2', template_id: 'tmpl-1', version_number: 2, html_content: '<h1>v2</h1>', is_published: true, created_at: '2026-02-16T10:00:00Z' },
      ]
      mockListTemplateVersions.mockResolvedValue(mockVersions)

      const { versions, fetchVersions } = useTemplateManagement()

      await fetchVersions('tmpl-1')

      expect(versions.value).toHaveLength(2)
      expect(mockListTemplateVersions).toHaveBeenCalledWith('tmpl-1')
    })

    it('should handle error', async () => {
      mockListTemplateVersions.mockRejectedValue(new Error('Version fetch failed'))

      const { versions, error, fetchVersions } = useTemplateManagement()

      await fetchVersions('tmpl-1')

      expect(versions.value).toEqual([])
      expect(error.value).toBe('Version fetch failed')
    })
  })

  describe('deleteTemplate', () => {
    it('should remove from local list', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [createMockTemplate({ id: 'tmpl-1' }), createMockTemplate({ id: 'tmpl-2' })],
        total: 2,
      })
      mockDeleteTemplate.mockResolvedValue(undefined)

      const { templates, fetchTemplates, deleteTemplate, successMessage } = useTemplateManagement()

      await fetchTemplates()
      expect(templates.value).toHaveLength(2)

      const result = await deleteTemplate('tmpl-1')

      expect(result).toBe(true)
      expect(templates.value).toHaveLength(1)
      expect(templates.value[0].id).toBe('tmpl-2')
      expect(successMessage.value).toBe('Template deleted successfully')
    })

    it('should clear selectedTemplate if deleted', async () => {
      const tmpl = createMockTemplate({ id: 'tmpl-1' })
      mockListTemplates.mockResolvedValue({ templates: [tmpl], total: 1 })
      mockGetTemplate.mockResolvedValue(tmpl)
      mockDeleteTemplate.mockResolvedValue(undefined)

      const { selectedTemplate, fetchTemplates, fetchTemplate, deleteTemplate } = useTemplateManagement()

      await fetchTemplates()
      await fetchTemplate('tmpl-1')
      expect(selectedTemplate.value).toBeTruthy()

      await deleteTemplate('tmpl-1')
      expect(selectedTemplate.value).toBeNull()
    })

    it('should handle error', async () => {
      mockDeleteTemplate.mockRejectedValue(new Error('Delete failed'))

      const { deleteTemplate, error } = useTemplateManagement()

      const result = await deleteTemplate('tmpl-1')

      expect(result).toBe(false)
      expect(error.value).toBe('Delete failed')
    })
  })

  describe('cloneTemplate', () => {
    it('should call API and refresh list', async () => {
      mockCloneTemplate.mockResolvedValue({ id: 'tmpl-clone' })
      mockListTemplates.mockResolvedValue({ templates: [], total: 0 })

      const { cloneTemplate, successMessage } = useTemplateManagement()

      const result = await cloneTemplate('tmpl-1', 'Copy of Template')

      expect(result).toBe(true)
      expect(mockCloneTemplate).toHaveBeenCalledWith('tmpl-1', 'Copy of Template')
      expect(successMessage.value).toBe('Template cloned successfully')
    })

    it('should handle error', async () => {
      mockCloneTemplate.mockRejectedValue(new Error('Clone failed'))

      const { cloneTemplate, error } = useTemplateManagement()

      const result = await cloneTemplate('tmpl-1')

      expect(result).toBe(false)
      expect(error.value).toBe('Clone failed')
    })
  })

  describe('generateDocument', () => {
    it('should call API and return response', async () => {
      const genResponse = {
        document_id: 'doc-1',
        document_number: 'INV-2026-001',
        pdf_path: '/docs/inv.pdf',
        download_url: 'https://storage/signed-url',
        download_url_expires_at: '2026-02-18T11:00:00Z',
      }
      mockGenerateDocument.mockResolvedValue(genResponse)

      const { generateDocument, successMessage } = useTemplateManagement()

      const result = await generateDocument({
        template_id: 'tmpl-1',
        entity_ref: 'invoice:inv-123',
      })

      expect(result).toEqual(genResponse)
      expect(successMessage.value).toBe('Document generated successfully')
    })

    it('should handle error', async () => {
      mockGenerateDocument.mockRejectedValue(new Error('Generation failed'))

      const { generateDocument, error } = useTemplateManagement()

      const result = await generateDocument({ template_id: 'tmpl-1' })

      expect(result).toBeNull()
      // The technical message is never shown; the translated generic one is
      // (no i18n instance in this test, so the key itself).
      expect(error.value).toBe('documents.templates.generate.error')
    })
  })

  describe('filteredTemplates', () => {
    it('should filter by search', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [
          createMockTemplate({ id: '1', name: 'Invoice Template' }),
          createMockTemplate({ id: '2', name: 'Lease Agreement', document_type: 'lease', description: 'Lease template' }),
        ],
        total: 2,
      })

      const { filteredTemplates, fetchTemplates, setFilters } = useTemplateManagement()
      await fetchTemplates()

      setFilters({ search: 'invoice' })
      await nextTick()

      expect(filteredTemplates.value).toHaveLength(1)
      expect(filteredTemplates.value[0].name).toBe('Invoice Template')
    })

    it('should filter by document_type', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [
          createMockTemplate({ id: '1', document_type: 'invoice' }),
          createMockTemplate({ id: '2', document_type: 'lease' }),
        ],
        total: 2,
      })

      const { filteredTemplates, fetchTemplates, setFilters } = useTemplateManagement()
      await fetchTemplates()

      setFilters({ document_type: 'lease' })
      await nextTick()

      expect(filteredTemplates.value).toHaveLength(1)
      expect(filteredTemplates.value[0].document_type).toBe('lease')
    })

    it('should filter by active_only', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [
          createMockTemplate({ id: '1', is_active: true }),
          createMockTemplate({ id: '2', is_active: false }),
        ],
        total: 2,
      })

      const { filteredTemplates, fetchTemplates, setFilters } = useTemplateManagement()
      await fetchTemplates()

      setFilters({ active_only: true })
      await nextTick()

      expect(filteredTemplates.value).toHaveLength(1)
      expect(filteredTemplates.value[0].is_active).toBe(true)
    })
  })

  describe('computed properties', () => {
    it('should compute systemTemplates and customTemplates', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [
          createMockTemplate({ id: '1', is_system_template: true }),
          createMockTemplate({ id: '2', is_system_template: false }),
          createMockTemplate({ id: '3', is_system_template: false }),
        ],
        total: 3,
      })

      const { systemTemplates, customTemplates, fetchTemplates } = useTemplateManagement()
      await fetchTemplates()

      expect(systemTemplates.value).toHaveLength(1)
      expect(customTemplates.value).toHaveLength(2)
    })

    it('should compute activeTemplates', async () => {
      mockListTemplates.mockResolvedValue({
        templates: [
          createMockTemplate({ id: '1', is_active: true }),
          createMockTemplate({ id: '2', is_active: false }),
        ],
        total: 2,
      })

      const { activeTemplates, fetchTemplates } = useTemplateManagement()
      await fetchTemplates()

      expect(activeTemplates.value).toHaveLength(1)
    })

    it('should compute hasTemplates', async () => {
      mockListTemplates.mockResolvedValue({ templates: [], total: 0 })

      const { hasTemplates, fetchTemplates } = useTemplateManagement()
      await fetchTemplates()

      expect(hasTemplates.value).toBe(false)

      mockListTemplates.mockResolvedValue({ templates: [createMockTemplate()], total: 1 })
      await fetchTemplates()

      expect(hasTemplates.value).toBe(true)
    })
  })

  describe('setFilters', () => {
    it('should update filters and reset page', async () => {
      const { filters, currentPage, setFilters, setPage } = useTemplateManagement()

      setPage(3)
      expect(currentPage.value).toBe(3)

      setFilters({ search: 'test', document_type: 'invoice' })
      await nextTick()

      expect(filters.value.search).toBe('test')
      expect(filters.value.document_type).toBe('invoice')
      expect(currentPage.value).toBe(1) // reset
    })
  })

  describe('clearMessages', () => {
    it('should clear error and success message', async () => {
      mockListTemplates.mockRejectedValue(new Error('Error'))

      const { error, successMessage, clearMessages, fetchTemplates } = useTemplateManagement()

      await fetchTemplates()
      expect(error.value).toBeTruthy()

      clearMessages()

      expect(error.value).toBeNull()
      expect(successMessage.value).toBeNull()
    })
  })
})
