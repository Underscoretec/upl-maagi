import { matchesSearch } from '@/utils/searchKey'
import { createApiClient, handleApiResponse, buildQueryParams, type MAAGIApiError } from '@/services/apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Tenant,
  ApiTenant,
  CreateTenantRequest,
  UpdateTenantRequest,
  TenantSwitchContext,
  TenantInvitation,
  TenantSettings
} from '@/features/tenants/types/tenant'

export interface TenantListResponse {
  tenants: ApiTenant[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface TenantResetResult {
  tenant_id: string
  tables_reset: number
  rows_deleted: Record<string, number>
}

export interface TenantUsageMetrics {
  period: string
  users: {
    active: number
    total: number
    growth: number
  }
  properties: {
    active: number
    total: number
    growth: number
  }
  storage: {
    used: number
    limit: number
    percentage: number
  }
  sessions: {
    current: number
    peak: number
    average: number
  }
}

class TenantApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get all tenants with optional filtering
   */
  async getTenants(filters?: { 
    status?: string
    plan?: string 
    search?: string
    page?: number
    limit?: number 
  }): Promise<TenantListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<any>>(`/admin/tenants?${queryParams}`)
      const data = handleApiResponse(response)

      // Backend API contract: data.tenants contains the tenants array
      return {
        tenants: data.tenants || [],
        total: data.total || 0,
        page: data.page || 1,
        limit: data.limit || 20,
        hasMore: data.hasMore || false
      }
    } catch (error: any) {
      console.warn('Tenants API call failed, returning mock data for demo:', error.message)
      return this.getMockTenants(filters)
    }
  }

  /**
   * Get a single tenant by ID
   */
  async getTenant(id: string): Promise<Tenant> {
    try {
      const response = await this.client.get<ApiResponse<Tenant>>(`/admin/tenants/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Tenant API call failed, returning mock data for demo:', error.message)
      return this.getMockTenant(id)
    }
  }

  /**
   * Create a new tenant
   */
  async createTenant(data: CreateTenantRequest): Promise<Tenant> {
    try {
      const response = await this.client.post<ApiResponse<Tenant>>('/tenants', data)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create tenant API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedTenant(data)
    }
  }

  /**
   * Update an existing tenant
   */
  async updateTenant(id: string, data: UpdateTenantRequest): Promise<Tenant> {
    try {
      const response = await this.client.patch<ApiResponse<Tenant>>(`/admin/tenants/${id}`, data)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update tenant API call failed, returning mock data for demo:', error.message)
      return this.getMockUpdatedTenant(id, data)
    }
  }

  /**
   * Delete a tenant
   */
  async deleteTenant(id: string, reason: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/admin/tenants/${id}`, {
        data: { reason }
      })
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete tenant')
    }
  }

  /**
   * Update tenant settings
   */
  async updateTenantSettings(id: string, settings: Partial<TenantSettings>): Promise<Tenant> {
    try {
      const response = await this.client.patch<ApiResponse<Tenant>>(`/tenants/${id}/settings`, settings)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update tenant settings API call failed, returning mock data for demo:', error.message)
      return this.getMockUpdatedTenant(id, { settings })
    }
  }

  /**
   * Switch to a different tenant
   */
  async switchTenant(tenantId: string): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>('/auth/switch-tenant', { tenantId })
      handleApiResponse(response)
      
      // Store current tenant context
      localStorage.setItem('currentTenantId', tenantId)
    } catch (error: any) {
      console.warn('Switch tenant API call failed, using mock switch for demo:', error.message)
      
      // Mock switch for demo
      const tenant = await this.getTenant(tenantId)
      if (tenant.status !== 'active') {
        throw new Error('Cannot switch to inactive tenant')
      }
      localStorage.setItem('currentTenantId', tenantId)
    }
  }

  /**
   * Get current tenant context
   */
  async getCurrentTenantContext(): Promise<TenantSwitchContext> {
    try {
      const response = await this.client.get<ApiResponse<TenantSwitchContext>>('/tenants/context')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get tenant context API call failed, returning mock data for demo:', error.message)
      return this.getMockTenantContext()
    }
  }

  /**
   * Invite user to tenant
   */
  async inviteUserToTenant(tenantId: string, email: string, role: string): Promise<TenantInvitation> {
    try {
      const response = await this.client.post<ApiResponse<TenantInvitation>>(
        `/tenants/${tenantId}/invitations`,
        { email, role }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Invite user API call failed, returning mock data for demo:', error.message)
      return this.getMockInvitation(tenantId, email, role)
    }
  }

  /**
   * Get tenant invitations
   */
  async getTenantInvitations(tenantId: string): Promise<TenantInvitation[]> {
    try {
      const response = await this.client.get<ApiResponse<TenantInvitation[]>>(`/tenants/${tenantId}/invitations`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get invitations API call failed, returning mock data for demo:', error.message)
      return this.getMockInvitations(tenantId)
    }
  }

  /**
   * Accept tenant invitation
   */
  async acceptInvitation(invitationId: string): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`/invitations/${invitationId}/accept`)
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Accept invitation API call failed, using mock for demo:', error.message)
      // Mock acceptance for demo
    }
  }

  /**
   * Resend tenant invitation
   */
  async resendInvitation(invitationId: string): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`/invitations/${invitationId}/resend`)
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Resend invitation API call failed, using mock for demo:', error.message)
      // Mock resend for demo
    }
  }

  /**
   * Cancel tenant invitation
   */
  async cancelInvitation(invitationId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/invitations/${invitationId}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to cancel invitation')
    }
  }

  /**
   * Get tenant usage metrics
   */
  async getTenantUsageMetrics(tenantId: string, period: 'day' | 'week' | 'month' | 'year' = 'month'): Promise<TenantUsageMetrics> {
    try {
      const response = await this.client.get<ApiResponse<TenantUsageMetrics>>(
        `/tenants/${tenantId}/metrics?period=${period}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get tenant metrics API call failed, returning mock data for demo:', error.message)
      return this.getMockUsageMetrics(tenantId, period)
    }
  }

  /**
   * Reset all data for a tenant while preserving the tenant record.
   * Migrated 2026-06-09 from POST /:id/reset (deprecated, sunsets 2026-08-11)
   * to PATCH /:id { action:"reset", ... } per
   * docs/proposals/api-simplification/patch-on-action-migration-tenant-admin-actions.md.
   */
  async resetTenantData(tenantId: string, reason: string, confirmation: string): Promise<TenantResetResult> {
    const response = await this.client.patch<ApiResponse<TenantResetResult>>(
      `/admin/tenants/${tenantId}`,
      { action: 'reset', reason, confirmation }
    )
    return handleApiResponse<TenantResetResult>(response)
  }

  /**
   * Upgrade tenant plan
   */
  async upgradeTenantPlan(tenantId: string, newPlan: 'starter' | 'professional' | 'enterprise'): Promise<Tenant> {
    try {
      const response = await this.client.post<ApiResponse<Tenant>>(
        `/tenants/${tenantId}/upgrade`,
        { plan: newPlan }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upgrade plan API call failed, returning mock data for demo:', error.message)
      return this.getMockUpdatedTenant(tenantId, { status: 'active' })
    }
  }

  // Mock data methods for demo purposes
  private getMockTenants(filters?: any): TenantListResponse {
    const mockTenants = this.getAllMockTenants()
    
    let filtered = mockTenants
    if (filters?.status) {
      filtered = filtered.filter(t => t.status === filters.status)
    }
    if (filters?.plan) {
      filtered = filtered.filter(t => t.plan === filters.plan)
    }
    if (filters?.search) {
      const search = filters.search.toLowerCase()
      filtered = filtered.filter(t => 
        matchesSearch(t.name, search) ||
        matchesSearch(t.domain, search)
      )
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      tenants: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockTenant(id: string): Tenant {
    const tenants = this.getAllMockTenants()
    const tenant = tenants.find(t => t.id === id)
    if (!tenant) {
      throw new Error('Tenant not found')
    }
    return tenant
  }

  private getMockCreatedTenant(data: CreateTenantRequest): Tenant {
    return {
      id: `tenant-${Date.now()}`,
      name: data.name,
      domain: data.domain,
      status: 'pending',
      plan: data.plan,
      settings: this.getDefaultSettings(data.plan),
      stats: {
        userCount: 1,
        propertyCount: 0,
        activeSessionCount: 0,
        storageUsed: 0,
        storageLimit: data.plan === 'starter' ? 1 : data.plan === 'professional' ? 10 : 50,
        lastActivity: new Date().toISOString()
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockUpdatedTenant(id: string, data: UpdateTenantRequest): Tenant {
    const tenant = this.getMockTenant(id)
    return {
      ...tenant,
      ...data,
      settings: data.settings ? { ...tenant.settings, ...data.settings } : tenant.settings,
      updatedAt: new Date().toISOString()
    }
  }

  private getMockTenantContext(): TenantSwitchContext {
    const tenants = this.getAllMockTenants()
    const currentTenantId = localStorage.getItem('currentTenantId') || 'demo-tenant'
    const currentTenant = tenants.find(t => t.id === currentTenantId) || tenants[0]
    
    return {
      currentTenant,
      availableTenants: tenants.filter(t => t.status === 'active'),
      canSwitchTenant: true
    }
  }

  private getMockInvitation(tenantId: string, email: string, role: string): TenantInvitation {
    return {
      id: `inv-${Date.now()}`,
      tenantId,
      email,
      role,
      status: 'pending',
      createdAt: new Date().toISOString(),
      expiresAt: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString(),
      invitedBy: 'current-user'
    }
  }

  private getMockInvitations(tenantId: string): TenantInvitation[] {
    return [
      {
        id: 'inv-1',
        tenantId,
        email: 'newuser@example.com',
        role: 'property_manager',
        status: 'pending',
        createdAt: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        expiresAt: new Date(Date.now() + 5 * 24 * 60 * 60 * 1000).toISOString(),
        invitedBy: 'demo-user'
      }
    ]
  }

  private getMockUsageMetrics(tenantId: string, period: string): TenantUsageMetrics {
    return {
      period,
      users: {
        active: 12,
        total: 25,
        growth: 8.5
      },
      properties: {
        active: 45,
        total: 68,
        growth: 12.3
      },
      storage: {
        used: 2.1,
        limit: 10,
        percentage: 21
      },
      sessions: {
        current: 3,
        peak: 15,
        average: 8
      }
    }
  }

  private getDefaultSettings(plan: string): TenantSettings {
    return {
      branding: {
        primaryColor: '#3B82F6',
        secondaryColor: '#1E40AF',
        logo: '',
        customCss: ''
      },
      features: {
        maxUsers: plan === 'starter' ? 10 : plan === 'professional' ? 50 : 200,
        maxProperties: plan === 'starter' ? 100 : plan === 'professional' ? 1000 : 5000,
        analyticsEnabled: plan !== 'starter',
        maintenanceModule: plan !== 'starter',
        financialModule: true,
        reportsModule: plan !== 'starter'
      },
      security: {
        sessionTimeout: 3600,
        passwordPolicy: {
          minLength: 8,
          requireUppercase: true,
          requireLowercase: true,
          requireNumbers: true,
          requireSpecialChars: plan === 'enterprise'
        },
        twoFactorRequired: plan === 'enterprise',
        ipWhitelist: []
      }
    }
  }

  private getAllMockTenants(): Tenant[] {
    return [
      {
        id: 'demo-tenant',
        name: 'Demo Organization',
        domain: 'demo.maagi.com',
        status: 'active',
        plan: 'professional',
        settings: this.getDefaultSettings('professional'),
        stats: {
          userCount: 12,
          propertyCount: 45,
          activeSessionCount: 3,
          storageUsed: 2.1,
          storageLimit: 10,
          lastActivity: new Date().toISOString()
        },
        createdAt: '2024-01-15T10:00:00Z',
        updatedAt: new Date().toISOString()
      },
      {
        id: 'tech-corp',
        name: 'Tech Corp Real Estate',
        domain: 'techcorp.maagi.com',
        status: 'active',
        plan: 'enterprise',
        settings: this.getDefaultSettings('enterprise'),
        stats: {
          userCount: 85,
          propertyCount: 234,
          activeSessionCount: 12,
          storageUsed: 7.8,
          storageLimit: 50,
          lastActivity: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString()
        },
        createdAt: '2023-11-20T14:30:00Z',
        updatedAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString()
      }
    ]
  }

  /**
   * Create tenant using express flow
   */
  async createTenantExpress(data: ExpressTenantRequest): Promise<ExpressTenantResponse> {
    try {
      const response = await this.client.post<ApiResponse<ExpressTenantResponse>>(
        '/tenants/express',
        data
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Express tenant creation API call failed, returning mock data for demo:', error.message)
      return this.getMockExpressTenantResponse(data)
    }
  }

  /**
   * Get available tenant templates
   */
  async getTenantTemplates(): Promise<TenantTemplate[]> {
    try {
      const response = await this.client.get<ApiResponse<TenantTemplate[]>>('/tenants/templates')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get tenant templates API call failed, returning mock data for demo:', error.message)
      return this.getMockTenantTemplates()
    }
  }

  private getMockExpressTenantResponse(data: ExpressTenantRequest): ExpressTenantResponse {
    const tenantId = `tenant-${Date.now()}`
    const domain = data.domain || data.organization_name.toLowerCase().replace(/[^a-z0-9]/g, '-')

    return {
      tenant_id: tenantId,
      organization_name: data.organization_name,
      domain: domain,
      admin_email: data.admin_email,
      status: 'onboarding',
      login_url: `https://${domain}.maagi.com`,
      setup_progress: {
        step: 'complete',
        progress: 100,
        message: 'Tenant created successfully',
        estimated_ms: 2500
      },
      created_at: new Date().toISOString(),
      subscription: {
        plan_id: data.plan_type,
        plan_name: data.plan_type === 'starter' ? 'Starter Plan' :
                   data.plan_type === 'pro' ? 'Professional Plan' : 'Enterprise Plan',
        status: 'trial',
        start_date: new Date().toISOString(),
        auto_renew: true,
        max_users: data.plan_type === 'starter' ? 10 : data.plan_type === 'pro' ? 50 : -1,
        max_properties: data.plan_type === 'starter' ? 50 : data.plan_type === 'pro' ? 500 : -1
      },
      features: this.getMockTemplateFeatures(data.template)
    }
  }

  private getMockTenantTemplates(): TenantTemplate[] {
    return [
      {
        id: 'real-estate',
        name: 'Real Estate Agency',
        description: 'Complete setup for real estate agencies with sales and rental operations',
        agency_type: 'independent_agency',
        features: [
          'Property listings management',
          'Client relationship tools',
          'Transaction tracking',
          'Marketing automation',
          'Commission management'
        ],
        limits: {
          max_users: 25,
          max_properties: 500
        },
        recommended: true
      },
      {
        id: 'property-owner',
        name: 'Property Owner',
        description: 'Optimized for individual property owners managing their portfolios',
        agency_type: 'independent_agency',
        features: [
          'Portfolio management',
          'Rental income tracking',
          'Maintenance scheduling',
          'Tenant communications',
          'Financial reporting'
        ],
        limits: {
          max_users: 5,
          max_properties: 100
        },
        recommended: false
      },
      {
        id: 'management',
        name: 'Property Management Company',
        description: 'Designed for property management companies handling multiple clients',
        agency_type: 'brokerage',
        features: [
          'Multi-client management',
          'Bulk operations',
          'Advanced reporting',
          'Vendor management',
          'Compliance tracking'
        ],
        limits: {
          max_users: 50,
          max_properties: 1000
        },
        recommended: false
      },
      {
        id: 'custom',
        name: 'Custom Setup',
        description: 'Blank setup allowing full customization',
        agency_type: 'independent_agency',
        features: [
          'Empty configuration',
          'Manual feature selection',
          'Custom role definitions',
          'Flexible workflows',
          'Tailored permissions'
        ],
        limits: {
          max_users: 10,
          max_properties: 50
        },
        recommended: false
      }
    ]
  }

  private getMockTemplateFeatures(template?: string): string[] {
    const features = {
      'real-estate': [
        'Property listings management',
        'Client relationship tools',
        'Transaction tracking',
        'Marketing automation',
        'Commission management'
      ],
      'property-owner': [
        'Portfolio management',
        'Rental income tracking',
        'Maintenance scheduling',
        'Tenant communications',
        'Financial reporting'
      ],
      'management': [
        'Multi-client management',
        'Bulk operations',
        'Advanced reporting',
        'Vendor management',
        'Compliance tracking'
      ]
    }

    return features[template as keyof typeof features] || [
      'Basic property management',
      'User management',
      'Essential reporting'
    ]
  }

  // Phase 2: Advanced Tenant Management - Bulk Operations

  /**
   * Suspend a tenant.
   * Migrated 2026-06-09 to PATCH /:id { action:"suspend", reason } —
   * legacy POST /:id/suspend deprecated, sunsets 2026-08-11.
   */
  async suspendTenant(tenantId: string, reason: string): Promise<void> {
    try {
      const response = await this.client.patch<ApiResponse<void>>(`/admin/tenants/${tenantId}`, {
        action: 'suspend',
        reason,
      })
      handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Suspend tenant API call failed for ${tenantId}, returning mock success for demo:`, error.message)
      // Mock successful suspension
      await new Promise(resolve => setTimeout(resolve, 500))
    }
  }

  /**
   * Activate a tenant.
   * Migrated 2026-06-09 to PATCH /:id { action:"activate" } —
   * legacy POST /:id/activate deprecated, sunsets 2026-08-11.
   */
  async activateTenant(tenantId: string): Promise<void> {
    try {
      const response = await this.client.patch<ApiResponse<void>>(`/admin/tenants/${tenantId}`, {
        action: 'activate',
      })
      handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Activate tenant API call failed for ${tenantId}, returning mock success for demo:`, error.message)
      // Mock successful activation
      await new Promise(resolve => setTimeout(resolve, 500))
    }
  }

  /**
   * Update tenant subscription
   */
  async updateTenantSubscription(tenantId: string, subscriptionData: any): Promise<void> {
    try {
      const response = await this.client.patch<ApiResponse<void>>(`/tenants/${tenantId}/subscription`, subscriptionData)
      handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Update subscription API call failed for ${tenantId}, returning mock success for demo:`, error.message)
      // Mock successful subscription update
      await new Promise(resolve => setTimeout(resolve, 800))
    }
  }

  /**
   * Export tenant data
   */
  async exportTenantData(tenantId: string, format: 'json' | 'csv' | 'xlsx' = 'json'): Promise<string> {
    try {
      const response = await this.client.get<string>(`/tenants/${tenantId}/export?format=${format}`, {
        responseType: 'blob'
      })
      return response.data
    } catch (error: any) {
      console.warn(`Export tenant data API call failed for ${tenantId}, returning mock URL for demo:`, error.message)
      // Mock export URL
      await new Promise(resolve => setTimeout(resolve, 1000))
      return `https://api.maagi.com/exports/tenant-${tenantId}-${Date.now()}.${format}`
    }
  }

  /**
   * Send notification to tenant
   */
  async sendTenantNotification(tenantId: string, notificationData: any): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`/tenants/${tenantId}/notification`, notificationData)
      handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Send notification API call failed for ${tenantId}, returning mock success for demo:`, error.message)
      // Mock successful notification
      await new Promise(resolve => setTimeout(resolve, 300))
    }
  }

  /**
   * Reset tenant admin password
   */
  async resetTenantAdminPassword(tenantId: string): Promise<{ temporaryPassword: string }> {
    try {
      const response = await this.client.post<ApiResponse<{ temporaryPassword: string }>>(`/tenants/${tenantId}/reset-password`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Reset password API call failed for ${tenantId}, returning mock password for demo:`, error.message)
      // Mock temporary password
      await new Promise(resolve => setTimeout(resolve, 600))
      return {
        temporaryPassword: `temp_${Math.random().toString(36).substring(2, 15)}`
      }
    }
  }

  /**
   * Get tenant health metrics
   */
  async getTenantHealthMetrics(tenantId: string): Promise<TenantHealthMetrics> {
    try {
      const response = await this.client.get<ApiResponse<TenantHealthMetrics>>(`/tenants/${tenantId}/health`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Get health metrics API call failed for ${tenantId}, returning mock data for demo:`, error.message)
      return this.getMockHealthMetrics(tenantId)
    }
  }

  /**
   * Get tenant analytics data
   */
  async getTenantAnalytics(tenantId: string, period: string = '30d'): Promise<TenantAnalytics> {
    try {
      const response = await this.client.get<ApiResponse<TenantAnalytics>>(`/tenants/${tenantId}/analytics?period=${period}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn(`Get analytics API call failed for ${tenantId}, returning mock data for demo:`, error.message)
      return this.getMockAnalytics(tenantId, period)
    }
  }

  private getMockHealthMetrics(tenantId: string): TenantHealthMetrics {
    const baseScore = Math.floor(Math.random() * 30) + 70 // Score between 70-100
    return {
      tenantId,
      overallScore: baseScore,
      lastUpdated: new Date().toISOString(),
      metrics: {
        systemPerformance: {
          score: baseScore + Math.floor(Math.random() * 10) - 5,
          responseTime: Math.floor(Math.random() * 200) + 100,
          uptime: 99.5 + Math.random() * 0.5,
          errorRate: Math.random() * 0.1
        },
        userEngagement: {
          score: baseScore + Math.floor(Math.random() * 10) - 5,
          activeUsers: Math.floor(Math.random() * 50) + 10,
          sessionDuration: Math.floor(Math.random() * 30) + 15,
          featureAdoption: Math.random() * 0.4 + 0.6
        },
        dataQuality: {
          score: baseScore + Math.floor(Math.random() * 10) - 5,
          completeness: Math.random() * 0.2 + 0.8,
          accuracy: Math.random() * 0.1 + 0.9,
          consistency: Math.random() * 0.15 + 0.85
        },
        security: {
          score: baseScore + Math.floor(Math.random() * 10) - 5,
          vulnerabilities: Math.floor(Math.random() * 3),
          patchLevel: Math.random() * 0.1 + 0.9,
          compliance: Math.random() * 0.05 + 0.95
        }
      },
      alerts: [
        {
          severity: 'warning',
          type: 'performance',
          message: 'Response time increased by 15% in the last 24 hours',
          timestamp: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString()
        }
      ],
      recommendations: [
        'Consider upgrading to a higher plan for better performance',
        'Enable two-factor authentication for enhanced security',
        'Complete missing property information to improve data quality'
      ]
    }
  }

  private getMockAnalytics(tenantId: string, period: string): TenantAnalytics {
    const days = period === '7d' ? 7 : period === '30d' ? 30 : 90
    const dataPoints = []

    for (let i = days - 1; i >= 0; i--) {
      const date = new Date(Date.now() - i * 24 * 60 * 60 * 1000)
      dataPoints.push({
        date: date.toISOString().split('T')[0],
        users: Math.floor(Math.random() * 20) + 10,
        sessions: Math.floor(Math.random() * 50) + 25,
        properties: Math.floor(Math.random() * 5) + 100,
        revenue: Math.floor(Math.random() * 1000) + 500
      })
    }

    return {
      tenantId,
      period,
      summary: {
        totalUsers: dataPoints.reduce((sum, d) => sum + d.users, 0),
        totalSessions: dataPoints.reduce((sum, d) => sum + d.sessions, 0),
        totalProperties: dataPoints[dataPoints.length - 1].properties,
        totalRevenue: dataPoints.reduce((sum, d) => sum + d.revenue, 0),
        growthRate: (Math.random() * 0.2 - 0.1) * 100 // -10% to +10%
      },
      timeSeries: dataPoints,
      topFeatures: [
        { name: 'Property Management', usage: Math.random() * 0.3 + 0.7 },
        { name: 'Financial Reports', usage: Math.random() * 0.4 + 0.5 },
        { name: 'Tenant Communication', usage: Math.random() * 0.3 + 0.4 },
        { name: 'Maintenance Tracking', usage: Math.random() * 0.5 + 0.3 }
      ],
      userDistribution: {
        admins: Math.floor(Math.random() * 5) + 2,
        managers: Math.floor(Math.random() * 10) + 5,
        agents: Math.floor(Math.random() * 15) + 10,
        viewers: Math.floor(Math.random() * 20) + 5
      }
    }
  }
}

