<!--
  RoleAwareComponent Wrapper
  
  A flexible wrapper that can transform any existing component to be role-aware.
  Supports conditional rendering, adaptive styling, and contextual behavior modification.
-->
<template>
  <component
    :is="componentTag"
    v-if="shouldRender"
    v-bind="adaptedProps"
    :class="computedClasses"
    @[eventName]="handleEvent"
  >
    <!-- Pass through default slot with potential modifications -->
    <template v-if="$slots.default">
      <slot 
        :user-context="userContext"
        :role-permissions="rolePermissions" 
        :adapted-props="adaptedProps"
        :ui-profile="currentUIProfile"
        :device-type="deviceType"
      />
    </template>

    <!-- Conditional content slots -->
    <template v-for="(_, slotName) in conditionalSlots" :key="slotName" #[slotName]>
      <slot 
        v-if="shouldShowSlot(slotName)"
        :name="slotName"
        :user-context="userContext"
        :role-permissions="rolePermissions"
        :adapted-props="adaptedProps"
      />
    </template>

    <!-- Role-specific content -->
    <template v-if="roleSpecificContent">
      <component :is="roleSpecificContent" v-bind="adaptedProps" />
    </template>
  </component>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useAdaptiveUI, type VisibilityCondition } from '@/composables/useAdaptiveUI'
import type { UIProfile, RoleCategory } from '@/types/roles'

// Props interface
interface Props {
  // Component configuration
  componentTag?: string
  originalComponent?: any
  
  // Visibility conditions
  requiresAuth?: boolean
  requiresPermission?: string | { resource: string; action: string }
  requiresRole?: string | string[]
  requiresCategory?: RoleCategory | RoleCategory[]
  requiresUIProfile?: UIProfile | UIProfile[]
  
  // Adaptive behavior
  adaptProps?: boolean
  adaptClasses?: boolean
  adaptEvents?: boolean
  
  // Props adaptation rules
  propsMap?: Record<string, Record<UIProfile | RoleCategory | string, any>>
  roleSpecificProps?: Record<UIProfile | RoleCategory | string, Record<string, any>>
  
  // Class adaptation rules
  baseClasses?: string
  roleSpecificClasses?: Record<UIProfile | RoleCategory | string, string>
  responsiveClasses?: Record<string, string>
  
  // Content adaptation
  roleSpecificContent?: Record<UIProfile | RoleCategory | string, any>
  conditionalSlots?: Record<string, VisibilityCondition>
  
  // Event handling
  eventMap?: Record<string, string>
  roleSpecificEvents?: Record<UIProfile | RoleCategory | string, Record<string, string>>
  
  // Fallback behavior
  fallbackComponent?: any
  hiddenBehavior?: 'hide' | 'disable' | 'readonly'
  
  // Debug mode
  debug?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  componentTag: 'div',
  requiresAuth: true,
  adaptProps: true,
  adaptClasses: true,
  adaptEvents: false,
  hiddenBehavior: 'hide',
  debug: false
})

// Composables
const userContext = useUserContext()
const rolePermissions = useRolePermissions()
const adaptiveUI = useAdaptiveUI()
const slots = useSlots()

// Computed properties
const currentUIProfile = computed(() => userContext.primaryRole.value?.uiProfile)
const currentCategory = computed(() => userContext.primaryRole.value?.category)
const deviceType = computed(() => adaptiveUI.deviceType.value)

// Check if component should render
const shouldRender = computed(() => {
  const condition: VisibilityCondition = {
    permission: props.requiresPermission,
    role: props.requiresRole,
    category: props.requiresCategory,
    uiProfile: props.requiresUIProfile
  }

  // Check authentication
  if (props.requiresAuth && !userContext.isAuthenticated) {
    return false
  }

  return adaptiveUI.shouldShow(condition)
})

