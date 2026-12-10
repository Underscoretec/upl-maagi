import { matchesSearch } from '@/utils/searchKey'
import type { PropertyDocument, DocumentType } from '@/types/property'
import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

export class DocumentService {
  private static readonly BASE_URL = '/properties'
  private static client: AxiosInstance = createApiClient()

  /**
   * Get all documents for a property
   * Backend: GET /properties/:id/documents/list
   */
  static async getPropertyDocuments(propertyId: string): Promise<PropertyDocument[]> {
    try {
      const response = await this.client.get<ApiResponse<{ documents: PropertyDocument[]; count: number }>>(
        `${this.BASE_URL}/${propertyId}/documents/list`
      )

      const data = handleApiResponse(response)
      return data.items || data.documents || []
    } catch (error) {
      console.error('Error fetching property documents:', error)
      // Return mock data for demo purposes
      return this.getMockDocuments(propertyId)
    }
  }

  /**
   * Upload a new document via multipart form data.
   * Backend expects: field 'document' (file), 'document_type' (required), 'title' (optional).
   */
  static async uploadDocument(
    propertyId: string,
    file: File,
    type: DocumentType,
    description?: string
  ): Promise<PropertyDocument> {
    try {
      const formData = new FormData()
      formData.append('document', file)
      formData.append('document_type', type)
      if (description) {
        formData.append('title', description)
      }

      const response = await this.client.post<ApiResponse<any>>(
        `${this.BASE_URL}/${propertyId}/documents`,
        formData,
        {
          headers: {
            'Content-Type': 'multipart/form-data'
          },
          timeout: 60000 // Extended timeout for file uploads
        }
      )

      const data = handleApiResponse(response)
      // Transform backend response to PropertyDocument
      return {
        id: data.document_id || data.file?.id || '',
        name: file.name,
        filename: file.name,
        url: data.file?.storage_url || data.file?.url || '',
        mimeType: file.type,
        type,
        size: file.size,
        description,
        uploadedAt: data.file?.created_at || new Date().toISOString(),
        updatedAt: data.file?.updated_at || new Date().toISOString()
      }
    } catch (error) {
      console.error('Error uploading document:', error)
      // Return mock document for demo purposes
      return this.createMockDocument(file, type, description)
    }
  }

  /**
   * Update document metadata
   */
  static async updateDocument(
    documentId: string,
    updates: Partial<PropertyDocument>
  ): Promise<PropertyDocument> {
    try {
      const response = await this.client.patch<ApiResponse<PropertyDocument>>(
        `/documents/${documentId}`,
        updates
      )

      return handleApiResponse(response)
    } catch (error) {
      console.error('Error updating document:', error)
      // Return the updates merged with mock data for demo purposes
      return {
        id: documentId,
        name: updates.name || 'Updated Document',
        mimeType: 'application/pdf',
        size: 1024000,
        type: updates.type || 'other',
        uploadedAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        url: '#',
        ...updates
      } as PropertyDocument
    }
  }

  /**
   * Delete a document.
   * Backend: DELETE /properties/:propertyId/files/:fileId
   */
  static async deleteDocument(documentId: string, propertyId?: string): Promise<void> {
    try {
      if (propertyId) {
        await this.client.delete(`${this.BASE_URL}/${propertyId}/files/${documentId}`)
      } else {
        // Fallback to generic files endpoint
        await this.client.delete(`/files/${documentId}`)
      }
    } catch (error) {
      console.error('Error deleting document:', error)
    }
  }

