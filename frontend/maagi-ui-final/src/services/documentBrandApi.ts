import { apiClient } from './apiClient'
import type { DocumentBrandSettings } from '@/types/documentBrand'

class DocumentBrandApiService {
  private client = apiClient

  /**
   * Get document brand settings
   * Uses: GET /api/v1/documents/brand-settings
   */
  async getDocumentBrandSettings(): Promise<DocumentBrandSettings> {
    try {
      const response = await this.client.get('/documents/brand-settings')
      // Handle response structure: { success, message, data: { ... } }
      return response.data?.data || response.data
    } catch (error: any) {
      // If 404, it means no settings are set yet, return empty object
      if (error?.response?.status === 404) {
        return {}
      }
      console.error('Failed to get document brand settings:', error)
      throw new Error(error?.response?.data?.message || 'Failed to get document brand settings')
    }
  }

  /**
   * Update document brand settings
   * Uses: PUT /api/v1/documents/brand-settings
   */
  async updateDocumentBrandSettings(
    settings: DocumentBrandSettings,
  ): Promise<DocumentBrandSettings> {
    try {
      // Send all settings to Brand Settings endpoint
      // Endpoint: PUT /api/v1/documents/brand-settings
      // Per Postman collection, accepts: primary_color, secondary_color, accent_color, text_color,
      // background_color, logo_url, logo_width, logo_height, font_family, heading_font, footer_text
      const response = await this.client.put('/documents/brand-settings', settings)
      return response.data?.data || response.data
    } catch (error: any) {
      console.error('Failed to update document brand settings:', error)
      throw new Error(error?.response?.data?.message || 'Failed to update document brand settings')
    }
  }

  /**
   * Reset document brand settings to defaults
   * Uses: POST /api/v1/documents/brand-settings/reset
   */
  async resetDocumentBrandSettings(): Promise<void> {
    try {
      await this.client.post('/documents/brand-settings/reset')
    } catch (error: any) {
      console.error('Failed to reset document brand settings:', error)
      throw new Error(error?.response?.data?.message || 'Failed to reset document brand settings')
    }
  }
}

export const documentBrandApi = new DocumentBrandApiService()
