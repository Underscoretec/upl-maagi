/**
 * Company Branding API Service
 * Handles API calls for company branding settings
 */

import { apiClient } from './apiClient'
import type { CompanyBranding, TemplateBrandingOverride } from '@/types/companyBranding'
import { defaultCompanyBranding } from '@/types/companyBranding'

class CompanyBrandingApiService {
  private client = apiClient

  /**
   * Get global company branding settings
   * Uses: GET /api/v1/documents/brand-settings (same backend as document brand)
   */
  async getCompanyBranding(): Promise<CompanyBranding> {
    try {
      const response = await this.client.get('/documents/brand-settings')
      const data = response.data?.data || response.data

      // Map backend response to frontend format
      return this.mapBackendBrandingToFrontend(data)
    } catch (error: unknown) {
      // If 404, return default branding (not set yet)
      const axiosError = error as { response?: { status?: number } }
      if (axiosError?.response?.status === 404) {
        return defaultCompanyBranding
      }

      console.error('Failed to fetch company branding:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to fetch company branding'
          : 'Failed to fetch company branding',
      )
    }
  }

  /**
   * Update global company branding settings
   * Uses: PUT /api/v1/documents/brand-settings (same backend as document brand)
   */
  async updateCompanyBranding(branding: Partial<CompanyBranding>): Promise<CompanyBranding> {
    try {
      // Transform frontend format to backend format
      const backendData = this.mapFrontendBrandingToBackend(branding)

      const response = await this.client.put('/documents/brand-settings', backendData)
      const data = response.data?.data || response.data

      return this.mapBackendBrandingToFrontend(data)
    } catch (error: unknown) {
      console.error('Failed to update company branding:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to update company branding'
          : 'Failed to update company branding',
      )
    }
  }

