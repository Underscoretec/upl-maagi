<!--
  SmartRoleWrapper Component
  
  Zero-configuration adaptive wrapper that automatically adjusts props, classes,
  and content based on user role and context. Provides intelligent caching and
  performance optimization.
-->
<template>
  <component
    :is="isPermitted && computedComponent"
    v-if="isPermitted && computedComponent"
    v-bind="computedProps"
    :class="computedClasses"
    :style="computedStyles"
    @role-adapted="$emit('role-adapted', adaptationConfig)"
    @cache-hit="$emit('cache-hit', cacheKey)"
    @cache-miss="$emit('cache-miss', cacheKey)"
  >
    <template v-for="(_, slotName) in $slots" :key="slotName" #[slotName]>
      <slot :name="slotName" />
    </template>
  </component>
  
  <!-- Fallback content when permission denied or component unavailable -->
  <component
    :is="fallbackComponent"
    v-else-if="showFallback && fallbackComponent"
    v-bind="fallbackProps"
    @fallback-rendered="$emit('fallback-rendered', permissionDeniedReason || 'Component unavailable')"
  >
    <template v-if="$slots.fallback">
      <slot name="fallback" />
    </template>
  </component>
  
  <!-- Simple fallback message -->
  <div
    v-else-if="showFallback && fallbackMessage"
    :class="fallbackMessageClasses"
    role="alert"
    :aria-label="`Access restricted: ${fallbackMessage}`"
  >
    <Icon 
      v-if="showFallbackIcon"
      name="shield-exclamation" 
      class="w-5 h-5 text-gray-400 mr-2" 
      aria-hidden="true"
    />
    <span class="text-sm text-gray-600">{{ fallbackMessage }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed, watch, onMounted, onUnmounted, ref, type Component } from 'vue'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useAdaptiveUI } from '@/composables/useAdaptiveUI'
import { RoleCache } from '@/utils/performance/RoleCache'
import type {
  SmartRoleWrapperProps,
  SmartRoleWrapperEmits,
  RoleAdaptationConfig,
  RoleContext,
  LayoutMode,
  ComponentType,
  PerformanceMode,
  SmartRoleWrapperError,
  PermissionDeniedError,
  RoleAdaptationError
} from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'
import Icon from '@/components/BaseIcon.vue'

// Global cache instance (shared across components)
const globalCache = new RoleCache(1000, true, true)

// Props with defaults
const props = withDefaults(defineProps<SmartRoleWrapperProps>(), {
  adaptiveClasses: true,
  adaptiveProps: true,
  adaptiveContent: false,
  layoutMode: 'default',
  performanceMode: 'standard',
  showFallback: true,
  fallbackMessage: undefined
})

// Emits
const emit = defineEmits<SmartRoleWrapperEmits>()

// Composables
const { userContext, uiProfile, deviceType, isMobile } = useUserContext()
const { hasPermission, hasRole, hasAnyRole, hasUIProfile } = useRolePermissions()
const { t } = useRoleAwareI18n()
const {
  getDensityClasses,
  effectiveUIDensity,
  getResponsiveClasses,
  getRoleBasedClasses,
  shouldShow
} = useAdaptiveUI()

// Reactive refs
const cacheKey = ref<string>('')
const adaptationTime = ref<number>(0)
const permissionDeniedReason = ref<string>('')
const showFallbackIcon = ref<boolean>(true)

/**
 * Performance monitoring
 */
const performanceStart = ref<number>(0)
const performanceMetrics = ref({
  totalAdaptations: 0,
  averageTime: 0,
  cacheHitRate: 0
})

/**
 * Generate cache key for current configuration
 */
const generateCacheKey = (): string => {
  const context = userContext.value
  const keyParts = [
    'smart-wrapper',
    typeof props.component === 'string' ? props.component : 'component',
    context.primaryRole?.slug || 'no-role',
    context.deviceType,
    props.layoutMode,
    props.performanceMode,
    JSON.stringify(props.requiresPermissions || []),
    JSON.stringify(props.requiresRoles || []),
    JSON.stringify(props.requiresUIProfiles || [])
  ]
  return keyParts.join('|')
}

/**
 * Build role context for adaptation
 */
