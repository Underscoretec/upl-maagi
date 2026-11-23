// API response tenant interface (matches backend response)
export interface ApiTenant {
  id: string
  name: string
  slug: string
  domain: string
  agency_type: string
  status: 'active' | 'inactive' | 'suspended' | 'pending' | 'onboarding'
  subscription: {
    plan_id: string
    plan_name: string
    status: string
    start_date: string
    auto_renew: boolean
    max_users: number
    max_properties: number
  }
  onboarding_state: {
    stage: string
    completed_steps: string[] | null
    pending_steps: string[] | null
    started_at: string
  }
  settings: {
    allow_self_registration: boolean
    default_user_role: string
    supported_languages: string[] | null
    timezone: string
    currency: string
    max_users: number
    features: Record<string, boolean>
  }
  company_info: {
    legal_name: string
    address: {
      street: string
      city: string
      country: string
    }
    phone: string
    email: string
    business_hours: Record<string, any>
  }
  billing_info: {
    billing_email: string
    billing_address: {
      street: string
      city: string
      country: string
    }
    tax_rate: number
    currency: string
  }
  payment_methods: any[]
  localization: {
    primary_language: string
    timezone: string
    currency: string
    number_format: {
      decimal_separator: string
      thousands_separator: string
      currency_position: string
    }
    address_format: {
      street_first: boolean
      postal_code_format: string
      required_fields: string[] | null
    }
  }
  integrations: any[]
  created_at: string
  updated_at: string
}

// UI display tenant interface (simplified for frontend use)
export interface Tenant {
  id: string
  name: string
  domain: string
  status: 'active' | 'inactive' | 'suspended' | 'pending'
  plan: 'starter' | 'professional' | 'enterprise'
  settings: TenantSettings
  stats: TenantStats
  createdAt: string
  updatedAt: string
}

export interface TenantSettings {
  currency: string
  timeZone: string
  branding: {
    logo?: string
    primaryColor: string
    secondaryColor: string
    customCss?: string
    customDomain?: string
  }
  features: {
    maxUsers: number
    maxProperties: number
    analyticsEnabled: boolean
    maintenanceModule: boolean
    financialModule: boolean
    reportsModule: boolean
    hasApiAccess: boolean
    hasAdvancedReporting: boolean
    hasCustomBranding: boolean
  }
  billing: {
    address: TenantAddress
    taxId?: string
    billingEmail: string
  }
  security: {
    sessionTimeout: number
    passwordPolicy: {
      minLength: number
      requireUppercase: boolean
      requireLowercase: boolean
      requireNumbers: boolean
      requireSpecialChars: boolean
    }
    twoFactorRequired: boolean
    ipWhitelist?: string[]
  }
}

export interface TenantAddress {
  street: string
  city: string
  state: string
  postalCode: string
  country: string
}

export interface TenantStats {
  userCount: number
  propertyCount: number
  activeSessionCount: number
  storageUsed: number
  storageLimit: number
  lastActivity: string
}

export interface TenantInvitation {
  id: string
  tenantId: string
  email: string
  role: string
  status: 'pending' | 'accepted' | 'expired'
  createdAt: string
  expiresAt: string
  invitedBy: string
}

export interface CreateTenantRequest {
  name: string
  domain: string
  plan: 'starter' | 'professional' | 'enterprise'
  adminEmail: string
  adminName: string
}

export interface UpdateTenantRequest {
  name?: string
  domain?: string
  status?: 'active' | 'inactive' | 'suspended' | 'pending'
  settings?: Partial<TenantSettings>
}

export interface TenantSwitchContext {
  currentTenant?: Tenant
  availableTenants: Tenant[]
  canSwitchTenant: boolean
}