// Define new types for express tenant creation
export interface ExpressTenantRequest {
  organization_name: string
  admin_email: string
  plan_type: 'starter' | 'pro' | 'enterprise'
  template?: 'real-estate' | 'property-owner' | 'management' | 'custom'
  domain?: string
  agency_type?: 'independent_agency' | 'franchise' | 'network' | 'brokerage'
  timezone?: string
  currency?: string
  language?: 'fr' | 'en'
  /** ISO 3166-1 alpha-2 (e.g. CI): selects the country's settings; set once. */
  country?: string
}

export interface ExpressTenantResponse {
  tenant_id: string
  organization_name: string
  domain: string
  admin_email: string
  status: string
  login_url: string
  setup_progress: {
    step: string
    progress: number
    message: string
    estimated_ms: number
  }
  created_at: string
  subscription: {
    plan_id: string
    plan_name: string
    status: string
    start_date: string
    end_date?: string
    auto_renew: boolean
    max_users: number
    max_properties: number
  }
  features: string[]
}

export interface TenantTemplate {
  id: string
  name: string
  description: string
  agency_type: string
  features: string[]
  limits: {
    max_users: number
    max_properties: number
  }
  recommended: boolean
}

// Phase 2: Advanced Analytics and Health Monitoring Types
export interface TenantHealthMetrics {
  tenantId: string
  overallScore: number
  lastUpdated: string
  metrics: {
    systemPerformance: {
      score: number
      responseTime: number
      uptime: number
      errorRate: number
    }
    userEngagement: {
      score: number
      activeUsers: number
      sessionDuration: number
      featureAdoption: number
    }
    dataQuality: {
      score: number
      completeness: number
      accuracy: number
      consistency: number
    }
    security: {
      score: number
      vulnerabilities: number
      patchLevel: number
      compliance: number
    }
  }
  alerts: Array<{
    severity: 'critical' | 'warning' | 'info'
    type: string
    message: string
    timestamp: string
  }>
  recommendations: string[]
}

