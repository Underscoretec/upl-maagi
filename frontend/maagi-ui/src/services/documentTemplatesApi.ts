import { createApiClient, handleApiResponse, buildQueryParams, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import { documentDownloadUrl, waitForDocumentReady } from './documentRender'

// Document Template Types
export interface DocumentTemplate {
  id: string
  tenant_id: string
  document_type: string
  name: string
  description?: string
  category?: string
  is_system_template: boolean
  is_active: boolean
  is_default: boolean
  version_count: number
  version_number: number
  current_version_id?: string
  created_at: string
  updated_at: string
  created_by?: string
}

export interface ListTemplatesResponse {
  templates: DocumentTemplate[]
  total: number
  page: number
  limit: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface CreateTemplatePayload {
  name: string
  document_type: string
  description?: string
  category?: string
  html_template: string
  css_content?: string
  supported_languages?: string[]
  based_on_template_id?: string
}

// Setup Template (Proposal C - multipart upload)
export interface SetupTemplatePayload {
  template: File          // .hbs file
  document_type: string   // e.g., "invoice", "lease"
  name: string
  description?: string
  category?: string       // e.g., "rental", "financial"
  supported_languages?: string  // comma-separated, e.g., "fr,en"
  branding?: string       // JSON string with branding settings
  set_default?: boolean
}

export interface SetupTemplateResponse {
  template_id: string
  version_id: string
  version_number: number
  is_default: boolean
  message: string
}

// Rollback Template
export interface RollbackTemplatePayload {
  target_version_id?: string  // Changed from target_version?: number
}

export interface RollbackTemplateResponse {
  version_id: string
  version_number: number
}

// Template Version
export interface TemplateVersion {
  id: string
  template_id: string
  version_number: number
  html_content: string
  css_content?: string
  is_published: boolean
  published_at?: string
  created_at: string
  created_by?: string
}

// Create Template Version
export interface CreateTemplateVersionPayload {
  html_template: string
  css_content?: string
  change_notes?: string
}

export interface CreateTemplateVersionResponse {
  version_id: string
  version_number: number
}

// Generate Document with entity ref
export interface GenerateDocumentPayload {
  document_type: string    // required: e.g., "invoice", "lease"
  title: string            // required: document title
  template_id?: string     // optional: specific template ID
  description?: string
  language?: string        // e.g., "en", "fr"
  data?: Record<string, any>  // template placeholder data
  entity_ref?: string      // format: "type:uuid", e.g., "invoice:abc-123"
  related_entity?: string
}

export interface GenerateDocumentResponse {
  document_id: string
  document_number: string
  pdf_path: string
  download_url: string
  download_url_expires_at: string
  /** "ready", or "rendering" while the PDF is still being prepared (HTTP 202) */
  status?: 'ready' | 'rendering'
  /** The document revision this render produces */
  revision?: number
}

export interface GenerateDocumentOptions {
  /** Called when the PDF needs more than a moment, to show "Preparing the PDF…". */
  onPreparing?: () => void
  /** How long the screen waits for the PDF (default one minute). */
  waitMs?: number
}

// Preview Template
export interface PreviewTemplatePayload {
  data: Record<string, any>
  language?: string
}

export interface PreviewTemplateResponse {
  html_preview: string
  template: DocumentTemplate
  version: TemplateVersion
}

class DocumentTemplatesApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * List all templates
   */
  async listTemplates(filters?: {
    document_type?: string
    category?: string
    active_only?: boolean
    default_only?: boolean
    search?: string
    limit?: number
    offset?: number
    sort_by?: string
    sort_order?: string
  }): Promise<ListTemplatesResponse> {
    try {
      const queryParams = buildQueryParams({
        document_type: filters?.document_type,
        category: filters?.category,
        active_only: filters?.active_only?.toString(),
        default_only: filters?.default_only?.toString(),
        search: filters?.search,
        limit: filters?.limit?.toString() || '20',
        offset: filters?.offset?.toString() || '0',
        sort_by: filters?.sort_by,
        sort_order: filters?.sort_order
      })

      const response = await this.client.get<ApiResponse<ListTemplatesResponse>>(
        `/documents/templates?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('List templates API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get a specific template by ID
   */
  async getTemplate(id: string): Promise<DocumentTemplate> {
    try {
      const response = await this.client.get<ApiResponse<DocumentTemplate>>(`/documents/templates/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Get template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Create a new template
   */
  async createTemplate(payload: CreateTemplatePayload): Promise<any> {
    try {
      const response = await this.client.post<ApiResponse<any>>('/documents/templates', payload)
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Create template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Update a template
   */
  async updateTemplate(id: string, payload: { name?: string; description?: string; category?: string; is_active?: boolean }): Promise<void> {
    try {
      const response = await this.client.put<ApiResponse<void>>(`/documents/templates/${id}`, payload)
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Update template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Delete a template
   */
  async deleteTemplate(id: string): Promise<void> {
    try {
      await this.client.delete(`/documents/templates/${id}`)
    } catch (error: any) {
      console.error('Delete template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Clone a template
   */
  async cloneTemplate(id: string, newName?: string): Promise<any> {
    try {
      const response = await this.client.post<ApiResponse<any>>(`/documents/templates/${id}/clone`, {
        new_name: newName
      })
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Clone template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get default template for a document type
   */
  async getDefaultTemplate(documentType: string): Promise<DocumentTemplate> {
    try {
      const response = await this.client.get<ApiResponse<DocumentTemplate>>(
        `/documents/templates/default/${documentType}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Get default template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Setup a template with multipart upload (Proposal C)
   * Creates or updates template, auto-publishes, optional branding
   */
  async setupTemplate(payload: SetupTemplatePayload): Promise<SetupTemplateResponse> {
    try {
      const formData = new FormData()
      formData.append('template', payload.template)
      formData.append('document_type', payload.document_type)
      formData.append('name', payload.name)
      if (payload.description) formData.append('description', payload.description)
      if (payload.category) formData.append('category', payload.category)
      if (payload.supported_languages) formData.append('supported_languages', payload.supported_languages)
      if (payload.branding) formData.append('branding', payload.branding)
      if (payload.set_default) formData.append('set_default', 'true')

      const response = await this.client.post<ApiResponse<SetupTemplateResponse>>(
        '/documents/setup',
        formData,
        { headers: { 'Content-Type': 'multipart/form-data' } }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Setup template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Rollback a template to a previous version
   */
  async rollbackTemplate(templateId: string, payload?: RollbackTemplatePayload): Promise<RollbackTemplateResponse> {
    try {
      const response = await this.client.post<ApiResponse<RollbackTemplateResponse>>(
        `/documents/templates/${templateId}/rollback`,
        payload || {}
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Rollback template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Set the active version of a template
   */
  async setActiveVersion(templateId: string, versionId: string): Promise<void> {
    await this.client.put(`/documents/templates/${templateId}/active-version`, {
      version_id: versionId
    })
  }

  /**
   * List versions of a template
   */
  async listTemplateVersions(templateId: string): Promise<TemplateVersion[]> {
    try {
      const response = await this.client.get<ApiResponse<{ versions: TemplateVersion[] }>>(
        `/documents/templates/${templateId}/versions`
      )
      const data = handleApiResponse(response)
      return data.versions || []
    } catch (error: any) {
      console.error('List template versions API call failed:', error.message)
      throw error
    }
  }

  /**
   * Create a new version of an existing template
   * POST /documents/templates/:id/versions
   */
  async createTemplateVersion(templateId: string, payload: CreateTemplateVersionPayload): Promise<CreateTemplateVersionResponse> {
    try {
      const response = await this.client.post<ApiResponse<CreateTemplateVersionResponse>>(
        `/documents/templates/${templateId}/versions`,
        payload
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Create template version API call failed:', error.message)
      throw error
    }
  }

  /**
   * Publish a template version (and set it as active)
   * POST /documents/templates/:id/versions/:versionId/publish
   */
  async publishVersion(templateId: string, versionId: string): Promise<void> {
    try {
      await this.client.post(`/documents/templates/${templateId}/versions/${versionId}/publish`)
    } catch (error: any) {
      console.error('Publish version API call failed:', error.message)
      throw error
    }
  }

  /**
   * Preview a template with sample data (returns HTML, no PDF generation)
   */
  async previewTemplate(templateId: string, payload: PreviewTemplatePayload): Promise<PreviewTemplateResponse> {
    try {
      const queryParams = payload.language ? `?language=${payload.language}` : ''
      const response = await this.client.post<ApiResponse<PreviewTemplateResponse>>(
        `/documents/templates/${templateId}/preview${queryParams}`,
        { data: payload.data }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Preview template API call failed:', error.message)
      throw error
    }
  }

  /**
   * Waits for a document still rendering (202) and returns it with its
   * download link. Throws DocumentStillPreparingError when the PDF takes
   * longer than the screen waits, DocumentRenderFailedError when it failed.
   */
  private async whenReady(result: GenerateDocumentResponse, options?: GenerateDocumentOptions): Promise<GenerateDocumentResponse> {
    if (result.status !== 'rendering') return result
    options?.onPreparing?.()
    await waitForDocumentReady(
      { documentId: result.document_id, documentNumber: result.document_number, revision: result.revision },
      options?.waitMs
    )
    const url = await documentDownloadUrl(result.document_id)
    return { ...result, status: 'ready', download_url: url }
  }

  /**
   * Render a document again from the data recorded with it, as a new revision.
   */
  async regenerateDocument(documentId: string, options?: GenerateDocumentOptions): Promise<GenerateDocumentResponse> {
    const response = await this.client.post<ApiResponse<GenerateDocumentResponse>>(`/documents/${documentId}/regenerate`)
    return this.whenReady(handleApiResponse(response), options)
  }

  /**
   * Generate a document (with optional entity-driven data assembly)
   */
  async generateDocument(payload: GenerateDocumentPayload, options?: GenerateDocumentOptions): Promise<GenerateDocumentResponse> {
    try {
      const response = await this.client.post<ApiResponse<GenerateDocumentResponse>>(
        '/documents/generate',
        payload
      )
      return await this.whenReady(handleApiResponse(response), options)
    } catch (error: any) {
      console.error('Generate document API call failed:', error.message)
      throw error
    }
  }
}

export const documentTemplatesApi = new DocumentTemplatesApiService()
