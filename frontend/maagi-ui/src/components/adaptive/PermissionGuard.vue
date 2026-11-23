<!--
  PermissionGuard Component
  
  A universal wrapper component that conditionally renders its content based on
  user permissions, roles, and other contextual factors from the unified role system.
-->
<template>
  <div v-if="shouldRender" :class="wrapperClass">
    <slot />
  </div>
  <div v-else-if="$slots.fallback" :class="fallbackClass">
    <slot name="fallback" />
  </div>
</template>

<script setup lang="ts">
import { computed, type PropType } from 'vue'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import type { RoleCategory, UIProfile } from '@/types/roles'

// Props interface
interface Props {
  // Permission-based access
  requiresPermission?: string | { resource: string; action: string }
  requiresAnyPermission?: string[]
  requiresAllPermissions?: string[]
  
  // Role-based access
  requiresRole?: string | string[]
  requiresAnyRole?: string[]
  requiresAllRoles?: string[]
  
  // Category-based access
  requiresCategory?: RoleCategory | RoleCategory[]
  
  // UI Profile-based access
  requiresUIProfile?: UIProfile | UIProfile[]
  
  // Organization-based access
  requiresOrganizationType?: 'agency' | 'individual_owner' | 'service_provider'
  
  // Authentication requirement
  requiresAuth?: boolean
  
  // Custom condition function
  customCondition?: () => boolean
  
  // Fallback behavior
  showFallback?: boolean
  
  // CSS classes
  wrapperClass?: string
  fallbackClass?: string
  
  // Debugging
  debug?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  requiresAuth: true,
  showFallback: false,
  debug: false
})

// Composables
const userContext = useUserContext()
const rolePermissions = useRolePermissions()

// Computed: Check if component should render
const shouldRender = computed(() => {
  const checks: boolean[] = []
  
  // Authentication check
  if (props.requiresAuth && !userContext.isAuthenticated) {
    if (props.debug) console.debug('PermissionGuard: Authentication required but user not authenticated')
    return false
  }
  
  // Permission checks
  if (props.requiresPermission) {
    if (typeof props.requiresPermission === 'string') {
      const [resource, action] = props.requiresPermission.split(':')
      checks.push(rolePermissions.hasPermission(resource, action))
    } else {
      const { resource, action } = props.requiresPermission
      checks.push(rolePermissions.hasPermission(resource, action))
    }
  }
  
  if (props.requiresAnyPermission) {
    const hasAnyPermission = props.requiresAnyPermission.some(permission => {
      const [resource, action] = permission.split(':')
      return rolePermissions.hasPermission(resource, action)
    })
    checks.push(hasAnyPermission)
  }
  
  if (props.requiresAllPermissions) {
    const hasAllPermissions = props.requiresAllPermissions.every(permission => {
      const [resource, action] = permission.split(':')
      return rolePermissions.hasPermission(resource, action)
    })
    checks.push(hasAllPermissions)
  }
  
  // Role checks
  if (props.requiresRole) {
    const roles = Array.isArray(props.requiresRole) ? props.requiresRole : [props.requiresRole]
    const hasRole = roles.some(role => rolePermissions.hasRole(role))
    checks.push(hasRole)
  }
  
  if (props.requiresAnyRole) {
    const hasAnyRole = props.requiresAnyRole.some(role => rolePermissions.hasRole(role))
    checks.push(hasAnyRole)
  }
  
  if (props.requiresAllRoles) {
    const hasAllRoles = props.requiresAllRoles.every(role => rolePermissions.hasRole(role))
    checks.push(hasAllRoles)
  }
  
  // Category checks
  if (props.requiresCategory) {
    const categories = Array.isArray(props.requiresCategory) ? props.requiresCategory : [props.requiresCategory]
    const primaryRole = userContext.primaryRole.value
    const hasCategory = primaryRole && categories.includes(primaryRole.category)
    checks.push(!!hasCategory)
  }

  // UI Profile checks
  if (props.requiresUIProfile) {
    const profiles = Array.isArray(props.requiresUIProfile) ? props.requiresUIProfile : [props.requiresUIProfile]
    const userProfile = userContext.primaryRole.value?.uiProfile
    const hasProfile = userProfile && profiles.includes(userProfile)
    checks.push(!!hasProfile)
  }

  // Organization type checks
  if (props.requiresOrganizationType) {
    const orgType = userContext.organizationContext.value.organizationType
    checks.push(orgType === props.requiresOrganizationType)
  }
  
  // Custom condition check
  if (props.customCondition) {
    checks.push(props.customCondition())
  }
  
  // All checks must pass
  const result = checks.length === 0 ? true : checks.every(check => check)
  
  if (props.debug) {
    console.debug('PermissionGuard checks:', {
      checks,
      result,
      user: userContext.user.value?.email,
      primaryRole: userContext.primaryRole.value?.slug
    })
  }
  
  return result
})

// Expose for debugging
defineExpose({
  shouldRender,
  userContext,
  rolePermissions
})
</script>