// Adapt component props based on role/profile
const adaptedProps = computed(() => {
  if (!props.adaptProps) return {}

  let adapted: Record<string, any> = {}

  // Apply role-specific props
  if (props.roleSpecificProps && currentUIProfile.value) {
    const roleProps = props.roleSpecificProps[currentUIProfile.value] || 
                     props.roleSpecificProps[currentCategory.value || ''] || {}
    adapted = { ...adapted, ...roleProps }
  }

  // Apply props mapping
  if (props.propsMap) {
    Object.entries(props.propsMap).forEach(([propName, mapping]) => {
      const key = currentUIProfile.value || currentCategory.value || 'default'
      if (mapping[key] !== undefined) {
        adapted[propName] = mapping[key]
      }
    })
  }

  // Handle disabled/readonly states
  if (!shouldRender.value && props.hiddenBehavior !== 'hide') {
    if (props.hiddenBehavior === 'disable') {
      adapted.disabled = true
    } else if (props.hiddenBehavior === 'readonly') {
      adapted.readonly = true
    }
  }

  if (props.debug) {
    console.debug('RoleAwareComponent adapted props:', adapted)
  }

  return adapted
})

// Compute adaptive classes
const computedClasses = computed(() => {
  if (!props.adaptClasses) return ''

  const classes: string[] = []

  // Base classes
  if (props.baseClasses) {
    classes.push(props.baseClasses)
  }

  // Role-specific classes
  if (props.roleSpecificClasses && currentUIProfile.value) {
    const roleClass = props.roleSpecificClasses[currentUIProfile.value] || 
                     props.roleSpecificClasses[currentCategory.value || '']
    if (roleClass) {
      classes.push(roleClass)
    }
  }

  // Responsive classes
  if (props.responsiveClasses) {
    const breakpoint = adaptiveUI.currentBreakpoint.value
    const responsiveClass = props.responsiveClasses[breakpoint]
    if (responsiveClass) {
      classes.push(responsiveClass)
    }
  }

  // Density classes
  classes.push(adaptiveUI.getDensityClasses())

  // Role-based theme classes
  if (currentUIProfile.value) {
    classes.push(adaptiveUI.getRoleBasedClasses())
  }

  return classes.join(' ')
})

// Get role-specific content component
const roleSpecificContent = computed(() => {
  if (!props.roleSpecificContent) return null

  const profile = currentUIProfile.value
  const category = currentCategory.value

  return props.roleSpecificContent[profile || ''] || 
         props.roleSpecificContent[category || ''] || 
         null
})

// Determine event name to listen for
const eventName = computed(() => {
  if (!props.adaptEvents || !props.eventMap) return 'click'
  
  const profile = currentUIProfile.value || 'default'
  return props.eventMap[profile] || 'click'
})

// Methods
const shouldShowSlot = (slotName: string): boolean => {
  if (!props.conditionalSlots || !props.conditionalSlots[slotName]) return true
  
  const condition = props.conditionalSlots[slotName]
  return adaptiveUI.shouldShow(condition)
}

const handleEvent = (event: Event) => {
  // Handle role-specific events
  if (props.roleSpecificEvents && currentUIProfile.value) {
    const roleEvents = props.roleSpecificEvents[currentUIProfile.value]
    if (roleEvents) {
      Object.entries(roleEvents).forEach(([eventType, handlerName]) => {
        if (event.type === eventType) {
          console.log(`Role-specific event: ${handlerName}`)
          // Emit role-specific event
          // emit(handlerName, event)
        }
      })
    }
  }
  
  // Pass through original event
  // emit(event.type, event)
}

// Expose component internals for debugging
defineExpose({
  shouldRender,
  adaptedProps,
  computedClasses,
  currentUIProfile,
  currentCategory,
  userContext,
  rolePermissions
})
</script>

<style scoped>
/* Role-specific theme styles */
.admin-theme {
  --theme-primary: theme('colors.red.500');
  --theme-accent: theme('colors.red.100');
}

.agency-theme {
  --theme-primary: theme('colors.blue.500');
  --theme-accent: theme('colors.blue.100');
}

.property-theme {
  --theme-primary: theme('colors.green.500');
  --theme-accent: theme('colors.green.100');
}

.financial-theme {
  --theme-primary: theme('colors.yellow.500');
  --theme-accent: theme('colors.yellow.100');
}

.owner-theme {
  --theme-primary: theme('colors.purple.500');
  --theme-accent: theme('colors.purple.100');
}

.vendor-theme {
  --theme-primary: theme('colors.orange.500');
  --theme-accent: theme('colors.orange.100');
}

.renter-theme {
  --theme-primary: theme('colors.teal.500');
  --theme-accent: theme('colors.teal.100');
}

.default-theme {
  --theme-primary: theme('colors.gray.500');
  --theme-accent: theme('colors.gray.100');
}
</style>