export interface TenantAnalytics {
  tenantId: string
  period: string
  summary: {
    totalUsers: number
    totalSessions: number
    totalProperties: number
    totalRevenue: number
    growthRate: number
  }
  timeSeries: Array<{
    date: string
    users: number
    sessions: number
    properties: number
    revenue: number
  }>
  topFeatures: Array<{
    name: string
    usage: number
  }>
  userDistribution: {
    admins: number
    managers: number
    agents: number
    viewers: number
  }
}

export const tenantApi = new TenantApiService()

// Named alias used by components that import { tenantApiService }
export const tenantApiService = tenantApi

// Legacy compatibility - keep static interface for backward compatibility
export const TenantService = {
  getTenants: () => tenantApi.getTenants(),
  getTenant: (id: string) => tenantApi.getTenant(id),
  createTenant: (data: CreateTenantRequest) => tenantApi.createTenant(data),
  createTenantExpress: (data: ExpressTenantRequest) => tenantApi.createTenantExpress(data),
  getTenantTemplates: () => tenantApi.getTenantTemplates(),
  updateTenant: (id: string, data: UpdateTenantRequest) => tenantApi.updateTenant(id, data),
  deleteTenant: (id: string, reason: string) => tenantApi.deleteTenant(id, reason),
  suspendTenant: (id: string, reason: string) => tenantApi.suspendTenant(id, reason),
  switchTenant: (tenantId: string) => tenantApi.switchTenant(tenantId),
  getCurrentTenantContext: () => tenantApi.getCurrentTenantContext(),
  inviteUserToTenant: (tenantId: string, email: string, role: string) =>
    tenantApi.inviteUserToTenant(tenantId, email, role),
  getTenantInvitations: (tenantId: string) => tenantApi.getTenantInvitations(tenantId),
  acceptInvitation: (invitationId: string) => tenantApi.acceptInvitation(invitationId),
  resendInvitation: (invitationId: string) => tenantApi.resendInvitation(invitationId)
}

// Export the service instance with proper typing
export function useTenantApiService() {
  return tenantApi
}