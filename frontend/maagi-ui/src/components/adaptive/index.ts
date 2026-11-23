/**
 * Adaptive UI Components Export
 * 
 * Centralized export for all adaptive UI components that provide
 * role-based and responsive behavior.
 */

// Core adaptive components
export { default as PermissionGuard } from './PermissionGuard.vue'
export { default as RoleAwareComponent } from './RoleAwareComponent.vue'
export { default as AdaptiveNavigation } from './AdaptiveNavigation.vue'
export { default as AdaptiveDashboard } from './AdaptiveDashboard.vue'

// Re-export related composables for convenience
export { useAdaptiveUI } from '@/composables/useAdaptiveUI'
export { useUserContext } from '@/composables/useUserContext'
export { useRolePermissions } from '@/composables/useRolePermissions'

// Type exports for better TypeScript support
export type {
  VisibilityCondition,
  AdaptiveConfig,
  UIDensity,
  LayoutMode,
  Breakpoint
} from '@/composables/useAdaptiveUI'