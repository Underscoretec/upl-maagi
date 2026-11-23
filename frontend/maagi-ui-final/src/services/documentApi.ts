import i18next from 'i18next'
import { apiClient } from './apiClient'
import { brandService } from './brandService'

import type { TemplateField } from '@/types/template'

export interface DocumentTemplate {
  id?: string
  template_id?: string
  name: string
  document_type:
    | 'invoice'
    | 'lease'
    | 'receipt'
    | 'notice'
    | 'letter'
    | 'statement'
    | 'contract'
    | 'report'
    | 'work_order'
    | 'inspection'
    | 'proposal_invoice'
    | string
  description?: string
  category?: string | null // Backend made this nullable
  html_template: string
  css_content?: string
  supported_languages?: string[]
  is_default?: boolean
  is_active?: boolean // Backend: true when template has a published version (use to hide Publish button)
  is_system_template?: boolean // Backend uncommented this field
  current_version_id?: string | null
  version_number?: number // Backend changed from current_version to version_number
  based_on_template_id?: string | null
  created_at?: string
  updated_at?: string
  created_by?: string
  updated_by?: string | null // Backend made this nullable
  fields?: TemplateField[] // Template fields for dynamic form generation
}

export interface TemplateVersion {
  id: string
  version_id?: string
  version_number: number
  html_template: string
  css_content?: string
  change_notes?: string
  is_published?: boolean
  created_at?: string
}

export interface GeneratedDocument {
  id: string
  document_id?: string
  number?: string
  document_number?: string
  document_type: string
  template_id?: string
  language?: string
  status?: string
  file_url?: string
  pdf_url?: string
  pdf_path?: string
  /** Presigned PDF download URL (from generate/get response); use when present and not expired */
  download_url?: string
  /** ISO timestamp when download_url expires */
  download_url_expires_at?: string
  html_content?: string
  /** Rendered HTML preview when returned by backend */
  html_preview?: string
  title?: string
  generated_at?: string
  created_at?: string
  updated_at?: string
  sent_at?: string | null
  archived_at?: string | null
  related_entity?: string
  generated_by?: string
  file_size?: number
  template_version?: number
  description?: string
}

export interface GenerateDocumentRequest {
  document_type: string
  language?: string
  template_id?: string // Optional per Postman collection
  title?: string // Required by backend - document title
  description?: string // Optional description
  related_entity?: string // Format: "renter:{id}" or "property:{id}" or "lease:{id}" or "invoice:{id}"
  data: Record<string, unknown>
}

/** Thrown when document generation fails because the template has no published version. */
export class TemplateNotPublishedError extends Error {
  readonly templateId?: string
  constructor (message: string, templateId?: string) {
    super(message)
    this.name = 'TemplateNotPublishedError'
    this.templateId = templateId
  }
}

const UUID_REGEX = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/i
function isNoPublishedVersionError (message: string, details: string): boolean {
  const combined = `${message} ${details}`.toLowerCase()
  return (
    combined.includes('no published version') ||
    combined.includes('published template version not found') ||
    combined.includes('does not have a published version')
  )
}
function extractTemplateIdFromError (message: string, details: string): string | undefined {
  const combined = `${message} ${details}`
  const match = combined.match(UUID_REGEX)
  return match ? match[0] : undefined
}

export interface CreateTemplateRequest {
  name: string
  document_type: string
  description?: string
  html_template: string
  css_content?: string
  supported_languages?: string[]
}

export interface UpdateTemplateRequest {
  name?: string
  description?: string
  is_default?: boolean
  version_number?: number // Required for optimistic locking
  updated_at?: string // Required for optimistic locking
}

export interface CreateTemplateVersionRequest {
  html_template: string
  css_content?: string
  change_notes?: string
}

export interface PreviewTemplateRequest {
  data: Record<string, any>
}

export interface DocumentListResponse {
  documents: GeneratedDocument[]
  total: number
  page: number
  limit: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
  // Legacy support
  Documents?: GeneratedDocument[]
  TotalCount?: number
  Limit?: number
  Offset?: number
}

export interface TemplateListResponse {
  templates: DocumentTemplate[]
  total: number
  page: number
  limit: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
  // Legacy support
  Templates?: DocumentTemplate[]
  TotalCount?: number
  Limit?: number
  Offset?: number
}

