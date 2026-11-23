import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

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
    return data.url
  }

  /**
   * Get file metadata by ID
   */
  async getFileMetadata(fileId: string): Promise<EntityFile> {
    const response = await this.client.get<ApiResponse<EntityFile>>(`/files/${fileId}`)
    return handleApiResponse(response)
  }

  /**
   * List all files for the current tenant with pagination
   */
  async listAllFiles(limit: number = 50, offset: number = 0): Promise<EntityFile[]> {
    const response = await this.client.get<ApiResponse<EntityFile[]>>(
      '/files',
      { params: { limit, offset } },
    )
    return handleApiResponse(response)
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
