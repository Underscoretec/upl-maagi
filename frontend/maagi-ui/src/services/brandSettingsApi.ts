import { createApiClient, handleApiResponse, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

// Brand Settings Types (matches backend domain.BrandSettings JSON tags)
export interface BrandSettings {
  tenant_id: string

  // Company information
  company_name?: string
  company_tagline?: string
  company_email?: string
  company_phone?: string
  company_website?: string
  company_address?: string
  tax_id?: string

  // Logo
  logo_url?: string
  logo_width: number
  logo_height: number

  // Stamp
  stamp_url?: string
  stamp_width: number
  stamp_height: number

  // Colors
  primary_color: string
  secondary_color: string
  accent_color: string
  text_color: string
  background_color: string

  // Typography
  primary_font: string
  secondary_font: string
  font_size: number

  // Layout
  page_size: string
  page_orientation: string
  margin_top: number
  margin_bottom: number
  margin_left: number
  margin_right: number

  // Watermark
  watermark_enabled: boolean
  watermark_text?: string
  watermark_opacity: number

  // Footer
  footer_text?: string
  footer_font_size: number

  // Audit
  updated_at: string
  updated_by?: string
}

// Update request uses optional fields (matches backend UpdateBrandSettingsRequest)
export interface UpdateBrandSettingsPayload {
  company_name?: string
  company_tagline?: string
  company_email?: string
  company_phone?: string
  company_website?: string
  company_address?: string
  tax_id?: string
  primary_color?: string
  secondary_color?: string
  accent_color?: string
  text_color?: string
  background_color?: string
  logo_url?: string
  logo_base64?: string
  logo_width?: number
  logo_height?: number
  stamp_url?: string
  stamp_base64?: string
  stamp_width?: number
  stamp_height?: number
  font_family?: string
  heading_font?: string
  body_font?: string
  watermark_text?: string
  watermark_opacity?: number
  footer_text?: string
}

class BrandSettingsApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get current brand settings for tenant
   */
  async getBrandSettings(): Promise<BrandSettings> {
    try {
      const response = await this.client.get<ApiResponse<BrandSettings>>('/settings/brand')
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Get brand settings API call failed:', error.message)
      throw error
    }
  }

  /**
   * Update brand settings
   */
  async updateBrandSettings(payload: UpdateBrandSettingsPayload): Promise<void> {
    try {
      const response = await this.client.put<ApiResponse<void>>('/settings/brand', payload)
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Update brand settings API call failed:', error.message)
      throw error
    }
  }

  /**
   * Reset brand settings to defaults
   */
  async resetBrandSettings(): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>('/settings/brand/reset')
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Reset brand settings API call failed:', error.message)
      throw error
    }
  }
}

export const brandSettingsApi = new BrandSettingsApiService()
