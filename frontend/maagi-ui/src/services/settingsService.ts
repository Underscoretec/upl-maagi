import type {
  UserSettings,
  SystemSettings,
  TenantSettings,
  SettingsGroup,
  CustomField,
  ReportTemplate
} from '@/types/settings'
import { getDefaultCurrency } from '@/utils/currency'

// Mock data for demo purposes
const mockUserSettings: UserSettings = {
  profile: {
    firstName: 'John',
    lastName: 'Doe',
    email: 'demo@maagi.com',
    phone: '+1234567890',
    avatar: '',
    bio: 'Property management professional with over 10 years of experience.',
    website: 'https://johndoe.example.com',
    timezone: 'America/New_York',
    language: 'en'
  },
  notifications: {
    email: {
      enabled: true,
      propertyUpdates: true,
      systemAlerts: true,
      maintenanceNotifications: true,
      financialReports: true,
      marketing: false
    },
    push: {
      enabled: true,
      propertyUpdates: true,
      systemAlerts: true,
      maintenanceNotifications: false
    },
    sms: {
      enabled: false,
      emergencyOnly: true,
      systemAlerts: false
    }
  },
  security: {
    twoFactorAuthentication: false,
    sessionTimeout: 30,
    loginNotifications: true,
    passwordReminder: true,
    securityAlerts: true
  },
  privacy: {
    profileVisibility: 'team',
    activityTracking: true,
    dataSharing: false,
    analyticsCollection: true
  }
}

const mockSystemSettings: SystemSettings = {
  general: {
    siteName: 'MAAGI Property Management',
    siteDescription: 'Comprehensive property management solution',
    timezone: 'America/New_York',
    timeFormat: '12',
    language: 'en',
    currency: getDefaultCurrency(),
    maintenanceMode: false
  },
  email: {
    provider: 'smtp',
    host: 'smtp.gmail.com',
    port: 587,
    username: 'noreply@maagi.com',
    encryption: 'tls',
    fromAddress: 'noreply@maagi.com',
    fromName: 'MAAGI System',
    testMode: false
  },
  storage: {
    provider: 'local',
    maxFileSize: 10,
    allowedTypes: ['jpg', 'jpeg', 'png', 'pdf', 'doc', 'docx'],
    autoCleanup: true,
    cleanupDays: 30
  },
  security: {
    passwordPolicy: {
      minLength: 8,
      requireUppercase: true,
      requireLowercase: true,
      requireNumbers: true,
      requireSpecialChars: false,
      preventReuse: 5,
      expiryDays: 90
    },
    sessionSettings: {
      timeout: 30,
      maxSessions: 3,
      rememberMeEnabled: true,
      rememberMeDuration: 30
    },
    twoFactor: {
      enforced: false,
      allowBackupCodes: true,
      codeLength: 6,
      codeExpiry: 300
    },
    ipWhitelist: [],
    rateLimit: {
      enabled: true,
      maxAttempts: 5,
      windowMinutes: 15,
      blockDuration: 60
    }
  },
  integrations: {
    analytics: {
      enabled: false,
      provider: 'google'
    },
    payments: {
      enabled: false,
      provider: 'stripe',
      testMode: true
    },
    messaging: {
      sms: {
        enabled: false,
        provider: 'twilio'
      },
      chat: {
        enabled: false,
        provider: 'intercom'
      }
    }
  }
}

const mockTenantSettings: TenantSettings = {
  branding: {
    logo: '',
    favicon: '',
    primaryColor: '#3B82F6',
    secondaryColor: '#1E40AF',
    customCss: '',
    customJs: ''
  },
  features: {
    propertyManagement: true,
    financialReporting: true,
    maintenanceTracking: true,
    tenantPortal: true,
    ownerPortal: false,
    apiAccess: false,
    advancedAnalytics: true,
    customFields: false
  },
  limits: {
    maxProperties: 1000,
    maxUsers: 50,
    maxStorageGB: 10,
    maxApiCalls: 10000
  },
  customization: {
    propertyFields: [],
    userFields: [],
    reportTemplates: []
  }
}

