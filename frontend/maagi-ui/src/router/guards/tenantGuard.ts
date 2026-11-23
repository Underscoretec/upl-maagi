import type { RouteLocationNormalized, NavigationGuardNext } from 'vue-router'
import { useTenantStore } from '@/stores/tenant'
import { useAuthStore } from '@/stores/auth'

/**
 * Navigation guard to ensure tenant context is properly loaded
 */
export async function tenantGuard(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext
) {
  const tenantStore = useTenantStore()
  const authStore = useAuthStore()

  // Skip tenant checks for auth and onboarding routes
  const skipRoutes = [
    // Auth routes
    'login',
    'register',
    'forgot-password',
    // Magic link routes
    'magic-link-verify',
    // Onboarding routes
    'setup-wizard',
    'onboarding-welcome',
    // Signup routes
    'signup-landing',
    'signup-agency',
    'signup-agency-magic-link',
    'signup-owner',
    'signup-renter',
    'signup-success'
  ]

  if (skipRoutes.includes(to.name as string)) {
    next()
    return
  }

  // Skip tenant checks if user is not authenticated
  if (!authStore.isAuthenticated) {
    next()
    return
  }

  try {
    // Ensure tenant context is loaded
    if (!tenantStore.currentTenant) {
      await tenantStore.loadTenantContext()
    }

    // Check if current tenant is active
    if (tenantStore.currentTenant && tenantStore.currentTenant.status !== 'active') {
      // Redirect to tenant selection or show maintenance page
      if (to.name !== 'tenant-suspended') {
        next({ name: 'tenant-suspended' })
        return
      }
    }

    // Apply tenant branding
    tenantStore.applyTenantBranding()

    next()
  } catch (error) {
    console.error('Tenant guard error:', error)
    
    // On tenant loading error, allow navigation but log the issue
    // In production, you might want to redirect to a tenant selection page
    next()
  }
}

/**
 * Guard for routes that require specific tenant features
 */
export function requireTenantFeature(feature: string) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    const tenantStore = useTenantStore()

    // Map feature names to tenant feature names
    const featureMap: Record<string, string> = {
      'reports': 'reportsModule',
      'maintenance': 'maintenanceModule',
      'financial': 'financialModule',
      'analytics': 'analyticsEnabled'
    }

    const tenantFeatureName = featureMap[feature] || feature

    // Check if tenant has the required feature
    if (!tenantStore.isFeatureEnabled(tenantFeatureName as any)) {
      // For demo purposes, allow all features
      console.log(`Feature ${feature} (${tenantFeatureName}) not enabled, but allowing for demo`)
      // Temporarily allow all features for demo
      // next({ 
      //   name: 'dashboard', 
      //   query: { 
      //     error: 'feature_unavailable',
      //     feature: feature 
      //   }
      // })
      // return
    }

    next()
  }
}

/**
 * Guard for routes that require specific tenant plan
 */
export function requireTenantPlan(requiredPlan: 'starter' | 'professional' | 'enterprise') {
  const planHierarchy: Record<string, number> = {
    starter: 1,
    professional: 2,
    enterprise: 3
  }

  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    const tenantStore = useTenantStore()

    const currentPlanLevel = planHierarchy[tenantStore.tenantPlan] || 0
    const requiredPlanLevel = planHierarchy[requiredPlan] || 0

    if (currentPlanLevel < requiredPlanLevel) {
      next({ 
        name: 'dashboard', 
        query: { 
          error: 'plan_upgrade_required',
          required_plan: requiredPlan 
        }
      })
      return
    }

    next()
  }
}

/**
 * Check if user has reached tenant limits
 */
export function checkTenantLimits(feature: 'users' | 'properties') {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    const tenantStore = useTenantStore()

    if (!tenantStore.currentTenant) {
      next()
      return
    }

    const stats = tenantStore.currentTenant.stats
    const limits = tenantStore.currentTenant.settings.features

    let limitReached = false
    
    switch (feature) {
      case 'users':
        limitReached = stats.userCount >= limits.maxUsers
        break
      case 'properties':
        limitReached = stats.propertyCount >= limits.maxProperties
        break
    }

    if (limitReached) {
      next({ 
        name: 'dashboard', 
        query: { 
          error: 'limit_reached',
          feature: feature 
        }
      })
      return
    }

    next()
  }
}