function normalizeDoc(doc: Record<string, unknown>): GeneratedDocument {
  return {
    id: (doc.id || doc.ID || doc.document_id || '') as string,
    document_id: (doc.document_id || doc.ID || doc.id || '') as string,
    document_number:
      (doc.document_number || doc.DocumentNumber || doc.number || doc.Number || '') as string,
    number: (doc.number || doc.Number || doc.document_number || doc.DocumentNumber || '') as string,
    document_type: (doc.document_type || doc.DocumentType || '') as string,
    template_id: (doc.template_id || doc.TemplateID || null) as string | undefined,
    template_version: (doc.template_version ?? doc.TemplateVersion ?? 1) as number,
    title: (doc.title || doc.Title || '') as string,
    description: (doc.description || doc.Description || '') as string,
    language: (doc.language || doc.Language || 'en') as string,
    html_content: (doc.html_content || doc.HTMLContent || '') as string,
    html_preview: (doc.html_preview || doc.HTMLPreview || doc.html_preview) as string | undefined,
    pdf_path: (doc.pdf_path || doc.PDFPath || '') as string,
    pdf_url: (doc.pdf_url || doc.PDFUrl || '') as string,
    file_url: (doc.file_url || doc.FileUrl || '') as string,
    download_url: (doc.download_url || doc.download_url) as string | undefined,
    download_url_expires_at: (doc.download_url_expires_at || doc.download_url_expires_at) as
      | string
      | undefined,
    file_size: (doc.file_size ?? doc.FileSize ?? 0) as number,
    status: (doc.status || doc.Status || 'generated') as string,
    generated_at: (doc.generated_at || doc.GeneratedAt || '') as string,
    sent_at: (doc.sent_at ?? doc.SentAt ?? null) as string | null,
    archived_at: (doc.archived_at ?? doc.ArchivedAt ?? null) as string | null,
    related_entity: (doc.related_entity || doc.RelatedEntity || '') as string,
    generated_by: (doc.generated_by || doc.GeneratedBy || '') as string,
    created_at: (doc.created_at || doc.CreatedAt || '') as string,
    updated_at: (doc.updated_at || doc.UpdatedAt || '') as string,
  }
}

class DocumentApiService {
  private client = apiClient

  private normalizeDocument(doc: Record<string, unknown>): GeneratedDocument {
    return normalizeDoc(doc)
  }

  // Templates
  async createTemplate(data: CreateTemplateRequest): Promise<DocumentTemplate> {
    try {
      const response = await this.client.post('/documents/templates', data)

      // Handle new API response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      const data = error?.response?.data
      const message = data?.message ?? 'Failed to create template'
      const details = (data?.details ?? '') as string
      const combined = `${message} ${details}`.toLowerCase()
      const isTransactionError =
        combined.includes('transaction has already been committed') ||
        combined.includes('already been committed or rolled back')
      const isDuplicateName =
        combined.includes('duplicate key') ||
        combined.includes('unique constraint') ||
        combined.includes('templates_tenant_id_name_key')

      console.error('documentApi.createTemplate error:', { message, details, status: error?.response?.status })
      if (isTransactionError) {
        throw new Error(
          'Template could not be saved due to a temporary server issue. Please try again in a moment.'
        )
      }
      if (isDuplicateName) {
        throw new Error(
          'A template with that name already exists. Please choose a different name.'
        )
      }
      throw new Error(message)
    }
  }

  async listTemplates(documentType?: string): Promise<TemplateListResponse> {
    try {
      const params = documentType ? { document_type: documentType } : {}
      const response = await this.client.get('/documents/templates', { params })
      // Handle new API response structure: { success, message, data: { templates, total, page, ... } }
      const responseData = response.data?.data || response.data
      return {
        templates: responseData.items || responseData.templates || responseData.Templates || [],
        total: responseData.total || responseData.TotalCount || 0,
        page: responseData.page || 1,
        limit: responseData.limit || responseData.Limit || 20,
        total_pages:
          responseData.total_pages ||
          Math.ceil(
            (responseData.total || responseData.TotalCount || 0) /
              (responseData.limit || responseData.Limit || 20),
          ),
        has_next: responseData.has_next || false,
        has_previous: responseData.has_previous || false,
        // Legacy support
        Templates: responseData.items || responseData.Templates || responseData.templates || [],
        TotalCount: responseData.TotalCount || responseData.total || 0,
        Limit: responseData.Limit || responseData.limit || 20,
        Offset: responseData.Offset || responseData.offset || 0,
      }
    } catch (error: any) {
      console.error('Failed to list templates:', error)
      throw new Error(error?.response?.data?.message || 'Failed to list templates')
    }
  }