const mockSettingsGroups: SettingsGroup[] = [
  {
    id: 'profile',
    name: 'Profile',
    description: 'Personal information and preferences',
    icon: 'user',
    component: 'ProfileSettings'
  },
  {
    id: 'notifications',
    name: 'Notifications',
    description: 'Email, push, and SMS notification preferences',
    icon: 'bell',
    component: 'NotificationSettings'
  },
  {
    id: 'security',
    name: 'Security',
    description: 'Password, two-factor auth, and security settings',
    icon: 'shield',
    component: 'SecuritySettings'
  },
  {
    id: 'privacy',
    name: 'Privacy',
    description: 'Data sharing and privacy controls',
    icon: 'eye',
    component: 'PrivacySettings'
  },
  {
    id: 'system',
    name: 'System',
    description: 'General system configuration',
    icon: 'cog',
    component: 'SystemSettings',
    adminOnly: true
  },
  {
    id: 'integrations',
    name: 'Integrations',
    description: 'Third-party service integrations',
    icon: 'puzzle',
    component: 'IntegrationSettings',
    adminOnly: true
  },
  {
    id: 'tenant',
    name: 'Organization',
    description: 'Tenant-specific settings and branding',
    icon: 'building',
    component: 'TenantSettings',
    adminOnly: true
  }
]

// Simulate API delay
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

