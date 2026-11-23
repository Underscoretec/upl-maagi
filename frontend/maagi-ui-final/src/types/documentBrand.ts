export interface DocumentBrandSettings {
  primary_color?: string
  secondary_color?: string
  accent_color?: string
  text_color?: string
  background_color?: string
  logo_url?: string
  /** Logo image as base64 data URL for single-call upload */
  logo_base64?: string
  logo_width?: number
  logo_height?: number
  /** Company seal/stamp image URL */
  stamp_url?: string
  /** Stamp image as base64 data URL */
  stamp_base64?: string
  stamp_width?: number
  stamp_height?: number
  font_family?: string
  heading_font?: string
  /** Typography: primary font name (backend: primary_font) */
  primary_font?: string
  font_size?: number
  page_size?: string
  footer_text?: string
  company_name?: string
  email?: string
  company_phone?: string
  company_email?: string
  company_website?: string
  company_address?: string
  tax_id?: string
}

export interface MergedBrandSettings {
  primaryColor: string
  secondaryColor: string
  accentColor: string
  textColor: string
  backgroundColor: string
  logoUrl: string
  logoBase64?: string
  logoWidth: number
  logoHeight: number
  stampUrl: string
  stampBase64?: string
  stampWidth: number
  stampHeight: number
  fontFamily: string
  headingFont: string
  primaryFont: string
  fontSize: number
  pageSize: string
  footerText: string
  companyName: string
  email: string
  phone: string
  companyWebsite: string
  companyAddress: string
  taxId: string
}

// Default brand settings to use as fallback if neither document nor company settings are available
export const defaultBrandSettings: MergedBrandSettings = {
  primaryColor: '#60A5FA', // teal-500
  secondaryColor: '#f3f4f6', // gray-100
  accentColor: '#f59e0b', // amber-500
  textColor: '#1f2937', // gray-800
  backgroundColor: '#ffffff', // white
  logoUrl: '',
  logoWidth: 150,
  logoHeight: 50,
  stampUrl: '',
  stampWidth: 120,
  stampHeight: 120,
  fontFamily: 'Inter, sans-serif',
  headingFont: 'Inter, sans-serif',
  primaryFont: 'Inter',
  fontSize: 11,
  pageSize: 'A4',
  footerText: '',
  companyName: '',
  email: '',
  phone: '',
  companyWebsite: '',
  companyAddress: '',
  taxId: '',
}
