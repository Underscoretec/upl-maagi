<!--
  SmartRoleWrapper Component
  
  An intelligent wrapper that automatically adapts any component based on role context.
  Provides zero-configuration role adaptation with intelligent defaults.
-->
<template>
  <div v-if="shouldRender" :class="computedClasses">
    <!-- Header with role-specific content -->
    <div v-if="showHeader" :class="headerClasses">
      <div class="smart-header-content">
        <h2 v-if="adaptedTitle" class="smart-title">
          {{ adaptedTitle }}
        </h2>
        <p v-if="adaptedSubtitle" class="smart-subtitle">
          {{ adaptedSubtitle }}
        </p>
      </div>
      
      <!-- Role-specific actions -->
      <div v-if="roleActions.length > 0" class="smart-actions">
        <button
          v-for="action in roleActions"
          :key="action.id"
          :class="getActionClasses(action)"
          @click="executeAction(action)"
        >
          <component :is="action.icon" v-if="action.icon" class="w-4 h-4 mr-2" />
          {{ tr(action.labelKey) }}
        </button>
      </div>
    </div>

    <!-- Main content with adaptive layout -->
    <div :class="contentClasses">
      <component
        :is="adaptedComponent || 'div'"
        v-bind="adaptedProps"
        :class="adaptedComponentClasses"
        @[dynamicEvent]="handleComponentEvent"
      >
        <!-- Pass through slots with role context -->
        <template v-for="(_, slotName) in $slots" :key="slotName" #[slotName]="slotProps">
          <slot 
            :name="slotName" 
            v-bind="slotProps"
            :role-context="roleContext"
            :adapted-props="adaptedProps"
            :user-context="userContext.userContext.value"
          />
        </template>
        
        <!-- Default role-aware content if no slots provided -->
        <div v-if="!hasSlots && defaultContent">
          <component :is="defaultContent" v-bind="adaptedProps" />
        </div>
      </component>
    </div>

    <!-- Footer with role-specific information -->
    <div v-if="showFooter" :class="footerClasses">
      <div class="smart-footer-content">
        <slot name="footer" :role-context="roleContext">
          <div v-if="footerInfo" class="text-sm text-gray-500">
            {{ footerInfo }}
          </div>
        </slot>
      </div>
    </div>
  </div>

  <!-- Fallback content for unauthorized access -->
  <div v-else-if="showFallback" :class="fallbackClasses">
    <div class="unauthorized-content">
      <ExclamationTriangleIcon class="w-12 h-12 text-gray-400 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-gray-900 mb-2">
        {{ tr('errors.accessDenied') }}
      </h3>
      <p class="text-gray-500">
        {{ tr('errors.insufficientPermissions') }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import { ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useAdaptiveUI } from '@/composables/useAdaptiveUI'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useOptimizedRoleSystem } from '@/composables/useOptimizedRoleSystem'
import { UIProfile, type RoleCategory } from '@/types/roles'

// Props interface
interface Props {
  // Component configuration
  component?: any
  componentProps?: Record<string, any>
  
  // Access control
  requiresPermissions?: string[]
  requiresRoles?: string[]
  requiresUIProfiles?: UIProfile[]
  requiresCategories?: RoleCategory[]
  
  // Adaptive behavior
  adaptiveLayout?: boolean
  adaptiveProps?: boolean
  adaptiveClasses?: boolean
  adaptiveEvents?: boolean
  
  // Content adaptation
  title?: string | Record<UIProfile, string>
  subtitle?: string | Record<UIProfile, string>
  showHeader?: boolean
  showFooter?: boolean
  showFallback?: boolean
  
  // Layout customization
  layoutMode?: 'card' | 'panel' | 'inline' | 'modal'
  density?: 'compact' | 'comfortable' | 'spacious'
  
  // Role-specific actions
  actions?: Array<{
    id: string
    labelKey: string
    icon?: any
    permission?: string
    role?: string
    uiProfiles?: UIProfile[]
    handler: (context: any) => void
  }>
  
  // Advanced configuration
  customAdaptation?: (roleContext: any) => any
  debugMode?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  adaptiveLayout: true,
  adaptiveProps: true,
  adaptiveClasses: true,
  adaptiveEvents: false,
  showHeader: false,
  showFooter: false,
  showFallback: true,
  layoutMode: 'panel',
  density: 'comfortable',
  actions: () => [],
  debugMode: false
})

