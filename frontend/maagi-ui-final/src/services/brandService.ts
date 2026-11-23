import { documentBrandApi } from './documentBrandApi'
import { companyBrandingApi } from './companyBrandingApi'
import { getCurrentTenant } from './tenantApi'
import type { MergedBrandSettings, DocumentBrandSettings } from '@/types/documentBrand'
import { defaultBrandSettings } from '@/types/documentBrand'

function parseFooterText(footerText: string): { companyName: string; email: string } {
  if (!footerText || !footerText.trim()) return { companyName: '', email: '' }
  const parts = footerText.split('|').map((s) => s.trim())
  if (parts.length >= 2) return { companyName: parts[0] || '', email: parts[1] || '' }
  const one = parts[0] || ''
  const looksLikeEmail = one.includes('@')
  return looksLikeEmail ? { companyName: '', email: one } : { companyName: one, email: '' }
}

class BrandService {
  /**
   * Get merged brand settings with fallback logic:
   * 1. Document Brand Settings (colors, logo, footer)
   * 2. Company Branding (company name, logo, email) – used by all templates
   * 3. Default Settings (lowest priority)
   */
  async getMergedBrandSettings(): Promise<MergedBrandSettings> {
    try {
      const [docSettings, companyBranding, tenant] = await Promise.all([
        documentBrandApi.getDocumentBrandSettings().catch(() => ({}) as DocumentBrandSettings),
        companyBrandingApi.getCompanyBranding().catch(() => null),
        getCurrentTenant().catch(() => null),
      ])

      // Start with defaults
      const merged: MergedBrandSettings = { ...defaultBrandSettings }

      // Apply company branding first (logo, name, email – used by all document templates)
      if (companyBranding) {
        if (companyBranding.companyName) merged.companyName = companyBranding.companyName
        if (companyBranding.email) merged.email = companyBranding.email
        if (companyBranding.phone) merged.phone = companyBranding.phone
        if (companyBranding.website) merged.companyWebsite = companyBranding.website
        if (companyBranding.address) {
          const addr = companyBranding.address
          merged.companyAddress =
            addr.fullAddress ||
            [addr.street, addr.city, addr.region, addr.postalCode, addr.country]
              .filter(Boolean)
              .join(', ')
        }
        if (companyBranding.taxId) merged.taxId = companyBranding.taxId
        if (companyBranding.logoUrl) merged.logoUrl = companyBranding.logoUrl
        if (companyBranding.primaryColor) merged.primaryColor = companyBranding.primaryColor
        if (companyBranding.secondaryColor) merged.secondaryColor = companyBranding.secondaryColor
        if (!merged.footerText && (companyBranding.companyName || companyBranding.email)) {
          merged.footerText = [companyBranding.companyName, companyBranding.email]
            .filter(Boolean)
            .join(' | ')
        }
      }

      // Apply document-level overrides (document brand settings take precedence for visuals)
      if (docSettings) {
        if (docSettings.primary_color) merged.primaryColor = docSettings.primary_color
        if (docSettings.secondary_color) merged.secondaryColor = docSettings.secondary_color
        if (docSettings.accent_color) merged.accentColor = docSettings.accent_color
        if (docSettings.text_color) merged.textColor = docSettings.text_color
        if (docSettings.background_color) merged.backgroundColor = docSettings.background_color
        if (docSettings.logo_url) merged.logoUrl = docSettings.logo_url
        if (docSettings.logo_base64) merged.logoBase64 = docSettings.logo_base64
        if (docSettings.logo_width != null) merged.logoWidth = docSettings.logo_width
        if (docSettings.logo_height != null) merged.logoHeight = docSettings.logo_height
        if (docSettings.stamp_url) merged.stampUrl = docSettings.stamp_url
        if (docSettings.stamp_base64) merged.stampBase64 = docSettings.stamp_base64
        if (docSettings.stamp_width != null) merged.stampWidth = docSettings.stamp_width
        if (docSettings.stamp_height != null) merged.stampHeight = docSettings.stamp_height
        if (docSettings.font_family) merged.fontFamily = docSettings.font_family
        if (docSettings.heading_font) merged.headingFont = docSettings.heading_font
        if (docSettings.primary_font) merged.primaryFont = docSettings.primary_font
        if (docSettings.font_size != null) merged.fontSize = docSettings.font_size
        if (docSettings.page_size) merged.pageSize = docSettings.page_size
        if (docSettings.footer_text) {
          merged.footerText = docSettings.footer_text
          // Derive companyName and email from footer_text when API only returns footer_text
          const parsed = parseFooterText(docSettings.footer_text)
          if (parsed.companyName) merged.companyName = parsed.companyName
          if (parsed.email) merged.email = parsed.email
        }
        if (docSettings.company_name) merged.companyName = docSettings.company_name
        if (docSettings.email) merged.email = docSettings.email
        if (docSettings.company_phone) merged.phone = docSettings.company_phone
        if (docSettings.company_email) merged.email = docSettings.company_email
        if (docSettings.company_website) merged.companyWebsite = docSettings.company_website
        if (docSettings.company_address) merged.companyAddress = docSettings.company_address
        if (docSettings.tax_id) merged.taxId = docSettings.tax_id
      }

      // Tenant name is always authoritative for company name:
      // It is the registered organization name shown in the app header.
      // Company branding may have stale / demo data (e.g. "UrbanNest Realty"),
      // so we always override with the real tenant name when available.
      if (tenant?.name) {
        merged.companyName = tenant.name
      } else if (!merged.companyName) {
        // No tenant name available — keep whatever branding APIs returned (or empty)
      }

      // Also fill contact details from tenant company_info if still missing
      if (tenant?.company_info) {
        const ci = tenant.company_info
        if (!merged.email && ci.email) merged.email = ci.email
        if (!merged.phone && ci.phone) merged.phone = ci.phone
        if (!merged.companyWebsite && ci.website) merged.companyWebsite = ci.website
        if (!merged.taxId && ci.tax_id) merged.taxId = ci.tax_id
        if (!merged.companyAddress && ci.address) {
          const addr = ci.address
          merged.companyAddress = [addr.street, addr.city, addr.district, addr.postal_code, addr.country]
            .filter(Boolean)
            .join(', ')
        }
      }

      return merged
    } catch (error) {
      console.error('Failed to get merged brand settings:', error)
      return defaultBrandSettings
    }
  }

  /**
   * Sync document settings from company branding (copy logo, name, colors into document brand)
   */
  async syncFromCompanyBranding(): Promise<DocumentBrandSettings> {
    try {
      const companySettings = await companyBrandingApi.getCompanyBranding()
      const newSettings: DocumentBrandSettings = {
        primary_color: companySettings.primaryColor,
        secondary_color: companySettings.secondaryColor,
        logo_url: companySettings.logoUrl,
        company_name: companySettings.companyName,
        email: companySettings.email,
        footer_text: [companySettings.companyName, companySettings.email]
          .filter(Boolean)
          .join(' | '),
      }
      return await documentBrandApi.updateDocumentBrandSettings(newSettings)
    } catch (error) {
      console.error('Failed to sync from company branding:', error)
      throw error
    }
  }
}

export const brandService = new BrandService()
