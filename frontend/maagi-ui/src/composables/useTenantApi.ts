import { computed } from 'vue'
import { useTenantStore } from '@/stores/tenant'

/**
 * Composable for making tenant-aware API calls
 * Automatically includes tenant context in API requests
 */
export function useTenantApi() {
  const tenantStore = useTenantStore()

  // Get tenant-specific headers for API requests
  const getTenantHeaders = computed(() => {
    const headers: Record<string, string> = {}
    
    if (tenantStore.tenantId) {
      headers['X-Tenant-ID'] = tenantStore.tenantId
    }
    
    if (tenantStore.tenantDomain) {
      headers['X-Tenant-Domain'] = tenantStore.tenantDomain
    }
    
    return headers
  })

  // Create tenant-scoped URL
  const getTenantUrl = (path: string): string => {
    // In a real multi-tenant app, you might use subdomain routing
    // e.g., https://tenant1.app.com/api/properties
    // or path-based routing: https://app.com/api/tenants/tenant1/properties
    
    const baseUrl = import.meta.env.VITE_API_BASE_URL || '/api'
    
    if (tenantStore.tenantId && tenantStore.tenantId !== 'demo-tenant') {
      return `${baseUrl}/tenants/${tenantStore.tenantId}${path}`
    }
    
    // Default to regular API path for demo tenant
    return `${baseUrl}${path}`
  }

  // Tenant-aware fetch wrapper
  const tenantFetch = async (path: string, options: RequestInit = {}): Promise<Response> => {
    const url = getTenantUrl(path)
    const headers = {
      'Content-Type': 'application/json',
      ...getTenantHeaders.value,
      ...options.headers
    }

    const response = await fetch(url, {
      ...options,
      headers
    })

    // Handle tenant-specific errors
    if (response.status === 403 && response.headers.get('X-Tenant-Error')) {
      const error = new Error('Tenant access denied')
      ;(error as any).tenantError = true
      throw error
    }

    if (response.status === 404 && response.headers.get('X-Tenant-Not-Found')) {
      const error = new Error('Tenant not found or inactive')
      ;(error as any).tenantNotFound = true
      throw error
    }

    return response
  }

  // Check if current user can access specific tenant features
  const canAccessFeature = (feature: string): boolean => {
    if (!tenantStore.currentTenant) return false

    const features = tenantStore.currentTenant.settings.features
    
    switch (feature) {
      case 'analytics':
        return features.analyticsEnabled
      case 'maintenance':
        return features.maintenanceModule
      case 'financial':
        return features.financialModule
      case 'reports':
        return features.reportsModule
      default:
        return true
    }
  }

  // Check if tenant has reached feature limits
  const checkFeatureLimit = (feature: 'users' | 'properties', current: number): boolean => {
    if (!tenantStore.currentTenant) return false

    const limits = tenantStore.currentTenant.settings.features
    
    switch (feature) {
      case 'users':
        return current < limits.maxUsers
      case 'properties':
        return current < limits.maxProperties
      default:
        return true
    }
  }

  // Get feature usage percentage
  const getFeatureUsage = (feature: 'users' | 'properties' | 'storage'): number => {
    if (!tenantStore.currentTenant) return 0

    const stats = tenantStore.currentTenant.stats
    const limits = tenantStore.currentTenant.settings.features

    switch (feature) {
      case 'users':
        return Math.min((stats.userCount / limits.maxUsers) * 100, 100)
      case 'properties':
        return Math.min((stats.propertyCount / limits.maxProperties) * 100, 100)
      case 'storage':
        return Math.min((stats.storageUsed / stats.storageLimit) * 100, 100)
      default:
        return 0
    }
  }

  // Tenant-scoped local storage keys
  const getTenantStorageKey = (key: string): string => {
    if (tenantStore.tenantId) {
      return `${tenantStore.tenantId}:${key}`
    }
    return key
  }

  // Tenant-scoped local storage operations
  const setTenantStorage = (key: string, value: any): void => {
    const tenantKey = getTenantStorageKey(key)
    localStorage.setItem(tenantKey, JSON.stringify(value))
  }

  const getTenantStorage = (key: string): any => {
    const tenantKey = getTenantStorageKey(key)
    const value = localStorage.getItem(tenantKey)
    return value ? JSON.parse(value) : null
  }

  const removeTenantStorage = (key: string): void => {
    const tenantKey = getTenantStorageKey(key)
    localStorage.removeItem(tenantKey)
  }

  // Clear all tenant-specific storage
  const clearTenantStorage = (): void => {
    if (!tenantStore.tenantId) return

    const prefix = `${tenantStore.tenantId}:`
    const keysToRemove: string[] = []

    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i)
      if (key && key.startsWith(prefix)) {
        keysToRemove.push(key)
      }
    }

    keysToRemove.forEach(key => localStorage.removeItem(key))
  }

  return {
    // API helpers
    getTenantHeaders,
    getTenantUrl,
    tenantFetch,
    
    // Feature access
    canAccessFeature,
    checkFeatureLimit,
    getFeatureUsage,
    
    // Storage helpers
    getTenantStorageKey,
    setTenantStorage,
    getTenantStorage,
    removeTenantStorage,
    clearTenantStorage,
    
    // Tenant info
    tenantId: computed(() => tenantStore.tenantId),
    tenantName: computed(() => tenantStore.tenantName),
    tenantPlan: computed(() => tenantStore.tenantPlan),
    tenantFeatures: computed(() => tenantStore.tenantFeatures)
  }
}