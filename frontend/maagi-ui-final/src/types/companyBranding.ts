/**
 * Company branding types and interfaces
 * Used for customizing company information across templates
 */

export interface CompanyAddress {
  street?: string
  city?: string
  region?: string
  postalCode?: string
  country?: string
  fullAddress?: string // For backward compatibility
}

export interface CompanyBranding {
  // Basic Information
  companyName: string
  contactName?: string
  phone?: string
  email?: string
  website?: string

  // Address
  address?: CompanyAddress

  // Visual Branding
  logoUrl?: string
  logoFile?: File // For uploads
  primaryColor?: string
  secondaryColor?: string
  accentColor?: string
  textColor?: string
  backgroundColor?: string
  fontFamily?: string
  headingFont?: string

  // Legal/Registration
  taxId?: string
  registrationNumber?: string
  legalInfo?: string // Full legal information text

  // Financial (optional)
  bankAccount?: {
    accountNumber?: string
    bankName?: string
    iban?: string
    swift?: string
  }

  // Additional
  notes?: string
  customFields?: Record<string, string> // For extensibility
}

export interface TemplateBrandingOverride extends Partial<CompanyBranding> {
  enabled: boolean // Whether to use overrides or fall back to global
}

/**
 * Default/empty branding object
 */
export const defaultCompanyBranding: CompanyBranding = {
  companyName: '',
  contactName: '',
  phone: '',
  email: '',
  website: '',
  address: {
    street: '',
    city: '',
    region: '',
    postalCode: '',
    country: '',
  },
  logoUrl: '',
  primaryColor: '#60A5FA', // Default teal
  secondaryColor: '#3B82F6',
  taxId: '',
  registrationNumber: '',
  legalInfo: '',
  bankAccount: {},
  notes: '',
  customFields: {},
}

/**
 * Format address as a single string
 */
export function formatCompanyAddress(address?: CompanyAddress): string {
  if (!address) return ''

  if (address.fullAddress) {
    return address.fullAddress
  }

  const parts: string[] = []
  if (address.street) parts.push(address.street)
  if (address.city) parts.push(address.city)
  if (address.region) parts.push(address.region)
  if (address.postalCode) parts.push(address.postalCode)
  if (address.country) parts.push(address.country)

  return parts.join(', ')
}

/**
 * Merge branding objects (template override > global > default)
 */
export function mergeBranding(
  global: CompanyBranding | null,
  templateOverride: TemplateBrandingOverride | null,
  defaults: CompanyBranding = defaultCompanyBranding,
): CompanyBranding {
  const merged = { ...defaults }

  // Apply global branding
  if (global) {
    Object.assign(merged, global)
    // Deep merge address
    if (global.address) {
      merged.address = { ...defaults.address, ...global.address }
    }
    // Deep merge bank account
    if (global.bankAccount) {
      merged.bankAccount = { ...defaults.bankAccount, ...global.bankAccount }
    }
  }

  // Apply template overrides if enabled
  if (templateOverride?.enabled && templateOverride) {
    Object.keys(templateOverride).forEach((key) => {
      if (key !== 'enabled' && templateOverride[key as keyof CompanyBranding] !== undefined) {
        ;(merged as any)[key] = templateOverride[key as keyof CompanyBranding]
      }
    })
    // Deep merge address override
    if (templateOverride.address) {
      merged.address = { ...merged.address, ...templateOverride.address }
    }
    // Deep merge bank account override
    if (templateOverride.bankAccount) {
      merged.bankAccount = { ...merged.bankAccount, ...templateOverride.bankAccount }
    }
  }

  return merged
}