export const SettingsService = {
  // Settings Groups
  async getSettingsGroups(): Promise<SettingsGroup[]> {
    await delay(200)
    return [...mockSettingsGroups]
  },

  // User Settings
  async getUserSettings(): Promise<UserSettings> {
    await delay(300)
    return JSON.parse(JSON.stringify(mockUserSettings))
  },

  async updateUserSettings(settings: Partial<UserSettings>): Promise<UserSettings> {
    await delay(500)
    
    // Merge with existing settings
    const updated = {
      ...mockUserSettings,
      ...settings,
      profile: { ...mockUserSettings.profile, ...settings.profile },
      notifications: { 
        ...mockUserSettings.notifications, 
        ...settings.notifications,
        email: { ...mockUserSettings.notifications.email, ...settings.notifications?.email },
        push: { ...mockUserSettings.notifications.push, ...settings.notifications?.push },
        sms: { ...mockUserSettings.notifications.sms, ...settings.notifications?.sms }
      },
      security: { ...mockUserSettings.security, ...settings.security },
      privacy: { ...mockUserSettings.privacy, ...settings.privacy }
    }
    
    // Update mock data
    Object.assign(mockUserSettings, updated)
    
    return updated
  },

  // System Settings
  async getSystemSettings(): Promise<SystemSettings> {
    await delay(300)
    return JSON.parse(JSON.stringify(mockSystemSettings))
  },

  async updateSystemSettings(settings: Partial<SystemSettings>): Promise<SystemSettings> {
    await delay(500)
    
    const updated = {
      ...mockSystemSettings,
      ...settings,
      general: { ...mockSystemSettings.general, ...settings.general },
      email: { ...mockSystemSettings.email, ...settings.email },
      storage: { ...mockSystemSettings.storage, ...settings.storage },
      security: { 
        ...mockSystemSettings.security, 
        ...settings.security,
        passwordPolicy: { ...mockSystemSettings.security.passwordPolicy, ...settings.security?.passwordPolicy },
        sessionSettings: { ...mockSystemSettings.security.sessionSettings, ...settings.security?.sessionSettings },
        twoFactor: { ...mockSystemSettings.security.twoFactor, ...settings.security?.twoFactor },
        rateLimit: { ...mockSystemSettings.security.rateLimit, ...settings.security?.rateLimit }
      },
      integrations: {
        ...mockSystemSettings.integrations,
        ...settings.integrations,
        analytics: { ...mockSystemSettings.integrations.analytics, ...settings.integrations?.analytics },
        payments: { ...mockSystemSettings.integrations.payments, ...settings.integrations?.payments },
        messaging: {
          ...mockSystemSettings.integrations.messaging,
          ...settings.integrations?.messaging,
          sms: { ...mockSystemSettings.integrations.messaging.sms, ...settings.integrations?.messaging?.sms },
          chat: { ...mockSystemSettings.integrations.messaging.chat, ...settings.integrations?.messaging?.chat }
        }
      }
    }
    
    Object.assign(mockSystemSettings, updated)
    return updated
  },

  // Tenant Settings
  async getTenantSettings(): Promise<TenantSettings> {
    await delay(300)
    return JSON.parse(JSON.stringify(mockTenantSettings))
  },

  async updateTenantSettings(settings: Partial<TenantSettings>): Promise<TenantSettings> {
    await delay(500)
    
    const updated = {
      ...mockTenantSettings,
      ...settings,
      branding: { ...mockTenantSettings.branding, ...settings.branding },
      features: { ...mockTenantSettings.features, ...settings.features },
      limits: { ...mockTenantSettings.limits, ...settings.limits },
      customization: { ...mockTenantSettings.customization, ...settings.customization }
    }
    
    Object.assign(mockTenantSettings, updated)
    return updated
  },

  // Custom Fields
  async createCustomField(field: Omit<CustomField, 'id'>): Promise<CustomField> {
    await delay(400)
    
    const newField: CustomField = {
      id: `field-${Date.now()}`,
      ...field
    }
    
    return newField
  },

  async updateCustomField(id: string, updates: Partial<CustomField>): Promise<CustomField> {
    await delay(400)
    
    // In a real implementation, this would update the field in the database
    return {
      id,
      ...updates
    } as CustomField
  },

  async deleteCustomField(id: string): Promise<void> {
    await delay(300)
    // In a real implementation, this would delete the field
  },

  // Report Templates
  async createReportTemplate(template: Omit<ReportTemplate, 'id'>): Promise<ReportTemplate> {
    await delay(400)
    
    const newTemplate: ReportTemplate = {
      id: `template-${Date.now()}`,
      ...template
    }
    
    return newTemplate
  },

  async updateReportTemplate(id: string, updates: Partial<ReportTemplate>): Promise<ReportTemplate> {
    await delay(400)
    
    return {
      id,
      ...updates
    } as ReportTemplate
  },

  async deleteReportTemplate(id: string): Promise<void> {
    await delay(300)
  },

  // Configuration Tests
  async testEmailConfiguration(config: SystemSettings['email']): Promise<{ success: boolean; message: string }> {
    await delay(2000)
    
    // Simulate test
    const isValid = config.host && config.fromAddress && config.fromName
    
    return {
      success: !!isValid,
      message: isValid ? 'Email configuration test successful' : 'Invalid email configuration'
    }
  },

  async testSMSConfiguration(config: any): Promise<{ success: boolean; message: string }> {
    await delay(2000)
    
    return {
      success: !!config.apiKey,
      message: config.apiKey ? 'SMS configuration test successful' : 'Invalid SMS configuration'
    }
  },

  // Export/Import
  async exportSettings(): Promise<Blob> {
    await delay(1000)
    
    const settings = {
      user: mockUserSettings,
      system: mockSystemSettings,
      tenant: mockTenantSettings,
      exported: new Date().toISOString()
    }
    
    const data = JSON.stringify(settings, null, 2)
    return new Blob([data], { type: 'application/json' })
  },

  async importSettings(file: File): Promise<{ success: boolean; message: string }> {
    await delay(1500)
    
    try {
      const text = await file.text()
      const settings = JSON.parse(text)
      
      // Validate the structure
      if (!settings.user || !settings.system || !settings.tenant) {
        throw new Error('Invalid settings file structure')
      }
      
      // In a real implementation, this would validate and apply the settings
      return {
        success: true,
        message: 'Settings imported successfully'
      }
    } catch (error) {
      return {
        success: false,
        message: `Import failed: ${(error as Error).message}`
      }
    }
  },

  // Reset
  async resetToDefaults(section: 'user' | 'system' | 'tenant'): Promise<void> {
    await delay(500)
    
    // In a real implementation, this would reset settings to defaults
    console.log(`Reset ${section} settings to defaults`)
  }
}