  /**
   * Upload company logo
   * Uses: POST /api/v1/documents/brand-settings/logo (if backend supports it)
   * Fallback: use updateCompanyBranding with a data URL or external URL for logo_url
   */
  async uploadCompanyLogo(file: File): Promise<string> {
    try {
      const formData = new FormData()
      formData.append('logo', file)

      const response = await this.client.post('/documents/brand-settings/logo', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      const data = response.data?.data || response.data
      return data.logo_url || data.logoUrl || data.url || ''
    } catch (error: unknown) {
      console.error('Failed to upload logo:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to upload logo'
          : 'Failed to upload logo',
      )
    }
  }

  /**
   * Get template-specific branding overrides
   * Uses: GET /api/v1/templates/:id/branding
   */
  async getTemplateBranding(templateId: string): Promise<TemplateBrandingOverride | null> {
    try {
      const response = await this.client.get(`/templates/${templateId}/branding`)
      const data = response.data?.data || response.data

      if (!data || !data.enabled) {
        return null
      }

      return {
        enabled: true,
        ...this.mapBackendBrandingToFrontend(data),
      }
    } catch (error: unknown) {
      // 404 means no overrides set, return null
      const axiosError = error as { response?: { status?: number } }
      if (axiosError?.response?.status === 404) {
        return null
      }

      console.error('Failed to fetch template branding:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to fetch template branding'
          : 'Failed to fetch template branding',
      )
    }
  }

  /**
   * Update template-specific branding overrides
   * Uses: PUT /api/v1/templates/:id/branding
   */
  async updateTemplateBranding(
    templateId: string,
    override: TemplateBrandingOverride,
  ): Promise<void> {
    try {
      const backendData = this.mapFrontendBrandingToBackend(override)

      await this.client.put(`/templates/${templateId}/branding`, backendData)
    } catch (error: unknown) {
      console.error('Failed to update template branding:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to update template branding'
          : 'Failed to update template branding',
      )
    }
  }

  /**
   * Map backend branding format to frontend format.
   * Backend (GET /documents/brand-settings) returns: logo_url, primary_color, secondary_color,
   * accent_color, text_color, background_color, footer_text, logo_width, logo_height, etc.
   * We derive companyName and email from footer_text (e.g. "Company Name | email@example.com").
   */
  private mapBackendBrandingToFrontend(data: any): CompanyBranding {
    const footerText = data.footer_text || data.footerText || ''
    const { companyName, email } = this.parseFooterText(footerText)

    return {
      companyName: data.company_name ?? data.companyName ?? companyName,
      contactName: data.contact_name || data.contactName || '',
      phone: data.phone || '',
      email: data.email ?? data.company_email ?? email,
      website: data.website || '',
      address: {
        street: data.address?.street || data.address_street || '',
        city: data.address?.city || data.address_city || '',
        region: data.address?.region || data.address_region || '',
        postalCode: data.address?.postal_code || data.address_postal_code || '',
        country: data.address?.country || data.address_country || '',
        fullAddress: data.address?.full_address || data.full_address || '',
      },
      logoUrl: data.logo_url || data.logoUrl || '',
      primaryColor: data.primary_color || data.primaryColor || '#60A5FA',
      secondaryColor: data.secondary_color || data.secondaryColor || '#3B82F6',
      taxId: data.tax_id || data.taxId || '',
      registrationNumber: data.registration_number || data.registrationNumber || '',
      legalInfo: data.legal_info || data.legalInfo || '',
      bankAccount: {
        accountNumber: data.bank_account?.account_number || data.bank_account_number || '',
        bankName: data.bank_account?.bank_name || data.bank_name || '',
        iban: data.bank_account?.iban || data.bank_iban || '',
        swift: data.bank_account?.swift || data.bank_swift || '',
      },
      notes: data.notes || '',
      customFields: data.custom_fields || data.customFields || {},
    }
  }

  /**
   * Parse footer_text into company name and email (e.g. "Company Name | email@example.com").
   */
  private parseFooterText(footerText: string): { companyName: string; email: string } {
    if (!footerText || !footerText.trim()) return { companyName: '', email: '' }
    const parts = footerText.split('|').map((s) => s.trim())
    if (parts.length >= 2) {
      return { companyName: parts[0] || '', email: parts[1] || '' }
    }
    const one = parts[0] || ''
    const looksLikeEmail = one.includes('@')
    return looksLikeEmail ? { companyName: '', email: one } : { companyName: one, email: '' }
  }

  /**
   * Map frontend branding format to backend format.
   * Backend (PUT /documents/brand-settings) accepts: primary_color, secondary_color, logo_url,
   * footer_text, etc. Backend DB uses VARCHAR(7) for color columns (#RRGGBB only).
   * Only send color fields when the value is a valid hex color; ignore free text.
   */
  private mapFrontendBrandingToBackend(branding: Partial<CompanyBranding>): any {
    const backend: Record<string, unknown> = {}

    if (branding.primaryColor !== undefined) {
      const v = this.normalizeColorForBackend(branding.primaryColor)
      if (v !== undefined) backend.primary_color = v
    }
    if (branding.secondaryColor !== undefined) {
      const v = this.normalizeColorForBackend(branding.secondaryColor)
      if (v !== undefined) backend.secondary_color = v
    }
    if (branding.logoUrl !== undefined) backend.logo_url = branding.logoUrl
    if (branding.accentColor !== undefined) {
      const v = this.normalizeColorForBackend(branding.accentColor)
      if (v !== undefined) backend.accent_color = v
    }
    if (branding.textColor !== undefined) {
      const v = this.normalizeColorForBackend(branding.textColor)
      if (v !== undefined) backend.text_color = v
    }
    if (branding.backgroundColor !== undefined) {
      const v = this.normalizeColorForBackend(branding.backgroundColor)
      if (v !== undefined) backend.background_color = v
    }
    if (branding.fontFamily !== undefined) backend.font_family = branding.fontFamily
    if (branding.headingFont !== undefined) backend.heading_font = branding.headingFont

    const footerParts = [branding.companyName, branding.email].filter(Boolean) as string[]
    if (footerParts.length > 0) {
      backend.footer_text = footerParts.join(' | ')
    }

    return backend
  }

  /** Hex color pattern: #RGB or #RRGGBB, max 7 chars. Backend is VARCHAR(7). */
  private static readonly HEX_COLOR = /^#[0-9A-Fa-f]{3}$|^#[0-9A-Fa-f]{6}$/

  /**
   * Return a value safe for backend VARCHAR(7) color column: only valid hex colors.
   * If the value is not a valid hex color (e.g. free text), return undefined so we don't send it.
   */
  private normalizeColorForBackend(value: string): string | undefined {
    if (!value || typeof value !== 'string') return undefined
    const trimmed = value.trim().slice(0, 7)
    if (trimmed.length === 0) return undefined
    if (CompanyBrandingApiService.HEX_COLOR.test(trimmed)) return trimmed
    return undefined
  }
}

export const companyBrandingApi = new CompanyBrandingApiService()
