import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { createApp } from 'vue'

// Mock the real-time metrics service
const mockRealTimeMetrics = {
  connect: vi.fn(),
  disconnect: vi.fn(),
  subscribe: vi.fn(() => vi.fn()), // Returns unsubscribe function
  getConnectionStatus: vi.fn(() => ({
    connected: true,
    lastUpdate: new Date(),
    retries: 0
  })),
  systemPerformance: {
    response_time: 142,
    uptime: 99.97,
    error_rate: 0.02,
    throughput: 1250,
    user_satisfaction: 4.8,
    active_sessions: 23
  }
}

vi.mock('../../services/realTimeMetricsService', () => ({
  useRealTimeMetrics: () => mockRealTimeMetrics
}))

// Mock the tenant API service
const mockTenantApi = {
  getTenants: vi.fn(),
  createTenantExpress: vi.fn(),
  getTenantTemplates: vi.fn()
}

vi.mock('../../services/tenantApiService', () => ({
  useTenantApiService: vi.fn(() => mockTenantApi)
}))

// Mock i18n
vi.mock('vue-i18n', () => ({
  useI18n: vi.fn(() => ({
    t: vi.fn((key: string) => key)
  }))
}))

// Import after mocks
import { useTenantOperationsService } from '../useTenantOperationsService'

describe('useTenantOperationsService', () => {
  let app: any
  let service: any

  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()

    // Create Vue app context for lifecycle hooks
    app = createApp({})
    app.runWithContext(() => {
      service = useTenantOperationsService()
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    if (app) {
      app.unmount()
    }
  })

  it('should initialize with default state', () => {
    expect(service.tenants.value).toEqual([])
    expect(service.loading.value).toBe(false)
    expect(service.error.value).toBe(null)
    expect(service.dashboardStats.value).toHaveLength(4)
    expect(service.performanceMetrics.value).toHaveLength(4)
  })

  it('should fetch tenants and update state', async () => {
    mockTenantApi.getTenants.mockResolvedValue({
      tenants: [
        { id: 't1', name: 'Tenant One', slug: 'one', status: 'active', created_at: '2025-01-01T00:00:00Z' },
        { id: 't2', name: 'Tenant Two', slug: 'two', status: 'pending', created_at: '2025-01-02T00:00:00Z' }
      ]
    })

    await service.fetchTenants()

    expect(mockTenantApi.getTenants).toHaveBeenCalled()
    expect(service.tenants.value).toHaveLength(2)
    expect(service.tenants.value[1].status).toBe('onboarding')
    expect(service.loading.value).toBe(false)
    expect(service.error.value).toBe(null)
  })

  it('should fetch dashboard stats', async () => {
    await service.fetchDashboardStats()

    // Should have default dashboard stats
    expect(service.dashboardStats.value).toHaveLength(4)
    expect(service.dashboardStats.value[0]).toMatchObject({
      name: expect.any(String),
      value: expect.any(String),
      change: expect.any(String),
      changeType: expect.any(String)
    })
  })

  it('should initialize real-time metrics service', async () => {
    // Mock disconnected status initially
    mockRealTimeMetrics.getConnectionStatus.mockReturnValue({
      connected: false,
      lastUpdate: null,
      retries: 0
    })

    await service.fetchPerformanceMetrics()

    expect(mockRealTimeMetrics.connect).toHaveBeenCalled()
    expect(mockRealTimeMetrics.subscribe).toHaveBeenCalledWith(
      'system_performance',
      expect.any(Function)
    )
  })

  it('should handle express tenant creation', async () => {
    const mockTenantData = {
      organizationName: 'Test Organization',
      adminEmail: 'admin@test.com',
      planType: 'pro',
      template: 'real-estate',
      agencyType: 'independent_agency',
      domain: 'test-org',
      preferredLanguage: 'en'
    }

    // Mock successful response
    const mockResponse = {
      tenant_id: 'new-tenant-id',
      organization_name: 'Test Organization',
      domain: 'test-org',
      status: 'active',
      admin_email: 'admin@test.com',
      subscription: {
        max_users: 50,
        plan_name: 'Professional'
      },
      created_at: '2025-01-01T00:00:00Z'
    }

    mockTenantApi.createTenantExpress.mockResolvedValue(mockResponse)

    const result = await service.createTenantExpress(mockTenantData)

    expect(result).toEqual(mockResponse)
    expect(service.tenants.value).toHaveLength(1) // Should add new tenant to list
    expect(service.tenants.value[0]).toMatchObject({
      id: 'new-tenant-id',
      name: 'Test Organization',
      domain: 'test-org',
      status: 'active',
      adminEmail: 'admin@test.com'
    })
  })

  it('should handle express tenant creation error', async () => {
    const mockTenantData = {
      organizationName: 'Test Organization',
      adminEmail: 'admin@test.com',
      planType: 'pro',
      template: 'real-estate',
      agencyType: 'independent_agency',
      domain: 'test-org',
      preferredLanguage: 'en'
    }

    const mockError = new Error('API Error')
    mockTenantApi.createTenantExpress.mockRejectedValue(mockError)

    await expect(service.createTenantExpress(mockTenantData)).rejects.toThrow('API Error')
    expect(service.error.value).toBe('tenant.errors.createFailed')
    expect(service.loading.value).toBe(false)
  })

  it('should fetch tenant templates', async () => {
    const mockTemplates = [
      {
        id: 'real-estate',
        name: 'Real Estate Agency',
        description: 'Complete setup for real estate agencies'
      }
    ]

    mockTenantApi.getTenantTemplates.mockResolvedValue(mockTemplates)

    const result = await service.getTenantTemplates()

    expect(result).toEqual(mockTemplates)
  })

  it('should refresh all data', async () => {
    // Test that refreshData calls the individual fetch methods
    await service.refreshData()

    // Since refreshData should call the individual methods internally,
    // we can test that the state gets updated correctly
    expect(service.tenants.value).toHaveLength(4) // Mock tenants
    expect(service.dashboardStats.value).toHaveLength(4) // Mock stats
    expect(service.performanceMetrics.value).toHaveLength(4) // Mock metrics
  })

  it('should properly cleanup on unmount', () => {
    // Call cleanup manually
    service.cleanup()

    expect(mockRealTimeMetrics.disconnect).toHaveBeenCalled()
  })

  it('should update performance metrics from real-time data', async () => {
    const service = useTenantOperationsService()

    await service.fetchPerformanceMetrics()

    // Performance metrics should be updated with real-time data
    expect(service.performanceMetrics.value[0]).toMatchObject({
      name: expect.any(String),
      value: '142ms', // From mocked system performance
      score: expect.any(Number)
    })

    expect(service.performanceMetrics.value[1]).toMatchObject({
      name: expect.any(String),
      value: '99.97%', // From mocked system performance
      score: expect.any(Number)
    })
  })

  it('should handle real-time metrics connection status', async () => {
    // Mock disconnected status
    vi.mocked(mockRealTimeMetrics.getConnectionStatus).mockReturnValue({
      connected: false,
      lastUpdate: null,
      retries: 0
    })

    await service.fetchPerformanceMetrics()

    // Should attempt to connect when not connected
    expect(mockRealTimeMetrics.connect).toHaveBeenCalled()
  })
})