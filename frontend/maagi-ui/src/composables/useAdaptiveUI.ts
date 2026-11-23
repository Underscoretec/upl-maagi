/**
 * Adaptive UI Composable
 * 
 * Provides utilities for creating adaptive user interfaces that respond
 * to user roles, permissions, and device characteristics.
 */

import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import { UIProfile, RoleCategory } from '@/types/roles'

/**
 * Device breakpoints for responsive design
 */
export const BREAKPOINTS = {
  xs: 0,
  sm: 640,
  md: 768,
  lg: 1024,
  xl: 1280,
  '2xl': 1536
} as const

export type Breakpoint = keyof typeof BREAKPOINTS

/**
 * UI density preferences
 */
export type UIDensity = 'compact' | 'comfortable' | 'spacious'

/**
 * Layout modes based on user preferences and device
 */
export type LayoutMode = 'desktop' | 'tablet' | 'mobile' | 'adaptive'

/**
 * Component visibility conditions
 */
export interface VisibilityCondition {
  permission?: string | { resource: string; action: string }
  role?: string | string[]
  category?: RoleCategory | RoleCategory[]
  uiProfile?: UIProfile | UIProfile[]
  breakpoint?: Breakpoint
  customCondition?: () => boolean
}

/**
 * Adaptive UI configuration
 */
export interface AdaptiveConfig {
  enableResponsiveDesign?: boolean
  enableRoleAdaptation?: boolean
  enablePermissionGuards?: boolean
  defaultDensity?: UIDensity
  defaultLayoutMode?: LayoutMode
}

/**
 * Main adaptive UI composable
 */