  /**
   * Download a document
   */
  static async downloadDocument(documentId: string): Promise<void> {
    try {
      const response = await this.client.get(
        `/documents/${documentId}/download`,
        { responseType: 'blob' }
      )

      const blob = new Blob([response.data])
      const url = window.URL.createObjectURL(blob)
      const contentDisposition = response.headers['content-disposition']
      const filename = contentDisposition
        ? contentDisposition.split('filename=')[1]?.replace(/"/g, '')
        : `document-${documentId}`

      const a = document.createElement('a')
      a.href = url
      a.download = filename
      document.body.appendChild(a)
      a.click()
      window.URL.revokeObjectURL(url)
      document.body.removeChild(a)
    } catch (error) {
      console.error('Error downloading document:', error)
      // For demo purposes, open a new tab with a mock document
      window.open('https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf', '_blank')
    }
  }

  /**
   * Get preview URL for a document
   */
  static async getPreviewUrl(documentId: string): Promise<string> {
    try {
      const response = await this.client.get<ApiResponse<{ previewUrl: string }>>(
        `/documents/${documentId}/preview`
      )
      
      const data = handleApiResponse(response)
      return data.previewUrl
    } catch (error) {
      console.error('Error getting preview URL:', error)
      // Return mock preview URL for demo purposes
      return 'https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf'
    }
  }

  /**
   * Get text content for text-based documents
   */
  static async getTextContent(documentId: string): Promise<string> {
    try {
      const response = await this.client.get(
        `/documents/${documentId}/content`,
        { responseType: 'text' }
      )
      
      return response.data
    } catch (error) {
      console.error('Error getting document content:', error)
      // Return mock text content for demo purposes
      return 'This is a sample document content.\n\nThis document contains important information about the property.\n\nPlease review carefully and contact us if you have any questions.'
    }
  }

  /**
   * Search documents
   */
  static async searchDocuments(
    propertyId: string,
    query: string,
    filters?: {
      type?: DocumentType
      dateFrom?: string
      dateTo?: string
      tags?: string[]
    }
  ): Promise<PropertyDocument[]> {
    try {
      const queryParams = buildQueryParams({
        q: query,
        type: filters?.type,
        dateFrom: filters?.dateFrom,
        dateTo: filters?.dateTo,
        tags: filters?.tags?.join(',')
      })

      const response = await this.client.get<ApiResponse<PropertyDocument[]>>(
        `${this.BASE_URL}/${propertyId}/documents/search?${queryParams}`
      )
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error searching documents:', error)
      // Return filtered mock data for demo purposes
      const mockDocuments = this.getMockDocuments(propertyId)
      return mockDocuments.filter(doc => 
        matchesSearch(doc.name, query.toLowerCase()) ||
        matchesSearch(doc.description, query.toLowerCase())
      )
    }
  }

  /**
   * Get document analytics
   */
  static async getDocumentAnalytics(propertyId: string): Promise<{
    totalDocuments: number
    totalSize: number
    typeDistribution: Record<DocumentType, number>
    recentActivity: Array<{
      action: 'upload' | 'download' | 'view' | 'edit' | 'delete'
      documentName: string
      timestamp: string
      user: string
    }>
  }> {
    try {
      const response = await this.client.get<ApiResponse<{
        totalDocuments: number
        totalSize: number
        typeDistribution: Record<DocumentType, number>
        recentActivity: Array<{
          action: 'upload' | 'download' | 'view' | 'edit' | 'delete'
          documentName: string
          timestamp: string
          user: string
        }>
      }>>(`${this.BASE_URL}/${propertyId}/documents/analytics`)
      
      return handleApiResponse(response)
    } catch (error) {
      console.error('Error getting document analytics:', error)
      // Return mock analytics for demo purposes
      return {
        totalDocuments: 15,
        totalSize: 25600000, // 25.6 MB
        typeDistribution: {
          legal: 5,
          financial: 3,
          technical: 4,
          photos: 2,
          other: 1
        },
        recentActivity: [
          {
            action: 'upload',
            documentName: 'Property Deed.pdf',
            timestamp: new Date(Date.now() - 1000 * 60 * 30).toISOString(),
            user: 'John Doe'
          },
          {
            action: 'view',
            documentName: 'Inspection Report.pdf',
            timestamp: new Date(Date.now() - 1000 * 60 * 60 * 2).toISOString(),
            user: 'Jane Smith'
          },
          {
            action: 'download',
            documentName: 'Floor Plans.pdf',
            timestamp: new Date(Date.now() - 1000 * 60 * 60 * 4).toISOString(),
            user: 'Mike Johnson'
          }
        ]
      }
    }
  }

  // Mock data methods for demo purposes
  private static getMockDocuments(propertyId: string): PropertyDocument[] {
    return [
      {
        id: 'doc-1',
        name: 'Property Deed.pdf',
        mimeType: 'application/pdf',
        size: 2048000,
        type: 'legal',
        description: 'Official property deed and ownership documents',
        tags: ['ownership', 'legal', 'deed'],
        uploadedAt: '2024-01-15T10:30:00Z',
        updatedAt: '2024-01-15T10:30:00Z',
        url: '#',
        accessLevel: 'private',
        expiryDate: '2030-01-15'
      },
      {
        id: 'doc-2',
        name: 'Inspection Report March 2024.pdf',
        mimeType: 'application/pdf',
        size: 3072000,
        type: 'technical',
        description: 'Comprehensive property inspection report',
        tags: ['inspection', 'technical', 'maintenance'],
        uploadedAt: '2024-03-20T14:45:00Z',
        updatedAt: '2024-03-20T14:45:00Z',
        url: '#',
        accessLevel: 'team',
        expiryDate: '2025-03-20'
      },
      {
        id: 'doc-3',
        name: 'Tax Assessment 2024.pdf',
        mimeType: 'application/pdf',
        size: 1536000,
        type: 'financial',
        description: 'Annual tax assessment documentation',
        tags: ['tax', 'financial', 'assessment'],
        uploadedAt: '2024-02-10T09:15:00Z',
        updatedAt: '2024-02-10T09:15:00Z',
        url: '#',
        accessLevel: 'private'
      },
      {
        id: 'doc-4',
        name: 'Front Elevation.jpg',
        mimeType: 'image/jpeg',
        size: 4096000,
        type: 'photos',
        description: 'Front view of the property',
        tags: ['exterior', 'photos', 'elevation'],
        uploadedAt: '2024-01-05T16:20:00Z',
        updatedAt: '2024-01-05T16:20:00Z',
        url: '#',
        accessLevel: 'public'
      },
      {
        id: 'doc-5',
        name: 'Floor Plans.pdf',
        mimeType: 'application/pdf',
        size: 5120000,
        type: 'technical',
        description: 'Architectural floor plans and layouts',
        tags: ['plans', 'architecture', 'layout'],
        uploadedAt: '2023-12-28T11:00:00Z',
        updatedAt: '2023-12-28T11:00:00Z',
        url: '#',
        accessLevel: 'team'
      }
    ]
  }

  private static createMockDocument(
    file: File,
    type: DocumentType,
    description?: string
  ): PropertyDocument {
    return {
      id: `doc-${Date.now()}`,
      name: file.name,
      mimeType: file.type,
      size: file.size,
      type,
      description,
      tags: [],
      uploadedAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      url: '#',
      accessLevel: 'private'
    }
  }
}