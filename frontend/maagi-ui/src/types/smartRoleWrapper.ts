/**
 * SmartRoleWrapper Type Definitions
 * 
 * TypeScript definitions for the SmartRoleWrapper component and related
 * role adaptation functionality in the Unified Smart Dashboard.
 */

import type { Component } from 'vue'
import type { UnifiedRole, UIProfile, PermissionScope } from './roles'

export type LayoutMode = 'default' | 'navigation' | 'dashboard' | 'form' | 'modal'
export type PerformanceMode = 'standard' | 'optimized' | 'aggressive'
export type ComponentType = 'wrapper' | 'section' | 'action' | 'display' | 'navigation'

export interface SmartRoleWrapperProps {
  component: string | Component
  componentProps?: Record<string, any>
  requiresPermissions?: string[]
  requiresRoles?: string[]
  requiresUIProfiles?: UIProfile[]
  adaptiveClasses?: boolean
  adaptiveProps?: boolean
  adaptiveContent?: boolean
  layoutMode?: LayoutMode
  performanceMode?: PerformanceMode
  class?: string | Record<string, boolean> | Array<string>
  style?: string | Record<string, any>
  showFallback?: boolean
  fallbackComponent?: string | Component
  fallbackMessage?: string
}

export interface RoleAdaptationConfig {
  baseClasses?: string | Record<string, boolean> | Array<string>
  baseProps?: Record<string, any>
  roleContext: RoleContext
  layoutMode: LayoutMode
  componentType: ComponentType
  performanceMode?: PerformanceMode
}

export interface RoleContext {
  user: {
    id: string
    email: string
    firstName: string
    lastName: string
    fullName: string
  }
  primaryRole: UnifiedRole
  allRoles: UnifiedRole[]
  effectivePermissions: Record<string, string[]>
  organizationContext: {
    organizationId: string
    organizationName: string
    organizationType: string
    department?: {
      id: string
      name: string
      slug: string
    }
  }
  userPreferences: {
    language: 'en' | 'fr'
    layoutDensity: 'compact' | 'comfortable' | 'spacious'
    navigationStyle: 'sidebar' | 'tabs' | 'hamburger'
    workflowType: 'guided' | 'express' | 'custom'
    experienceLevel: 'beginner' | 'intermediate' | 'expert'
    enableQuickActions: boolean
    theme?: 'light' | 'dark' | 'auto'
  }
  uiProfile: UIProfile
  organizationLevel: number
  isMobile?: boolean
  deviceType?: 'mobile' | 'tablet' | 'desktop'
}

export interface CacheOptions {
  ttl?: number // Time to live in milliseconds
  maxSize?: number // Maximum cache size
  invalidateOn?: string[] // Events that invalidate this cache entry
  priority?: 'low' | 'medium' | 'high' | 'critical'
}

export interface CacheEntry<T> {
  value: T
  timestamp: number
  ttl: number
  invalidateOn: string[]
  accessCount: number
  lastAccessed: number
  priority: 'low' | 'medium' | 'high' | 'critical'
  size: number // Estimated memory size in bytes
}

export interface CacheStats {
  size: number
  hitCount: number
  missCount: number
  hitRate: number
  eventListeners: number
  memoryUsage: number
  averageAccessTime: number
  totalEvictions: number
}

export interface PermissionCheckResult {
  granted: boolean
  reason: string
  source: 'direct' | 'inherited' | 'contextual' | 'cached'
  roleSource?: string
  scope?: PermissionScope
  cacheHit?: boolean
  checkTime?: number
}

export interface AdaptiveClassConfig {
  uiProfile: UIProfile
  organizationLevel: number
  layoutMode: LayoutMode
  componentType: ComponentType
  density?: 'compact' | 'comfortable' | 'spacious'
  theme?: 'light' | 'dark'
  isMobile?: boolean
}

export interface AdaptivePropsConfig {
  uiProfile: UIProfile
  organizationLevel: number
  layoutMode: LayoutMode
  performanceMode: PerformanceMode
  userPreferences: RoleContext['userPreferences']
  deviceType?: 'mobile' | 'tablet' | 'desktop'
}

export interface SmartRoleWrapperEmits {
  'role-adapted': [config: RoleAdaptationConfig]
  'permission-denied': [permissions: string[]]
  'fallback-rendered': [reason: string]
  'cache-miss': [key: string]
  'cache-hit': [key: string]
}

export type RoleAdaptationStrategy = 'strict' | 'permissive' | 'graceful'

