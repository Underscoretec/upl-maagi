export interface UserSettings {
  profile: {
    firstName: string
    lastName: string
    email: string
    phone?: string
    avatar?: string
    bio?: string
    website?: string
    timezone: string
    language: string
  }
  notifications: {
    email: {
      enabled: boolean
      propertyUpdates: boolean
      systemAlerts: boolean
      maintenanceNotifications: boolean
      financialReports: boolean
      marketing: boolean
    }
    push: {
      enabled: boolean
      propertyUpdates: boolean
      systemAlerts: boolean
      maintenanceNotifications: boolean
    }
    sms: {
      enabled: boolean
      emergencyOnly: boolean
      systemAlerts: boolean
    }
  }
  security: {
    twoFactorAuthentication: boolean
    sessionTimeout: number
    loginNotifications: boolean
    passwordReminder: boolean
    securityAlerts: boolean
  }
  privacy: {
    profileVisibility: 'public' | 'private' | 'team'
    activityTracking: boolean
    dataSharing: boolean
    analyticsCollection: boolean
  }
}

export interface SystemSettings {
  general: {
    siteName: string
    siteDescription: string
    timezone: string
    timeFormat: '12' | '24'
    language: string
    currency: string
    maintenanceMode: boolean
  }
  email: {
    provider: 'smtp' | 'sendgrid' | 'mailgun'
    host?: string
    port?: number
    username?: string
    encryption?: 'none' | 'tls' | 'ssl'
    fromAddress: string
    fromName: string
    testMode: boolean
  }
  storage: {
    provider: 'local' | 's3' | 'azure' | 'gcp'
    maxFileSize: number
    allowedTypes: string[]
    autoCleanup: boolean
    cleanupDays: number
  }
  security: {
    passwordPolicy: {
      minLength: number
      requireUppercase: boolean
      requireLowercase: boolean
      requireNumbers: boolean
      requireSpecialChars: boolean
      preventReuse: number
      expiryDays: number
    }
    sessionSettings: {
      timeout: number
      maxSessions: number
      rememberMeEnabled: boolean
      rememberMeDuration: number
    }
    twoFactor: {
      enforced: boolean
      allowBackupCodes: boolean
      codeLength: number
      codeExpiry: number
    }
    ipWhitelist: string[]
    rateLimit: {
      enabled: boolean
      maxAttempts: number
      windowMinutes: number
      blockDuration: number
    }
  }
  integrations: {
    analytics: {
      enabled: boolean
      provider?: 'google' | 'mixpanel' | 'amplitude'
      trackingId?: string
    }
    payments: {
      enabled: boolean
      provider?: 'stripe' | 'paypal' | 'square'
      testMode: boolean
      webhook?: string
    }
    messaging: {
      sms: {
        enabled: boolean
        provider?: 'twilio' | 'nexmo' | 'aws'
        apiKey?: string
      }
      chat: {
        enabled: boolean
        provider?: 'intercom' | 'zendesk' | 'crisp'
        widgetId?: string
      }
    }
  }
}

export interface TenantSettings {
  branding: {
    logo?: string
    favicon?: string
    primaryColor: string
    secondaryColor: string
    customCss?: string
    customJs?: string
  }
  features: {
    propertyManagement: boolean
    financialReporting: boolean
    maintenanceTracking: boolean
    tenantPortal: boolean
    ownerPortal: boolean
    apiAccess: boolean
    advancedAnalytics: boolean
    customFields: boolean
  }
  limits: {
    maxProperties: number
    maxUsers: number
    maxStorageGB: number
    maxApiCalls: number
  }
  customization: {
    propertyFields: CustomField[]
    userFields: CustomField[]
    reportTemplates: ReportTemplate[]
  }
}

export interface CustomField {
  id: string
  name: string
  type: 'text' | 'number' | 'date' | 'select' | 'multiselect' | 'boolean' | 'file'
  required: boolean
  options?: string[]
  validation?: {
    min?: number
    max?: number
    pattern?: string
  }
  displayOrder: number
}

export interface ReportTemplate {
  id: string
  name: string
  description: string
  type: 'property' | 'financial' | 'maintenance' | 'tenant'
  fields: string[]
  filters: Record<string, any>
  schedule?: {
    enabled: boolean
    frequency: 'daily' | 'weekly' | 'monthly'
    time: string
    recipients: string[]
  }
}

export interface SettingsGroup {
  id: string
  name: string
  description: string
  icon: string
  component: string
  adminOnly?: boolean
  systemOnly?: boolean
}