const roleContext = computed((): RoleContext => {
  const context = userContext.value
  return {
    user: {
      id: context.user.id,
      email: context.user.email,
      firstName: context.user.firstName,
      lastName: context.user.lastName,
      fullName: context.user.fullName || `${context.user.firstName} ${context.user.lastName}`
    },
    primaryRole: context.primaryRole,
    allRoles: context.allRoles,
    effectivePermissions: context.effectivePermissions,
    organizationContext: {
      organizationId: context.organizationContext.organizationId,
      organizationName: context.organizationContext.organizationName,
      organizationType: context.organizationContext.organizationType,
      department: context.organizationContext.department
    },
    userPreferences: {
      language: context.userPreferences.language,
      layoutDensity: effectiveUIDensity.value,
      navigationStyle: context.userPreferences.navigationStyle,
      workflowType: context.userPreferences.workflowType,
      experienceLevel: context.userPreferences.experienceLevel,
      enableQuickActions: context.userPreferences.enableQuickActions,
      theme: context.userPreferences.theme
    },
    uiProfile: uiProfile.value,
    organizationLevel: context.primaryRole?.organizationLevel || 1,
    isMobile: isMobile.value,
    deviceType: deviceType.value
  }
})

/**
 * Permission checking with caching
 */
const isPermitted = computed((): boolean => {
  try {
    // Check role requirements
    if (props.requiresRoles?.length) {
      const hasRequiredRole = props.requiresRoles.some(role => hasRole(role))
      if (!hasRequiredRole) {
        permissionDeniedReason.value = t('errors.insufficientRole', { 
          roles: props.requiresRoles.join(', ') 
        })
        return false
      }
    }

    // Check permission requirements
    if (props.requiresPermissions?.length) {
      const hasRequiredPermissions = props.requiresPermissions.every(permission => 
        hasPermission(permission)
      )
      if (!hasRequiredPermissions) {
        permissionDeniedReason.value = t('errors.insufficientPermissions', { 
          permissions: props.requiresPermissions.join(', ') 
        })
        return false
      }
    }

    // Check UI profile requirements
    if (props.requiresUIProfiles?.length) {
      const hasRequiredProfile = props.requiresUIProfiles.some(profile => 
        hasUIProfile(profile)
      )
      if (!hasRequiredProfile) {
        permissionDeniedReason.value = t('errors.insufficientUIProfile', { 
          profiles: props.requiresUIProfiles.join(', ') 
        })
        return false
      }
    }

    return true
  } catch (error) {
    console.error('SmartRoleWrapper: Permission check failed', error)
    permissionDeniedReason.value = t('errors.permissionCheckFailed')
    return false
  }
})

/**
 * Computed component with error handling
 */
const computedComponent = computed(() => {
  try {
    return props.component
  } catch (error) {
    console.error('SmartRoleWrapper: Component resolution failed', error)
    throw new RoleAdaptationError(
      `Failed to resolve component: ${props.component}`,
      { component: String(props.component) }
    )
  }
})

/**
 * Adaptation configuration
 */
const adaptationConfig = computed((): RoleAdaptationConfig => ({
  baseClasses: props.class,
  baseProps: props.componentProps,
  roleContext: roleContext.value,
  layoutMode: props.layoutMode,
  componentType: determineComponentType(),
  performanceMode: props.performanceMode
}))

/**
 * Determine component type for optimization
 */
const determineComponentType = (): ComponentType => {
  if (typeof props.component === 'string') {
    const componentName = props.component.toLowerCase()
    if (componentName.includes('nav') || componentName.includes('menu')) return 'navigation'
    if (componentName.includes('section') || componentName.includes('card')) return 'section'
    if (componentName.includes('button') || componentName.includes('action')) return 'action'
    if (componentName.includes('form') || componentName.includes('input')) return 'display'
  }
  return 'wrapper'
}

/**
 * Cached adaptive classes computation
 */
const computedClasses = computed(() => {
  if (!props.adaptiveClasses) return props.class

  const key = `${generateCacheKey()}|classes`
  cacheKey.value = key

  return globalCache.get(key, () => {
    performanceStart.value = performance.now()

    try {
      const densityClasses = getDensityClasses(effectiveUIDensity.value)
      const roleClasses = getRoleBasedClasses(uiProfile.value)
      const adaptiveClasses = `${densityClasses} ${roleClasses}`

      const responsiveClasses = ''
      const baseClasses = props.class || ''
      
      const finalClasses = [baseClasses, adaptiveClasses, responsiveClasses]
        .filter(Boolean)
        .join(' ')

      adaptationTime.value = performance.now() - performanceStart.value
      performanceMetrics.value.totalAdaptations++
      
      return finalClasses
    } catch (error) {
      console.error('SmartRoleWrapper: Class adaptation failed', error)
      return props.class || ''
    }
  }, {
    ttl: 300000, // 5 minutes
    priority: 'medium',
    invalidateOn: ['user_preferences_updated', 'theme_changed']
  })
})