// Composables
const slots = useSlots()
const userContext = useUserContext()
const rolePermissions = useRolePermissions()
const adaptiveUI = useAdaptiveUI()
const { tr } = useRoleAwareI18n()
const optimizedRole = useOptimizedRoleSystem({ debugMode: props.debugMode })

// Computed: Role context
const roleContext = computed(() => ({
  user: userContext.userContext.value.user,
  primaryRole: userContext.primaryRole.value,
  uiProfile: userContext.uiProfile.value,
  organizationContext: userContext.userContext.value.organizationContext,
  deviceType: adaptiveUI.deviceType.value,
  preferences: userContext.userPreferences.value
}))

// Computed: Access control
const shouldRender = computed(() => {
  const conditions = {
    permissions: props.requiresPermissions,
    roles: props.requiresRoles,
    uiProfiles: props.requiresUIProfiles,
    categories: props.requiresCategories
  }
  
  return optimizedRole.shouldShowComponentOptimized('smart-wrapper', conditions)
})

// Computed: Adaptive content
const adaptedTitle = computed(() => {
  if (!props.title) return null
  
  if (typeof props.title === 'string') {
    return tr(props.title)
  }
  
  const currentProfile = userContext.uiProfile.value
  const profileTitle = props.title[currentProfile]
  return profileTitle ? tr(profileTitle) : tr(props.title[UIProfile.AGENCY_DASHBOARD] || '')
})

const adaptedSubtitle = computed(() => {
  if (!props.subtitle) return null
  
  if (typeof props.subtitle === 'string') {
    return tr(props.subtitle)
  }
  
  const currentProfile = userContext.uiProfile.value
  const profileSubtitle = props.subtitle[currentProfile]
  return profileSubtitle ? tr(profileSubtitle) : null
})

// Computed: Role-specific actions
const roleActions = computed(() => {
  if (!props.actions) return []
  
  return props.actions.filter(action => {
    // Check permission
    if (action.permission) {
      const [resource, actionName] = action.permission.split(':')
      if (!optimizedRole.hasPermissionOptimized(resource, actionName)) {
        return false
      }
    }
    
    // Check role
    if (action.role && !optimizedRole.hasRoleOptimized(action.role)) {
      return false
    }
    
    // Check UI profiles
    if (action.uiProfiles) {
      const currentProfile = userContext.uiProfile.value
      if (!action.uiProfiles.includes(currentProfile)) {
        return false
      }
    }
    
    return true
  })
})

// Computed: Adapted component and props
const adaptedComponent = computed(() => {
  if (props.customAdaptation) {
    const adapted = props.customAdaptation(roleContext.value)
    return adapted.component || props.component
  }
  
  return props.component
})

const adaptedProps = computed(() => {
  const baseProps = { ...props.componentProps }
  
  if (props.customAdaptation) {
    const adapted = props.customAdaptation(roleContext.value)
    return { ...baseProps, ...adapted.props }
  }
  
  // Apply role-based prop adaptations
  const currentProfile = userContext.uiProfile.value
  
  if (props.adaptiveProps) {
    switch (currentProfile) {
      case UIProfile.ADMIN_DASHBOARD:
        baseProps.showAdvanced = true
        baseProps.enableDebug = true
        break
        
      case UIProfile.OWNER_PORTAL:
        baseProps.simplified = true
        baseProps.hideComplexFeatures = true
        break
        
      case UIProfile.RENTER_PORTAL:
        baseProps.simplified = true
        baseProps.limitedActions = true
        break
    }
  }
  
  return baseProps
})

// Computed: CSS classes
const computedClasses = computed(() => {
  const classes = ['smart-role-wrapper']
  
  // Layout mode
  classes.push(`layout-${props.layoutMode}`)
  
  // Density
  const density = props.density || adaptiveUI.effectiveUIDensity.value
  classes.push(`density-${density}`)
  
  // Role-based classes
  const currentProfile = userContext.uiProfile.value
  classes.push(`profile-${currentProfile}`)
  
  // Device classes
  classes.push(`device-${adaptiveUI.deviceType.value}`)
  
  // Role-based theme
  if (props.adaptiveClasses) {
    classes.push(adaptiveUI.getRoleBasedClasses())
  }
  
  return classes.join(' ')
})

const headerClasses = computed(() => [
  'smart-header',
  props.layoutMode === 'card' ? 'border-b border-gray-200 p-4' : 'mb-4'
].join(' '))

const contentClasses = computed(() => [
  'smart-content',
  adaptiveUI.getDensityClasses(props.density)
].join(' '))

const footerClasses = computed(() => [
  'smart-footer',
  props.layoutMode === 'card' ? 'border-t border-gray-200 p-4' : 'mt-4'
].join(' '))