  async getTemplate(templateId: string): Promise<DocumentTemplate> {
    try {
      const response = await this.client.get(`/documents/templates/${templateId}`)
      // Handle new API response structure: { success, message, data: { fields: [...], template: {...} } }
      const responseData = response.data?.data || response.data

      // If response has nested structure with 'template' and 'fields' keys
      if (responseData && responseData.template && responseData.fields) {
        // Merge fields into template object
        return {
          ...responseData.template,
          fields: responseData.fields,
        }
      }

      // Otherwise return as-is (direct template object)
      return responseData
    } catch (error: any) {
      console.error('Failed to get template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get template')
    }
  }

  async updateTemplate(templateId: string, data: UpdateTemplateRequest): Promise<DocumentTemplate> {
    try {
      const response = await this.client.put(`/documents/templates/${templateId}`, data)
      // Handle new API response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      console.error('Failed to update template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to update template')
    }
  }

  async deleteTemplate(templateId: string): Promise<void> {
    try {
      await this.client.delete(`/documents/templates/${templateId}`)
    } catch (error: any) {
      console.error('Failed to delete template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to delete template')
    }
  }

  async cloneTemplate(templateId: string, newName: string): Promise<DocumentTemplate> {
    try {
      const response = await this.client.post(`/documents/templates/${templateId}/clone`, {
        new_name: newName,
      })
      // Handle new API response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      console.error('Failed to clone template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to clone template')
    }
  }

  async createTemplateVersion(
    templateId: string,
    data: CreateTemplateVersionRequest,
  ): Promise<TemplateVersion> {
    try {
      const response = await this.client.post(`/documents/templates/${templateId}/versions`, data)
      // Handle new API response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      console.error('Failed to create template version:', error)
      throw new Error(error?.response?.data?.message || 'Failed to create template version')
    }
  }

  async listTemplateVersions(templateId: string): Promise<TemplateVersion[]> {
    try {
      const response = await this.client.get(`/documents/templates/${templateId}/versions`)
      // Handle new API response structure: { success, message, data: { versions: [...] } }
      const responseData = response.data?.data || response.data
      return responseData?.versions || responseData || []
    } catch (error: any) {
      console.error('Failed to list template versions:', error)
      throw new Error(error?.response?.data?.message || 'Failed to list template versions')
    }
  }

  async getTemplateVersion(templateId: string, versionId: string): Promise<TemplateVersion> {
    try {
      const response = await this.client.get(
        `/documents/templates/${templateId}/versions/${versionId}`,
      )
      // Handle new API response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      console.error('Failed to get template version:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get template version')
    }
  }

  async publishTemplateVersion(templateId: string, versionId: string): Promise<void> {
    try {
      await this.client.post(`/documents/templates/${templateId}/versions/${versionId}/publish`)
    } catch (error: any) {
      console.error('Failed to publish template version:', error)
      throw new Error(error?.response?.data?.message || 'Failed to publish template version')
    }
  }

