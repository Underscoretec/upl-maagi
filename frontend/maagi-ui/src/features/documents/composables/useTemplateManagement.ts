import { matchesSearch } from '@/utils/searchKey'
import { ref, computed } from 'vue'
import { documentTemplatesApi } from '@/services/documentTemplatesApi'
import { documentErrorMessage } from '@/services/documentRender'
import { translate } from '@/i18n/enhancedI18n'
import type {
  DocumentTemplate,
  SetupTemplatePayload,
  SetupTemplateResponse,
  RollbackTemplatePayload,
  RollbackTemplateResponse,
  TemplateVersion,
  GenerateDocumentPayload,
  GenerateDocumentResponse,
} from '@/services/documentTemplatesApi'

export interface TemplateFilters {
  document_type?: string
  category?: string
  active_only?: boolean
  search?: string
}

export function useTemplateManagement() {
  // State
  const templates = ref<DocumentTemplate[]>([])
  const selectedTemplate = ref<DocumentTemplate | null>(null)
  const versions = ref<TemplateVersion[]>([])
  const isLoading = ref(false)
  const isSubmitting = ref(false)
  const error = ref<string | null>(null)
  const successMessage = ref<string | null>(null)
  const filters = ref<TemplateFilters>({})
  const totalTemplates = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(20)

  // Computed
  const filteredTemplates = computed(() => {
    let result = [...templates.value]

    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      result = result.filter(
        (t) =>
          matchesSearch(t.name, search) ||
          matchesSearch(t.document_type, search) ||
          (t.description && matchesSearch(t.description, search))
      )
    }

    if (filters.value.document_type) {
      result = result.filter((t) => t.document_type === filters.value.document_type)
    }

    if (filters.value.category) {
      result = result.filter((t) => t.category === filters.value.category)
    }

    if (filters.value.active_only) {
      result = result.filter((t) => t.is_active)
    }

    return result
  })

  const systemTemplates = computed(() => templates.value.filter((t) => t.is_system_template))
  const customTemplates = computed(() => templates.value.filter((t) => !t.is_system_template))
  const activeTemplates = computed(() => templates.value.filter((t) => t.is_active))
  const hasTemplates = computed(() => templates.value.length > 0)
  const totalPages = computed(() => Math.ceil(totalTemplates.value / pageSize.value))

  // Clear messages
  function clearMessages() {
    error.value = null
    successMessage.value = null
  }

  // Fetch all templates
  async function fetchTemplates() {
    isLoading.value = true
    error.value = null
    try {
      const response = await documentTemplatesApi.listTemplates({
        document_type: filters.value.document_type,
        category: filters.value.category,
        active_only: filters.value.active_only,
        search: filters.value.search,
        limit: pageSize.value,
        offset: (currentPage.value - 1) * pageSize.value,
      })
      templates.value = response.templates || []
      totalTemplates.value = response.total || 0
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load templates'
      templates.value = []
    } finally {
      isLoading.value = false
    }
  }

  // Fetch a single template
  async function fetchTemplate(id: string) {
    isLoading.value = true
    error.value = null
    try {
      selectedTemplate.value = await documentTemplatesApi.getTemplate(id)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load template'
      selectedTemplate.value = null
    } finally {
      isLoading.value = false
    }
  }

  // Setup template (multipart upload - Proposal C)
  async function setupTemplate(payload: SetupTemplatePayload): Promise<SetupTemplateResponse | null> {
    isSubmitting.value = true
    clearMessages()
    try {
      const response = await documentTemplatesApi.setupTemplate(payload)
      successMessage.value = response.message || 'Template setup complete'
      await fetchTemplates() // refresh list
      return response
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to setup template'
      return null
    } finally {
      isSubmitting.value = false
    }
  }

  // Rollback template
  async function rollbackTemplate(
    templateId: string,
    payload?: RollbackTemplatePayload
  ): Promise<RollbackTemplateResponse | null> {
    isSubmitting.value = true
    clearMessages()
    try {
      const response = await documentTemplatesApi.rollbackTemplate(templateId, payload)
      successMessage.value = response.message || 'Template rolled back successfully'
      await fetchTemplates() // refresh list
      if (selectedTemplate.value?.id === templateId) {
        await fetchTemplate(templateId) // refresh detail
      }
      return response
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to rollback template'
      return null
    } finally {
      isSubmitting.value = false
    }
  }

  // Set active version
  async function setActiveVersion(templateId: string, versionId: string) {
    try {
      isSubmitting.value = true
      await documentTemplatesApi.setActiveVersion(templateId, versionId)
      await fetchTemplates()
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to set active version'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  // Fetch template versions
  async function fetchVersions(templateId: string) {
    isLoading.value = true
    error.value = null
    try {
      versions.value = await documentTemplatesApi.listTemplateVersions(templateId)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load versions'
      versions.value = []
    } finally {
      isLoading.value = false
    }
  }

  // Delete template
  async function deleteTemplate(id: string): Promise<boolean> {
    isSubmitting.value = true
    clearMessages()
    try {
      await documentTemplatesApi.deleteTemplate(id)
      templates.value = templates.value.filter((t) => t.id !== id)
      if (selectedTemplate.value?.id === id) {
        selectedTemplate.value = null
      }
      successMessage.value = 'Template deleted successfully'
      return true
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to delete template'
      return false
    } finally {
      isSubmitting.value = false
    }
  }

  // Clone template
  async function cloneTemplate(id: string, newName?: string): Promise<boolean> {
    isSubmitting.value = true
    clearMessages()
    try {
      await documentTemplatesApi.cloneTemplate(id, newName)
      successMessage.value = 'Template cloned successfully'
      await fetchTemplates()
      return true
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to clone template'
      return false
    } finally {
      isSubmitting.value = false
    }
  }

  // Generate document from template
  async function generateDocument(payload: GenerateDocumentPayload): Promise<GenerateDocumentResponse | null> {
    isSubmitting.value = true
    clearMessages()
    try {
      const response = await documentTemplatesApi.generateDocument(payload)
      successMessage.value = 'Document generated successfully'
      return response
    } catch (err) {
      error.value = documentErrorMessage(err, translate, 'documents.templates.generate.error')
      return null
    } finally {
      isSubmitting.value = false
    }
  }

  // Update filters
  function setFilters(newFilters: TemplateFilters) {
    filters.value = { ...newFilters }
    currentPage.value = 1
  }

  // Pagination
  function setPage(page: number) {
    currentPage.value = page
  }

  return {
    // State
    templates,
    selectedTemplate,
    versions,
    isLoading,
    isSubmitting,
    error,
    successMessage,
    filters,
    totalTemplates,
    currentPage,
    pageSize,

    // Computed
    filteredTemplates,
    systemTemplates,
    customTemplates,
    activeTemplates,
    hasTemplates,
    totalPages,

    // Methods
    clearMessages,
    fetchTemplates,
    fetchTemplate,
    setupTemplate,
    rollbackTemplate,
    setActiveVersion,
    fetchVersions,
    deleteTemplate,
    cloneTemplate,
    generateDocument,
    setFilters,
    setPage,
  }
}
