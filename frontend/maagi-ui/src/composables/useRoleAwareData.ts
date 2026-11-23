/**
 * Role-Aware Data Fetching Composable
 * 
 * Optimizes data fetching based on user roles and permissions.
 * Automatically adjusts query parameters and caches data appropriately.
 */

import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import type { UIProfile, RoleCategory } from '@/types/roles'

export interface RoleAwareQueryConfig {
  baseQuery: () => Promise<any>
  roleQueries?: {
    [key in UIProfile | RoleCategory | string]?: () => Promise<any>
  }
  permissions?: {
    read: string
    filter?: string
  }
  scope?: 'own' | 'department' | 'organization' | 'global'
  cacheKey?: string
  autoRefresh?: boolean
  refreshInterval?: number
}

export function useRoleAwareData<T = any>(config: RoleAwareQueryConfig) {
  const userContext = useUserContext()
  const rolePermissions = useRolePermissions()
  
  const data = ref<T | null>(null)
  const loading = ref(false)
  const error = ref<Error | null>(null)
  const lastFetch = ref<Date | null>(null)
  
  let refreshTimer: NodeJS.Timeout | null = null

  // Computed: Effective query based on role
  const effectiveQuery = computed(() => {
    const currentProfile = userContext.uiProfile.value
    const primaryRole = userContext.primaryRole.value
    
    // Check permissions first
    if (config.permissions?.read) {
      const [resource, action] = config.permissions.read.split(':')
      if (!rolePermissions.hasPermission(resource, action)) {
        return null
      }
    }
    
    // Return role-specific query if available
    const roleQuery = 
      config.roleQueries?.[currentProfile] ||
      config.roleQueries?.[primaryRole?.category] ||
      config.roleQueries?.[primaryRole?.slug]
      
    return roleQuery || config.baseQuery
  })

  // Computed: Cache key with role context
  const roleAwareCacheKey = computed(() => {
    const baseKey = config.cacheKey || 'default'
    const roleInfo = {
      profile: userContext.uiProfile.value,
      userId: userContext.userContext.value.user.id,
      orgId: userContext.userContext.value.organizationContext.organizationId
    }
    return `${baseKey}:${JSON.stringify(roleInfo)}`
  })

  const fetchData = async () => {
    const query = effectiveQuery.value
    if (!query) {
      data.value = null
      return
    }

    loading.value = true
    error.value = null

    try {
      const result = await query()
      data.value = result
      lastFetch.value = new Date()
    } catch (err) {
      error.value = err as Error
    } finally {
      loading.value = false
    }
  }

  const refresh = () => fetchData()

  // Setup auto-refresh
  const setupAutoRefresh = () => {
    if (config.autoRefresh && config.refreshInterval) {
      refreshTimer = setInterval(refresh, config.refreshInterval)
    }
  }

  const clearAutoRefresh = () => {
    if (refreshTimer) {
      clearInterval(refreshTimer)
      refreshTimer = null
    }
  }

  // Watch for role changes
  watch([
    () => userContext.uiProfile.value,
    () => userContext.primaryRole.value?.id
  ], () => {
    fetchData()
  }, { deep: true })

  onMounted(() => {
    fetchData()
    setupAutoRefresh()
  })

  onUnmounted(() => {
    clearAutoRefresh()
  })

  return {
    data: readonly(data),
    loading: readonly(loading),
    error: readonly(error),
    lastFetch: readonly(lastFetch),
    refresh,
    fetchData
  }
}