  async previewTemplate(
    templateId: string,
    data: PreviewTemplateRequest,
    language: string = 'en',
  ): Promise<{ html: string; pdf_url?: string }> {
    try {
      // Inject company/document branding so backend templates can use {{data.brand.*}}
      const brandSettings = await brandService.getMergedBrandSettings()
      // Build brand object with both camelCase and snake_case keys for HBS template compatibility
      const brandObject = {
        // camelCase (for templates using {{data.brand.companyName}})
        primaryColor: brandSettings.primaryColor,
        secondaryColor: brandSettings.secondaryColor,
        accentColor: brandSettings.accentColor,
        textColor: brandSettings.textColor,
        backgroundColor: brandSettings.backgroundColor,
        logoUrl: brandSettings.logoUrl,
        logoBase64: brandSettings.logoBase64,
        logoWidth: brandSettings.logoWidth,
        logoHeight: brandSettings.logoHeight,
        stampUrl: brandSettings.stampUrl,
        stampBase64: brandSettings.stampBase64,
        stampWidth: brandSettings.stampWidth,
        stampHeight: brandSettings.stampHeight,
        fontFamily: brandSettings.fontFamily,
        headingFont: brandSettings.headingFont,
        primaryFont: brandSettings.primaryFont,
        fontSize: brandSettings.fontSize,
        pageSize: brandSettings.pageSize,
        footerText: brandSettings.footerText,
        companyName: brandSettings.companyName,
        email: brandSettings.email,
        phone: brandSettings.phone,
        companyWebsite: brandSettings.companyWebsite,
        companyAddress: brandSettings.companyAddress,
        taxId: brandSettings.taxId,
        // snake_case aliases (for templates using {{data.brand.company_name}} or {{branding.company_name}})
        primary_color: brandSettings.primaryColor,
        secondary_color: brandSettings.secondaryColor,
        accent_color: brandSettings.accentColor,
        text_color: brandSettings.textColor,
        background_color: brandSettings.backgroundColor,
        logo_url: brandSettings.logoUrl,
        logo_base64: brandSettings.logoBase64,
        logo_width: brandSettings.logoWidth,
        logo_height: brandSettings.logoHeight,
        stamp_url: brandSettings.stampUrl,
        stamp_base64: brandSettings.stampBase64,
        stamp_width: brandSettings.stampWidth,
        stamp_height: brandSettings.stampHeight,
        font_family: brandSettings.fontFamily,
        heading_font: brandSettings.headingFont,
        primary_font: brandSettings.primaryFont,
        font_size: brandSettings.fontSize,
        page_size: brandSettings.pageSize,
        footer_text: brandSettings.footerText,
        company_name: brandSettings.companyName,
        company_website: brandSettings.companyWebsite,
        company_address: brandSettings.companyAddress,
        tax_id: brandSettings.taxId,
      }
      const payload = {
        ...data,
        data: {
          ...data.data,
          brand: brandObject,
          branding: brandObject,
        },
        // Top-level branding: allows backend to override its own branding context
        // so HBS templates using {{branding.company_name}} get the correct tenant name
        branding: brandObject,
        custom_branding: brandObject,
      }
      const response = await this.client.post(
        `/documents/templates/${templateId}/preview?language=${language}`,
        payload,
      )
      // Handle new API response structure: { success, message, data: { html_preview, template, version } }
      const responseData = response.data?.data || response.data

      // Backend returns html_preview (snake_case); support other shapes for compatibility
      const html =
        responseData.html_preview ??
        responseData.HTMLPreview ??
        responseData.html ??
        responseData.HTML ??
        ''
      return {
        html,
        pdf_url: responseData.pdf_url || responseData.PDFUrl || responseData.pdfUrl,
      }
    } catch (error: any) {
      console.error('Failed to preview template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to preview template')
    }
  }

  async getDefaultTemplate(documentType: string): Promise<DocumentTemplate | null> {
    try {
      const response = await this.client.get(`/documents/templates/default/${documentType}`)
      const data = response.data?.data || response.data
      return data?.template || data || null
    } catch (error: any) {
      if (error?.response?.status === 404) return null
      console.error('Failed to get default template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get default template')
    }
  }

  /**
   * Get the default template for a document type plus fields derived from the template HTML.
   * Use this to drive the generation form and know which data the template expects.
   */
  async getDefaultTemplateWithFields(documentType: string): Promise<{
    template: DocumentTemplate | null
    fields: TemplateField[]
  }> {
    try {
      const response = await this.client.get(`/documents/templates/default/${documentType}`)
      const data = response.data?.data || response.data
      const template = data?.template || data || null
      const rawFields = data?.fields || []
      const fields: TemplateField[] = Array.isArray(rawFields)
        ? rawFields.map((f: { name?: string; type?: string; group?: string; label?: string; props?: string[]; itemProps?: string[] }) => ({
            name: f.name ?? '',
            type: (f.type as TemplateField['type']) ?? 'string',
            group: f.group,
            label: f.label ?? f.name ?? '',
            props: f.props,
            itemProps: f.itemProps,
          }))
        : []
      return { template, fields }
    } catch (error: any) {
      if (error?.response?.status === 404) return { template: null, fields: [] }
      console.error('Failed to get default template with fields:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get default template')
    }
  }