export interface RoleAdaptationOptions {
  strategy?: RoleAdaptationStrategy
  enableFallback?: boolean
  logPermissionDenials?: boolean
  cachePermissions?: boolean
  preloadPermissions?: boolean
  batchPermissionChecks?: boolean
  enablePerformanceMonitoring?: boolean
}

// Event types for cache invalidation
export type CacheInvalidationEvent = 
  | 'user_roles_updated'
  | 'permissions_changed' 
  | 'user_preferences_updated'
  | 'theme_changed'
  | 'organization_changed'
  | 'department_changed'
  | 'session_expired'
  | 'manual_refresh'

// Performance monitoring types
export interface PerformanceMetrics {
  totalChecks: number
  averageCheckTime: number
  cacheHitRate: number
  memoryUsage: number
  errorRate: number
  adaptationTime: number
  renderTime: number
}

export interface SmartRoleWrapperConfig {
  component: string | Component
  adaptiveLayout?: boolean
  adaptiveProps?: boolean
  adaptiveClasses?: boolean
  customAdaptation?: (roleContext: RoleContext) => Record<string, any>
  performanceOptimization?: {
    cacheStrategy: 'none' | 'standard' | 'aggressive'
    preloadPermissions: boolean
    batchQueries: boolean
    enableCompression: boolean
  }
  fallbackOptions?: {
    showFallback: boolean
    fallbackComponent?: string | Component
    fallbackMessage?: string
    logFallbacks: boolean
  }
}

// Badge and navigation related types
export type BadgeType = 'default' | 'primary' | 'success' | 'warning' | 'danger' | 'info'
export type BadgeVariant = 'default' | 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'primary-solid' | 'success-solid' | 'warning-solid' | 'danger-solid'

export interface BadgeConfig {
  id?: string
  count?: number
  text?: string
  type?: BadgeType
  variant?: BadgeVariant
  threshold?: number
  maxDisplay?: number
  realTime?: boolean
  pulseOnUpdate?: boolean
  hideWhenZero?: boolean
  hideWhenEmpty?: boolean
  formatLarge?: boolean
  updateInterval?: number
  source?: string
  priority?: 'low' | 'medium' | 'high' | 'critical'
  permissions?: string[]
  requiredRoles?: string[]
  clickable?: boolean
  loading?: boolean
  hidden?: boolean
  icon?: string
  labelKey?: string
  ariaLabel?: string
  tooltip?: string
}

export interface NavigationSection {
  id: string
  labelKey: string
  ariaLabelKey?: string
  icon: string
  route: string
  permissions?: string[]
  requiredRoles?: string[]
  requiredUIProfiles?: UIProfile[]
  badge?: BadgeConfig
  quickActions?: QuickAction[]
  subsections?: NavigationSubsection[]
  expandable?: boolean
  autoExpand?: boolean
  defaultExpanded?: boolean
  disabled?: boolean
  loading?: boolean
  priority?: 'low' | 'medium' | 'high'
  order?: number
}

export interface NavigationSubsection {
  id: string
  labelKey: string
  ariaLabelKey?: string
  icon?: string
  route: string
  permissions?: string[]
  requiredRoles?: string[]
  badge?: BadgeConfig
  disabled?: boolean
  parentId?: string
}

export interface QuickAction {
  id: string
  labelKey: string
  icon: string
  action: () => void | Promise<void>
  permissions?: string[]
  requiredRoles?: string[]
  badge?: BadgeConfig
  variant?: 'default' | 'primary' | 'secondary' | 'danger'
  disabled?: boolean
  tooltip?: string
  loading?: boolean
}

// Error handling types
export interface SmartRoleWrapperError extends Error {
  code: string
  context: {
    component?: string
    permissions?: string[]
    roles?: string[]
    userId?: string
    timestamp: number
  }
  recoverable: boolean
}

export class PermissionDeniedError extends Error implements SmartRoleWrapperError {
  code = 'PERMISSION_DENIED'
  context: SmartRoleWrapperError['context']
  recoverable = true

  constructor(
    message: string,
    permissions: string[],
    userId?: string,
    component?: string
  ) {
    super(message)
    this.name = 'PermissionDeniedError'
    this.context = {
      permissions,
      userId,
      component,
      timestamp: Date.now()
    }
  }
}

export class RoleAdaptationError extends Error implements SmartRoleWrapperError {
  code = 'ROLE_ADAPTATION_ERROR'
  context: SmartRoleWrapperError['context']
  recoverable = true

  constructor(
    message: string,
    context: Partial<SmartRoleWrapperError['context']> = {}
  ) {
    super(message)
    this.name = 'RoleAdaptationError'
    this.context = {
      timestamp: Date.now(),
      ...context
    }
  }
}