export function useAdaptiveUI(config: AdaptiveConfig = {}) {
  // Default configuration
  const {
    enableResponsiveDesign = true,
    enableRoleAdaptation = true,
    enablePermissionGuards = true,
    defaultDensity = 'comfortable',
    defaultLayoutMode = 'adaptive'
  } = config

  // Composables
  const userContext = useUserContext()
  const rolePermissions = useRolePermissions()

  // Reactive state
  const windowWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1024)
  const windowHeight = ref(typeof window !== 'undefined' ? window.innerHeight : 768)
  const devicePixelRatio = ref(typeof window !== 'undefined' ? window.devicePixelRatio : 1)

  // Computed: Current breakpoint
  const currentBreakpoint = computed((): Breakpoint => {
    if (!enableResponsiveDesign) return 'lg'
    
    const width = windowWidth.value
    if (width >= BREAKPOINTS['2xl']) return '2xl'
    if (width >= BREAKPOINTS.xl) return 'xl'
    if (width >= BREAKPOINTS.lg) return 'lg'
    if (width >= BREAKPOINTS.md) return 'md'
    if (width >= BREAKPOINTS.sm) return 'sm'
    return 'xs'
  })

  // Computed: Device type detection
  const deviceType = computed(() => {
    const width = windowWidth.value
    if (width < BREAKPOINTS.md) return 'mobile'
    if (width < BREAKPOINTS.lg) return 'tablet'
    return 'desktop'
  })

  // Computed: Is mobile device
  const isMobile = computed(() => deviceType.value === 'mobile')
  const isTablet = computed(() => deviceType.value === 'tablet')
  const isDesktop = computed(() => deviceType.value === 'desktop')

  // Computed: High density display
  const isHighDensity = computed(() => devicePixelRatio.value >= 2)

  // Computed: Current UI profile
  const currentUIProfile = computed(() => userContext.value?.primaryRole?.uiProfile)

  // Computed: Current role category
  const currentCategory = computed(() => userContext.value?.primaryRole?.category)

  // Computed: User preferences
  const userPreferences = computed(() => userContext.value?.userPreferences || null)

  // Computed: Effective UI density
  const effectiveUIDensity = computed((): UIDensity => {
    // User preference takes precedence
    if (userPreferences.value?.layoutDensity) {
      return userPreferences.value.layoutDensity as UIDensity
    }
    
    // Mobile devices default to compact
    if (isMobile.value) return 'compact'
    
    return defaultDensity
  })

  // Computed: Layout mode
  const layoutMode = computed((): LayoutMode => {
    if (defaultLayoutMode !== 'adaptive') return defaultLayoutMode
    
    if (isMobile.value) return 'mobile'
    if (isTablet.value) return 'tablet'
    return 'desktop'
  })

  // Methods: Responsive utilities
  const isBreakpoint = (breakpoint: Breakpoint) => {
    return currentBreakpoint.value === breakpoint
  }

  const isBreakpointAndUp = (breakpoint: Breakpoint) => {
    return windowWidth.value >= BREAKPOINTS[breakpoint]
  }

  const isBreakpointAndDown = (breakpoint: Breakpoint) => {
    return windowWidth.value < BREAKPOINTS[breakpoint]
  }

  // Methods: Role-based utilities
  const shouldShow = (condition: VisibilityCondition): boolean => {
    const checks: boolean[] = []

    // Permission check
    if (condition.permission && enablePermissionGuards) {
      if (typeof condition.permission === 'string') {
        const [resource, action] = condition.permission.split(':')
        checks.push(rolePermissions.hasPermission(resource, action))
      } else {
        const { resource, action } = condition.permission
        checks.push(rolePermissions.hasPermission(resource, action))
      }
    }

    // Role check
    if (condition.role && enableRoleAdaptation) {
      const roles = Array.isArray(condition.role) ? condition.role : [condition.role]
      checks.push(roles.some(role => rolePermissions.hasRole(role)))
    }

    // Category check
    if (condition.category && enableRoleAdaptation) {
      const categories = Array.isArray(condition.category) ? condition.category : [condition.category]
      const userCategory = currentCategory.value
      checks.push(!!(userCategory && categories.includes(userCategory)))
    }

    // UI Profile check
    if (condition.uiProfile && enableRoleAdaptation) {
      const profiles = Array.isArray(condition.uiProfile) ? condition.uiProfile : [condition.uiProfile]
      const userProfile = currentUIProfile.value
      checks.push(!!(userProfile && profiles.includes(userProfile)))
    }

    // Breakpoint check
    if (condition.breakpoint && enableResponsiveDesign) {
      checks.push(isBreakpointAndUp(condition.breakpoint))
    }

    // Custom condition
    if (condition.customCondition) {
      checks.push(condition.customCondition())
    }

    // All conditions must pass (AND logic)
    return checks.length === 0 || checks.every(check => check)
  }

  // Methods: CSS class utilities
  const getResponsiveClasses = (classes: Record<Breakpoint | 'base', string>) => {
    const result: string[] = []
    
    if (classes.base) result.push(classes.base)
    
    Object.entries(classes).forEach(([breakpoint, className]) => {
      if (breakpoint !== 'base' && className) {
        result.push(`${breakpoint}:${className}`)
      }
    })
    
    return result.join(' ')
  }

  const getDensityClasses = (density?: UIDensity) => {
    const targetDensity = density || effectiveUIDensity.value
    
    switch (targetDensity) {
      case 'compact':
        return 'space-y-2 p-2 text-sm'
      case 'spacious':
        return 'space-y-6 p-6 text-base'
      case 'comfortable':
      default:
        return 'space-y-4 p-4 text-base'
    }
  }

  const getRoleBasedClasses = (uiProfile?: UIProfile) => {
    const profile = uiProfile || currentUIProfile.value
    
    switch (profile) {
      case UIProfile.ADMIN_DASHBOARD:
        return 'admin-theme border-l-4 border-red-500'
      case UIProfile.AGENCY_DASHBOARD:
        return 'agency-theme border-l-4 border-blue-500'
      case UIProfile.PROPERTY_DASHBOARD:
        return 'property-theme border-l-4 border-green-500'
      case UIProfile.FINANCIAL_DASHBOARD:
        return 'financial-theme border-l-4 border-yellow-500'
      case UIProfile.OWNER_PORTAL:
        return 'owner-theme border-l-4 border-purple-500'
      case UIProfile.VENDOR_PORTAL:
        return 'vendor-theme border-l-4 border-orange-500'
      case UIProfile.RENTER_PORTAL:
        return 'renter-theme border-l-4 border-teal-500'
      default:
        return 'default-theme border-l-4 border-gray-500'
    }
  }

  // Window resize handler
  const handleResize = () => {
    windowWidth.value = window.innerWidth
    windowHeight.value = window.innerHeight
    devicePixelRatio.value = window.devicePixelRatio
  }

  // Lifecycle hooks
  onMounted(() => {
    if (typeof window !== 'undefined' && enableResponsiveDesign) {
      window.addEventListener('resize', handleResize)
      handleResize() // Initial call
    }
  })

  onUnmounted(() => {
    if (typeof window !== 'undefined' && enableResponsiveDesign) {
      window.removeEventListener('resize', handleResize)
    }
  })

  return {
    // Reactive state
    windowWidth,
    windowHeight,
    devicePixelRatio,
    
    // Computed properties
    currentBreakpoint,
    deviceType,
    isMobile,
    isTablet,
    isDesktop,
    isHighDensity,
    currentUIProfile,
    currentCategory,
    userPreferences,
    effectiveUIDensity,
    layoutMode,
    
    // Methods
    isBreakpoint,
    isBreakpointAndUp,
    isBreakpointAndDown,
    shouldShow,
    getResponsiveClasses,
    getDensityClasses,
    getRoleBasedClasses,
    
    // Constants
    BREAKPOINTS
  }
}