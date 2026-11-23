import { defineStore } from 'pinia'
import { ref, computed, readonly } from 'vue'
import type { Tenant, TenantSwitchContext } from '@/features/tenants/types/tenant'
import { TenantService } from '@/features/tenants/services/tenantService'
import { tenantApi } from '@/services/tenantApi'
import { authApi } from '@/services/authApi'

export const useTenantStore = defineStore('tenant', () => {
  // State
  const currentTenant = ref<Tenant | null>(null)
  const availableTenants = ref<Tenant[]>([])
  const isLoading = ref(false)
  const canSwitchTenant = ref(false)
  const companyCountry = ref('')
  const tenantSwitchKey = ref(0) // Incremented on switch to force component remount

  // Getters
  const tenantName = computed(() => currentTenant.value?.name || 'Unknown Tenant')
  const tenantDomain = computed(() => currentTenant.value?.domain || '')
  const tenantId = computed(() => currentTenant.value?.id || '')
  const tenantPlan = computed(() => currentTenant.value?.plan || 'starter')
  const tenantStatus = computed(() => currentTenant.value?.status || 'pending')
  
  const tenantCurrency = computed(() => currentTenant.value?.settings?.currency || 'XOF')

  const tenantBranding = computed(() => ({
    primaryColor: currentTenant.value?.settings.branding.primaryColor || '#3B82F6',
    secondaryColor: currentTenant.value?.settings.branding.secondaryColor || '#1E40AF',
    logo: currentTenant.value?.settings.branding.logo || '',
    customCss: currentTenant.value?.settings.branding.customCss || ''
  }))

  const tenantFeatures = computed(() => ({
    maxUsers: currentTenant.value?.settings.features.maxUsers || 10,
    maxProperties: currentTenant.value?.settings.features.maxProperties || 100,
    analyticsEnabled: currentTenant.value?.settings.features.analyticsEnabled || false,
    maintenanceModule: currentTenant.value?.settings.features.maintenanceModule || false,
    financialModule: currentTenant.value?.settings.features.financialModule || true,
    reportsModule: currentTenant.value?.settings.features.reportsModule || false
  }))

  const tenantSecurity = computed(() => ({
    sessionTimeout: currentTenant.value?.settings.security.sessionTimeout || 3600,
    twoFactorRequired: currentTenant.value?.settings.security.twoFactorRequired || false,
    passwordPolicy: currentTenant.value?.settings.security.passwordPolicy || {
      minLength: 8,
      requireUppercase: true,
      requireLowercase: true,
      requireNumbers: true,
      requireSpecialChars: false
    },
    ipWhitelist: currentTenant.value?.settings.security.ipWhitelist || []
  }))

  // Actions
  async function loadTenantContext(): Promise<void> {
    isLoading.value = true
    try {
      const context: TenantSwitchContext = await TenantService.getCurrentTenantContext()
      currentTenant.value = context.currentTenant || null
      availableTenants.value = context.availableTenants
      canSwitchTenant.value = context.canSwitchTenant

      // Fetch real tenant data for company info (country, etc.)
      try {
        const realTenant = await tenantApi.getCurrentTenant()
        if (realTenant.company_info?.address?.country) {
          companyCountry.value = realTenant.company_info.address.country
        }
      } catch {
        // Non-critical — companyCountry stays empty
      }

      // Fetch available tenants from auth API (multi-tenant users + system admins)
      try {
        const authTenants = await authApi.getAvailableTenants()
        if (authTenants.tenants && authTenants.tenants.length > 1) {
          // User has access to multiple tenants — enable switching
          canSwitchTenant.value = true

          // Convert auth API tenant list to full Tenant objects for the switcher
          const tenantObjects: Tenant[] = authTenants.tenants.map(t => ({
            id: t.tenant_id,
            name: t.name || 'Unnamed Organization',
            domain: '',
            status: 'active' as const,
            plan: 'professional' as const,
            settings: {
              currency: 'XOF',
              timeZone: 'Africa/Abidjan',
              branding: { primaryColor: '#3B82F6', secondaryColor: '#1E40AF', logo: '', customCss: '' },
              features: { maxUsers: 50, maxProperties: 1000, analyticsEnabled: true, maintenanceModule: true, financialModule: true, reportsModule: true, hasApiAccess: false, hasAdvancedReporting: false, hasCustomBranding: false },
              billing: { address: { street: '', city: '', state: '', postalCode: '', country: '' }, taxId: '', billingEmail: '' },
              security: { sessionTimeout: 3600, passwordPolicy: { minLength: 8, requireUppercase: true, requireLowercase: true, requireNumbers: true, requireSpecialChars: false }, twoFactorRequired: false, ipWhitelist: [] }
            },
            stats: { userCount: 0, propertyCount: 0, activeSessionCount: 0, storageUsed: 0, storageLimit: 10, lastActivity: new Date().toISOString() },
            createdAt: new Date().toISOString(),
            updatedAt: new Date().toISOString()
          }))

          availableTenants.value = tenantObjects

          // Update current tenant name from the auth response if it's the primary
          const currentId = currentTenant.value?.id
          const matchingTenant = tenantObjects.find(t => t.id === currentId)
          if (matchingTenant && currentTenant.value) {
            currentTenant.value = { ...currentTenant.value, name: matchingTenant.name }
          }
        }
      } catch {
        // Non-critical — multi-tenant switching just won't be available
      }
    } catch (error) {
      console.error('Failed to load tenant context:', error)
      // Set defaults for demo
      currentTenant.value = null
      availableTenants.value = []
      canSwitchTenant.value = false
    } finally {
      isLoading.value = false
    }
  }

  async function switchTenant(targetTenantId: string): Promise<{ ui_profile: string; tenant_name: string }> {
    isLoading.value = true
    try {
      // Call the auth API to switch tenant — returns new JWT
      const result = await authApi.switchTenant(targetTenantId)

      // Persist tenant info for next login auto-selection
      if (result.tenant_name) {
        localStorage.setItem('maagi_tenant_name', result.tenant_name)
      }
      if (result.current_tenant_id) {
        localStorage.setItem('maagi_last_tenant_id', result.current_tenant_id)
      }

      // Update the current tenant immediately from the switch response
      setTenantNameFromLogin(result.tenant_name || '', result.current_tenant_id || '')

      // Reload tenant context to reflect new tenant (available tenants list, etc.)
      await loadTenantContext()

      // Apply tenant branding
      applyTenantBranding()

      // Reload user context to pick up new JWT claims (roles, permissions)
      try {
        const { useAuthStore } = await import('@/stores/auth')
        const authStore = useAuthStore()
        await authStore.fetchCurrentUser()
      } catch {
        // Non-critical — user data will refresh on next navigation
      }

      // Bump the switch key so <RouterView :key> forces a full remount
      tenantSwitchKey.value++

      return { ui_profile: result.ui_profile || '', tenant_name: result.tenant_name || '' }
    } catch (error) {
      console.error('Failed to switch tenant:', error)
      throw error
    } finally {
      isLoading.value = false
    }
  }

  function applyTenantBranding(): void {
    if (!currentTenant.value) return

    const branding = currentTenant.value.settings.branding
    
    // Apply CSS custom properties for tenant branding
    const root = document.documentElement
    if (branding.primaryColor) {
      root.style.setProperty('--tenant-primary-color', branding.primaryColor)
    }
    if (branding.secondaryColor) {
      root.style.setProperty('--tenant-secondary-color', branding.secondaryColor)
    }

    // Apply custom CSS if provided
    if (branding.customCss) {
      let customStyleElement = document.getElementById('tenant-custom-styles')
      if (!customStyleElement) {
        customStyleElement = document.createElement('style')
        customStyleElement.id = 'tenant-custom-styles'
        document.head.appendChild(customStyleElement)
      }
      customStyleElement.textContent = branding.customCss
    }

    // Update page title if needed
    if (branding.logo || currentTenant.value.name) {
      const favicon = document.querySelector('link[rel="icon"]') as HTMLLinkElement
      if (favicon && branding.logo) {
        favicon.href = branding.logo
      }
    }
  }

  function hasFeature(feature: keyof typeof tenantFeatures.value): boolean {
    return tenantFeatures.value[feature] as boolean
  }

  function getFeatureLimit(feature: 'maxUsers' | 'maxProperties'): number {
    return tenantFeatures.value[feature]
  }

  function isFeatureEnabled(feature: 'analyticsEnabled' | 'maintenanceModule' | 'financialModule' | 'reportsModule'): boolean {
    return tenantFeatures.value[feature]
  }

  async function refreshCurrentTenant(): Promise<void> {
    if (!currentTenant.value?.id) return
    
    try {
      const updatedTenant = await TenantService.getTenant(currentTenant.value.id)
      if (updatedTenant) {
        currentTenant.value = updatedTenant
        applyTenantBranding()
      }
    } catch (error) {
      console.error('Failed to refresh current tenant:', error)
    }
  }

  // Set tenant name directly from login response (bypasses conversion chain)
  function setTenantNameFromLogin(name: string, tenantIdValue?: string): void {
    if (!name) return
    // Persist for page reloads
    localStorage.setItem('maagi_tenant_name', name)
    currentTenant.value = {
      id: tenantIdValue || currentTenant.value?.id || '',
      name,
      domain: currentTenant.value?.domain || '',
      status: 'active',
      plan: currentTenant.value?.plan || 'professional',
      settings: currentTenant.value?.settings || {
        currency: 'XOF',
        timeZone: 'Africa/Abidjan',
        branding: { primaryColor: '#3B82F6', secondaryColor: '#1E40AF', logo: '', customCss: '' },
        features: { maxUsers: 50, maxProperties: 1000, analyticsEnabled: true, maintenanceModule: true, financialModule: true, reportsModule: true, hasApiAccess: false, hasAdvancedReporting: false, hasCustomBranding: false },
        billing: { address: { street: '', city: '', state: '', postalCode: '', country: '' }, taxId: '', billingEmail: '' },
        security: { sessionTimeout: 3600, passwordPolicy: { minLength: 8, requireUppercase: true, requireLowercase: true, requireNumbers: true, requireSpecialChars: false }, twoFactorRequired: false, ipWhitelist: [] }
      },
      stats: currentTenant.value?.stats || { userCount: 0, propertyCount: 0, activeSessionCount: 0, storageUsed: 0, storageLimit: 10, lastActivity: new Date().toISOString() },
      createdAt: currentTenant.value?.createdAt || new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  // Initialize branding on store creation
  function initialize(): void {
    applyTenantBranding()
  }

  return {
    // State (readonly)
    currentTenant: readonly(currentTenant),
    availableTenants: readonly(availableTenants),
    isLoading: readonly(isLoading),
    canSwitchTenant: readonly(canSwitchTenant),
    
    // Getters
    tenantName,
    tenantDomain,
    tenantId,
    tenantPlan,
    tenantStatus,
    tenantCurrency,
    companyCountry: readonly(companyCountry),
    tenantBranding,
    tenantFeatures,
    tenantSecurity,
    tenantSwitchKey: readonly(tenantSwitchKey),
    
    // Actions
    loadTenantContext,
    switchTenant,
    applyTenantBranding,
    hasFeature,
    getFeatureLimit,
    isFeatureEnabled,
    refreshCurrentTenant,
    setTenantNameFromLogin,
    initialize
  }
})