const fallbackClasses = computed(() => [
  'smart-fallback',
  'flex items-center justify-center p-8 text-center',
  props.layoutMode === 'card' ? 'border border-gray-200 rounded-lg' : ''
].join(' '))

const adaptedComponentClasses = computed(() => {
  if (!props.adaptiveClasses) return ''
  
  const classes = []
  const currentProfile = userContext.uiProfile.value
  
  switch (currentProfile) {
    case UIProfile.ADMIN_DASHBOARD:
      classes.push('admin-enhanced')
      break
    case UIProfile.OWNER_PORTAL:
      classes.push('simplified-ui')
      break
    case UIProfile.RENTER_PORTAL:
      classes.push('tenant-friendly')
      break
  }
  
  return classes.join(' ')
})

// Computed: Dynamic properties
const dynamicEvent = computed(() => {
  if (!props.adaptiveEvents) return 'click'
  
  const currentProfile = userContext.uiProfile.value
  const eventMap = {
    [UIProfile.ADMIN_DASHBOARD]: 'dblclick',
    [UIProfile.AGENCY_DASHBOARD]: 'click',
    [UIProfile.OWNER_PORTAL]: 'click',
    [UIProfile.RENTER_PORTAL]: 'click'
  }
  
  return eventMap[currentProfile] || 'click'
})

const hasSlots = computed(() => Object.keys(slots).length > 0)

const defaultContent = computed(() => {
  // Return role-specific default content component if no slots
  return null // Implement based on role requirements
})

const footerInfo = computed(() => {
  const currentProfile = userContext.uiProfile.value
  const orgName = roleContext.value.organizationContext.organizationName
  
  switch (currentProfile) {
    case UIProfile.ADMIN_DASHBOARD:
      return tr('footer.systemAdmin')
    case UIProfile.AGENCY_DASHBOARD:
      return tr('footer.agency', { name: orgName })
    case UIProfile.OWNER_PORTAL:
      return tr('footer.propertyOwner')
    default:
      return null
  }
})

// Methods
const getActionClasses = (action: any) => {
  const baseClasses = [
    'inline-flex items-center px-3 py-2 text-sm font-medium rounded-md',
    'transition-colors duration-200'
  ]
  
  // Role-specific styling
  const currentProfile = userContext.uiProfile.value
  if (action.primary || currentProfile === UIProfile.ADMIN_DASHBOARD) {
    baseClasses.push('bg-primary-600 text-white hover:bg-primary-700')
  } else {
    baseClasses.push('bg-gray-100 text-gray-900 hover:bg-gray-200')
  }
  
  return baseClasses.join(' ')
}

const executeAction = (action: any) => {
  if (action.handler) {
    action.handler(roleContext.value)
  }
}

const handleComponentEvent = (event: Event) => {
  // Handle role-specific event logic
  if (props.debugMode) {
    console.debug('SmartRoleWrapper event:', event.type, roleContext.value)
  }
}

// Expose for debugging
defineExpose({
  roleContext,
  shouldRender,
  adaptedProps,
  roleActions
})
</script>

<style scoped>
.smart-role-wrapper {
  @apply w-full;
}

/* Layout modes */
.layout-card {
  @apply bg-white rounded-lg shadow border border-gray-200;
}

.layout-panel {
  @apply bg-white;
}

.layout-inline {
  @apply inline-block;
}

.layout-modal {
  @apply bg-white rounded-lg shadow-lg;
}

/* Density variations */
.density-compact {
  @apply space-y-2;
}

.density-comfortable {
  @apply space-y-4;
}

.density-spacious {
  @apply space-y-6;
}

/* Role-specific enhancements */
.admin-enhanced {
  @apply border-l-4 border-red-500;
}

.simplified-ui {
  @apply text-lg;
}

.tenant-friendly {
  @apply bg-primary-50 border border-teal-200;
}

/* Header styles */
.smart-header {
  @apply flex justify-between items-start;
}

.smart-title {
  @apply text-lg font-semibold text-gray-900;
}

.smart-subtitle {
  @apply text-sm text-gray-600 mt-1;
}

.smart-actions {
  @apply flex space-x-2;
}

/* Responsive adjustments */
@media (max-width: 768px) {
  .smart-header {
    @apply flex-col space-y-3;
  }
  
  .smart-actions {
    @apply w-full justify-start;
  }
}

/* Unauthorized content */
.unauthorized-content {
  @apply text-center py-8;
}
</style>