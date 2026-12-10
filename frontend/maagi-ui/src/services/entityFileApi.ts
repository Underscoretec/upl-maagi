import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'

// Entity types that can have documents associated with them
export type DocumentEntityType =
  | 'property'
  | 'unit'
  | 'owner'
  | 'renter'
  | 'lease'
  | 'engagement'
  | 'prospect'
  | 'maintenance_request'
  | 'invoice'
  | 'tax_account'
  | 'tax_declaration'
  | 'tax_notice'
  | 'tenant'
  | 'user'

// File categories matching the backend FileCategory domain values
export type FileCategory =
  | 'property_image'
  | 'property_document'
  | 'contract_document'
  | 'financial_document'
  | 'lease_document'
  | 'legal_document'
  | 'maintenance_photo'
  | 'tenant_document'
  | 'owner_document'
  | 'property_inspection'
  | 'marketing_material'
  | 'user_avatar'
  | 'user_document'
  | 'other'

// Possible lifecycle statuses a document can have.
// 'voided' is set by the backend when POST /api/v1/documents/:id/void is called.
export type EntityFileStatus = 'active' | 'voided' | 'superseded' | string

// File metadata returned by the API
export interface EntityFile {
  id: string
  file_name: string
  original_name: string
  content_type: string
  file_size: number
  file_category: FileCategory
  entity_type: string
  entity_id: string
  storage_provider: string
  is_public: boolean
  uploaded_by: string
  tenant_id: string
  created_at: string
  updated_at: string
  last_accessed_at?: string
  checksum?: string
  thumbnail_url?: string
  /** Lifecycle status of the document (e.g. 'voided'). Added in Document Naming Phase 6. */
  status?: EntityFileStatus
  entity_context?: {
    entity_type?: string
    entity_id?: string
    entity_code?: string
    property_name?: string
    person_name?: string
    person_type?: string
    lease_number?: string
    billing_month?: string
    /** Non-empty when this document has been superseded by another (e.g. "Replaced by INV-R-..."). */
    description?: string
  }
}

// Pre-signed URL response
export interface FileURLResponse {
  url: string
  expires_at?: string
}

/** Kinds of document the documents hub filters on. */
export type DocumentGroup = 'rent_notices' | 'invoices' | 'receipts' | 'statements' | 'other'

/** A page request for GET /files (the documents hub). */
export interface FileSearchParams {
  limit: number
  offset: number
  /** Search on the name and the person, property and lease (accent-insensitive). */
  q?: string
  /** One entity's files. */
  entityType?: DocumentEntityType
  entityId?: string
  /** Only the PDFs of these kinds of document ('other': every other file). */
  types?: DocumentGroup[]
  /** Every file that is not the PDF of one of these kinds of document. */
  excludeTypes?: DocumentGroup[]
  sort?: 'name' | 'date' | 'size'
  order?: 'asc' | 'desc'
}

/** One page of files and the total matching the search. */
export interface FilePage {
  files: EntityFile[]
  total: number
}

class EntityFileApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000,
    })
  }

  /**
   * Get all files associated with a specific entity
   */
  async getFilesByEntity(
    entityType: DocumentEntityType,
    entityId: string,
  ): Promise<EntityFile[]> {
    const response = await this.client.get<ApiResponse<{ files: EntityFile[] }>>(
      `/files/entity/${entityType}/${entityId}`,
    )
    const data = handleApiResponse(response)
    return data.files || []
  }

  /**
   * Get a pre-signed download URL for a file
   * @param fileId The file ID
   * @param expiryMinutes URL expiry time in minutes (default: 60)
   */
  async getDownloadUrl(fileId: string, expiryMinutes: number = 60): Promise<string> {
    const response = await this.client.get<ApiResponse<FileURLResponse>>(
      `/files/${fileId}/url`,
      { params: { expiry: expiryMinutes } },
    )
    const data = handleApiResponse(response)
    // An encrypted file is served by the API (decrypted), not by storage:
    // its URL then needs the session token.
    return buildAuthenticatedFileUrl(data.url)
  }

  /**
   * Get file metadata by ID
   */
  async getFileMetadata(fileId: string): Promise<EntityFile> {
    const response = await this.client.get<ApiResponse<EntityFile>>(`/files/${fileId}`)
    return handleApiResponse(response)
  }

  /**
   * One page of the agency's files, searched, filtered and sorted by the
   * server, with the total matching the search (the documents hub).
   */
  async searchFiles(search: FileSearchParams): Promise<FilePage> {
    const params = new URLSearchParams({ limit: String(search.limit), offset: String(search.offset) })
    if (search.q) params.set('q', search.q)
    if (search.entityType && search.entityId) {
      params.set('entity_type', search.entityType)
      params.set('entity_id', search.entityId)
    }
    for (const type of search.types ?? []) params.append('type', type)
    for (const type of search.excludeTypes ?? []) params.append('exclude_type', type)
    if (search.sort) params.set('sort', search.sort)
    if (search.order) params.set('order', search.order)
    const response = await this.client.get<ApiResponse<FilePage>>(`/files?${params.toString()}`)
    const page = handleApiResponse(response)
    return { files: page?.files ?? [], total: page?.total ?? 0 }
  }

  /**
   * Delete a file by ID
   */
  async deleteFile(fileId: string): Promise<void> {
    await this.client.delete(`/files/${fileId}`)
  }

  /**
   * Bulk delete files by IDs
   * Backend: DELETE /files/bulk
   */
  async bulkDeleteFiles(fileIds: string[]): Promise<{ deleted: number; failed: number; errors: string[] }> {
    const response = await this.client.delete<ApiResponse<{ deleted: number; failed: number; errors: string[] }>>(
      '/files/bulk',
      { data: { file_ids: fileIds } },
    )
    return handleApiResponse(response)
  }
}

export const entityFileApi = new EntityFileApiService()