  async setDefaultTemplate(templateId: string): Promise<void> {
    try {
      await this.client.post(`/documents/templates/${templateId}/set-default`)
    } catch (error: any) {
      console.error('Failed to set default template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to set default template')
    }
  }

  /**
   * Setup a template from an .hbs file (multipart).
   * Replaces create → publish → set-default flow. Response: template_id, version_id, version_number.
   */
  async setupTemplate(formData: FormData): Promise<{
    template_id: string
    version_id: string
    version_number: number
  }> {
    try {
      const response = await this.client.post('/documents/setup', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      const data = response.data?.data || response.data
      return {
        template_id: data.template_id ?? '',
        version_id: data.version_id ?? '',
        version_number: data.version_number ?? 1,
      }
    } catch (error: any) {
      console.error('Failed to setup template:', error)
      throw new Error(error?.response?.data?.message || 'Failed to setup template')
    }
  }

  // Documents
  async generateDocument(data: GenerateDocumentRequest): Promise<GeneratedDocument> {
    try {
      // Fetch merged brand settings
      const brandSettings = await brandService.getMergedBrandSettings()

      // Build payload according to backend structure
      // Backend requires: document_type, language, data, title
      // Backend optional: template_id, description, related_entity, custom_branding
      // Build brand object with both camelCase and snake_case keys for HBS template compatibility
      const brandObject: Record<string, unknown> = {
        // camelCase (for templates using {{data.brand.companyName}})
        primaryColor: brandSettings.primaryColor,
        secondaryColor: brandSettings.secondaryColor,
        accentColor: brandSettings.accentColor,
        textColor: brandSettings.textColor,
        backgroundColor: brandSettings.backgroundColor,
        logoUrl: brandSettings.logoUrl,
        logoBase64: brandSettings.logoBase64,
        logoWidth: brandSettings.logoWidth,
        logoHeight: brandSettings.logoHeight,
        stampUrl: brandSettings.stampUrl,
        stampBase64: brandSettings.stampBase64,
        stampWidth: brandSettings.stampWidth,
        stampHeight: brandSettings.stampHeight,
        fontFamily: brandSettings.fontFamily,
        headingFont: brandSettings.headingFont,
        primaryFont: brandSettings.primaryFont,
        fontSize: brandSettings.fontSize,
        pageSize: brandSettings.pageSize,
        footerText: brandSettings.footerText,
        companyName: brandSettings.companyName,
        email: brandSettings.email,
        phone: brandSettings.phone,
        companyWebsite: brandSettings.companyWebsite,
        companyAddress: brandSettings.companyAddress,
        taxId: brandSettings.taxId,
        // snake_case aliases (for templates using {{data.brand.company_name}} or {{branding.company_name}})
        primary_color: brandSettings.primaryColor,
        secondary_color: brandSettings.secondaryColor,
        accent_color: brandSettings.accentColor,
        text_color: brandSettings.textColor,
        background_color: brandSettings.backgroundColor,
        logo_url: brandSettings.logoUrl,
        logo_base64: brandSettings.logoBase64,
        logo_width: brandSettings.logoWidth,
        logo_height: brandSettings.logoHeight,
        stamp_url: brandSettings.stampUrl,
        stamp_base64: brandSettings.stampBase64,
        stamp_width: brandSettings.stampWidth,
        stamp_height: brandSettings.stampHeight,
        font_family: brandSettings.fontFamily,
        heading_font: brandSettings.headingFont,
        primary_font: brandSettings.primaryFont,
        font_size: brandSettings.fontSize,
        page_size: brandSettings.pageSize,
        footer_text: brandSettings.footerText,
        company_name: brandSettings.companyName,
        company_website: brandSettings.companyWebsite,
        company_address: brandSettings.companyAddress,
        tax_id: brandSettings.taxId,
      }
      const payload: any = {
        document_type: data.document_type,
        language: data.language || 'en',
        data: {
          ...data.data,
          // Inject brand settings so templates can use {{data.brand.*}} or {{data.branding.*}}
          brand: brandObject,
          branding: brandObject,
        },
        // Top-level branding: allows backend to use this to override its own branding context
        // so HBS templates using {{branding.company_name}} get the correct tenant name
        branding: brandObject,
        custom_branding: brandObject,
        // Generate title from document_type if not provided
        // Uses i18next so the saved title is localized (e.g. "Relevé Financier" in FR, "Financial Statement" in EN).
        title:
          data.title ||
          (() => {
            const typeLabel = i18next.t(
              `documents.types.${data.document_type}`,
              data.document_type.charAt(0).toUpperCase() + data.document_type.slice(1),
            )
            return i18next.t('documents.titlePattern', '{{type}} Document', { type: typeLabel })
          })(),
      }
      if (data.template_id) {
        payload.template_id = data.template_id
      }
      if (data.description) {
        payload.description = data.description
      }
      // Include related_entity if provided (e.g., "renter:{id}", "property:{id}", "lease:{id}", "invoice:{id}")
      if (data.related_entity) {
        payload.related_entity = data.related_entity
      }
      const response = await this.client.post('/documents/generate', payload)
      // Handle new API response structure: { success, message, data: { ... } }
      const doc = response.data?.data || response.data

      // Normalize document data (handle both uppercase and lowercase field names)
      return this.normalizeDocument(doc)
    } catch (error: unknown) {
      console.error('Failed to generate document:', error)
      const err = error as { response?: { data?: { message?: string; details?: string } } }
      const message = err?.response?.data?.message || 'Failed to generate document'
      const details = err?.response?.data?.details || ''
      if (isNoPublishedVersionError(message, details)) {
        const templateId = extractTemplateIdFromError(message, details)
        throw new TemplateNotPublishedError(
          details || message,
          templateId
        )
      }
      throw new Error(message)
    }
  }

  async listDocuments(params?: {
    document_type?: string
    status?: string
    date_from?: string
    date_to?: string
    related_entity?: string
    search?: string
    limit?: number
    offset?: number
    sort_by?: string
    sort_order?: string
  }): Promise<DocumentListResponse> {
    try {
      const response = await this.client.get('/documents', { params })
      // Handle new API response structure: { success, message, data: { documents, total, page, ... } }
      const responseData = response.data?.data || response.data
      return {
        documents: responseData.items || responseData.documents || responseData.Documents || [],
        total: responseData.total || responseData.TotalCount || 0,
        page: responseData.page || 1,
        limit: responseData.limit || responseData.Limit || 20,
        total_pages:
          responseData.total_pages ||
          Math.ceil(
            (responseData.total || responseData.TotalCount || 0) /
              (responseData.limit || responseData.Limit || 20),
          ),
        has_next: responseData.has_next || false,
        has_previous: responseData.has_previous || false,
        // Legacy support
        Documents: responseData.items || responseData.Documents || responseData.documents || [],
        TotalCount: responseData.TotalCount || responseData.total || 0,
        Limit: responseData.Limit || responseData.limit || 20,
        Offset: responseData.Offset || responseData.offset || 0,
      }
    } catch (error: any) {
      console.error('Failed to list documents:', error)
      throw new Error(error?.response?.data?.message || 'Failed to list documents')
    }
  }

  async getDocument(documentId: string): Promise<GeneratedDocument> {
    try {
      const response = await this.client.get(`/documents/${documentId}`)
      const doc = response.data?.data || response.data
      return this.normalizeDocument(doc)
    } catch (error: any) {
      console.error('Failed to get document:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get document')
    }
  }

  async getDocumentByNumber(documentNumber: string): Promise<GeneratedDocument> {
    try {
      const response = await this.client.get(`/documents/by-number/${documentNumber}`)
      const doc = response.data?.data || response.data
      return this.normalizeDocument(doc)
    } catch (error: any) {
      console.error('Failed to get document by number:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get document by number')
    }
  }

  async getDocumentPresignedURL(documentId: string, expiresIn?: number): Promise<string> {
    try {
      const expires = expiresIn || 3600 // Default 1 hour
      const response = await this.client.get(`/documents/${documentId}/presigned`, {
        params: { expires },
      })
      const responseData = response.data?.data || response.data
      return responseData.url || responseData.URL || ''
    } catch (error: any) {
      console.error('Failed to get presigned URL:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get presigned URL')
    }
  }

  /**
   * Get a URL suitable for downloading the document PDF.
   * Uses document.download_url when present and not expired; otherwise fetches a presigned URL.
   */
  async getDocumentDownloadUrl(
    documentId: string,
    document?: GeneratedDocument | null,
  ): Promise<string> {
    if (document?.download_url) {
      const expiresAt = document.download_url_expires_at
      if (!expiresAt || new Date(expiresAt) > new Date()) {
        return document.download_url
      }
    }
    return this.getDocumentPresignedURL(documentId)
  }

  /**
   * Trigger a real file download for the document.
   *
   * Uses the same-origin `/documents/:id/download` endpoint (axios → blob)
   * instead of the document's presigned S3 URL — the S3 bucket CORS-blocks
   * cross-origin reads from `app2.maagi.ethoscloud.com`, so the prior
   * `fetch(presignedUrl)` flow always failed with `TypeError: Failed to
   * fetch`. The same-origin path also keeps the auth header attached and
   * the response transparent to dev-tools.
   *
   * Falls back to opening the presigned URL in a new tab when the
   * same-origin endpoint isn't reachable (e.g. older backends without the
   * download route).
   */
  async downloadDocument(
    documentId: string,
    options?: { document?: GeneratedDocument | null; filename?: string },
  ): Promise<void> {
    const doc = options?.document
    const filename =
      options?.filename ||
      (doc?.document_number ? `${doc.document_number}.pdf` : `${documentId}.pdf`)

    // Same-origin download via the API client. Bypasses S3 CORS and keeps
    // the request authenticated through the existing axios interceptors.
    try {
      const response = await this.client.get<Blob>(
        `/documents/${documentId}/download`,
        { responseType: 'blob' },
      )
      const blob = response.data
      const objectUrl = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = objectUrl
      a.download = filename
      a.style.display = 'none'
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      // Revoke later so the browser has time to start the save dialog.
      setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
      return
    } catch (error) {
      console.warn('Same-origin download failed, falling back to presigned URL:', error)
    }

    // Fallback: open the presigned URL in a new tab — won't trigger a Save
    // dialog but the user can right-click → Save As. Used only when the
    // same-origin path isn't available.
    try {
      const url = await this.getDocumentDownloadUrl(documentId, doc)
      if (url) {
        window.open(url, '_blank', 'noopener')
        return
      }
      throw new Error('No download URL available for this document')
    } catch (error: any) {
      console.error('Failed to download document:', error)
      throw new Error(error?.message || 'Failed to download document')
    }
  }

  async regenerateDocument(documentId: string): Promise<GeneratedDocument> {
    try {
      const response = await this.client.post(`/documents/${documentId}/regenerate`)
      const doc = response.data?.data || response.data
      return this.normalizeDocument(doc)
    } catch (error: unknown) {
      console.error('Failed to regenerate document:', error)
      const err = error as { response?: { data?: { message?: string; details?: string } } }
      const message = err?.response?.data?.message || 'Failed to regenerate document'
      const details = err?.response?.data?.details || ''
      if (isNoPublishedVersionError(message, details)) {
        const templateId = extractTemplateIdFromError(message, details)
        throw new TemplateNotPublishedError(
          details || message,
          templateId
        )
      }
      throw new Error(message)
    }
  }

  async sendDocument(documentId: string, recipient: string): Promise<void> {
    try {
      // Backend requires a request body with recipient field (non-empty)
      if (!recipient || !recipient.trim()) {
        throw new Error('Recipient email is required')
      }
      await this.client.post(`/documents/${documentId}/send`, {
        recipient: recipient.trim(),
      })
    } catch (error: any) {
      console.error('Failed to send document:', error)
      throw new Error(error?.response?.data?.message || error?.message || 'Failed to send document')
    }
  }

  async archiveDocument(documentId: string): Promise<void> {
    try {
      await this.client.post(`/documents/${documentId}/archive`)
    } catch (error: any) {
      console.error('Failed to archive document:', error)
      throw new Error(error?.response?.data?.message || 'Failed to archive document')
    }
  }
}

export const documentApi = new DocumentApiService()