/**
 * Cached adaptive props computation
 */
const computedProps = computed(() => {
  if (!props.adaptiveProps) return props.componentProps

  const key = `${generateCacheKey()}|props`

  return globalCache.get(key, () => {
    try {
      const adaptiveProps = {
        'data-ui-profile': uiProfile.value,
        'data-organization-level': roleContext.value.organizationLevel,
        'data-layout-mode': props.layoutMode,
        'data-performance-mode': props.performanceMode,
        'data-device-type': deviceType.value,
        'data-mobile': isMobile.value,
        'data-density': effectiveUIDensity.value
      }

      return {
        ...props.componentProps,
        ...adaptiveProps
      }
    } catch (error) {
      console.error('SmartRoleWrapper: Props adaptation failed', error)
      return props.componentProps || {}
    }
  }, {
    ttl: 300000, // 5 minutes
    priority: 'medium',
    invalidateOn: ['user_preferences_updated', 'organization_changed']
  })
})

/**
 * Computed styles
 */
const computedStyles = computed(() => {
  return props.style || {}
})

/**
 * Fallback component
 */
const fallbackComponent = computed(() => {
  return props.fallbackComponent || 'div'
})

/**
 * Fallback props
 */
const fallbackProps = computed(() => ({
  class: 'p-4 text-center text-gray-500',
  role: 'alert'
}))

/**
 * Fallback message classes
 */
const fallbackMessageClasses = computed(() => [
  'flex items-center justify-center p-4 text-center',
  'bg-gray-50 border border-gray-200 rounded-lg',
  isMobile.value ? 'text-sm' : 'text-base'
].join(' '))

/**
 * Watch for role context changes and invalidate cache
 */
watch(() => roleContext.value.primaryRole?.id, (newRoleId, oldRoleId) => {
  if (newRoleId !== oldRoleId) {
    globalCache.invalidateByEvent('user_roles_updated')
  }
})

watch(() => roleContext.value.userPreferences, (newPrefs, oldPrefs) => {
  if (JSON.stringify(newPrefs) !== JSON.stringify(oldPrefs)) {
    globalCache.invalidateByEvent('user_preferences_updated')
  }
}, { deep: true })

/**
 * Performance monitoring
 */
watch(() => cacheKey.value, () => {
  const stats = globalCache.getStats()
  performanceMetrics.value.cacheHitRate = stats.hitRate
  performanceMetrics.value.averageTime = stats.averageAccessTime
})

/**
 * Cache warming on mount
 */
onMounted(() => {
  // Pre-warm cache for common operations
  if (props.performanceMode === 'aggressive') {
    const warmupKeys = [
      `${generateCacheKey()}|classes`,
      `${generateCacheKey()}|props`
    ]
    
    warmupKeys.forEach(key => {
      if (!globalCache.has(key)) {
        // Trigger computation to warm cache
        if (key.includes('classes')) {
          computedClasses.value
        } else if (key.includes('props')) {
          computedProps.value
        }
      }
    })
  }
})

/**
 * Cleanup on unmount
 */
onUnmounted(() => {
  // Optional: Clean up component-specific cache entries
  if (props.performanceMode === 'aggressive') {
    // Keep cache for other components
  }
})

/**
 * Expose performance metrics for debugging
 */
defineExpose({
  cacheStats: () => globalCache.getStats(),
  performanceMetrics: () => performanceMetrics.value,
  roleContext: () => roleContext.value,
  adaptationConfig: () => adaptationConfig.value,
  isPermitted: () => isPermitted.value,
  invalidateCache: () => globalCache.invalidatePattern(new RegExp(generateCacheKey()))
})
</script>

<style scoped>
/* Component-specific styles for fallback states */
.smart-role-wrapper-fallback {
  @apply transition-all duration-200 ease-in-out;
}

.smart-role-wrapper-fallback:hover {
  @apply bg-gray-100;
}

/* Performance debugging styles (development only) */
.smart-role-wrapper-debug {
  position: relative;
}

.smart-role-wrapper-debug::after {
  content: attr(data-adaptation-time) 'ms';
  position: absolute;
  top: -20px;
  right: 0;
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 2px 6px;
  border-radius: 3px;
  font-size: 10px;
  font-family: monospace;
  pointer-events: none;
  z-index: 9999;
}
</style>