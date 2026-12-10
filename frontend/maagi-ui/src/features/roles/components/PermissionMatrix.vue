<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8">
      <div class="flex items-center space-x-4">
        <button
          @click="$router.go(-1)"
          class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
        >
          <ArrowLeftIcon class="h-5 w-5" />
        </button>
        <div>
          <h1 class="text-2xl font-bold text-gray-900">Permission Matrix</h1>
          <p class="mt-1 text-sm text-gray-500">
            View and manage permissions across all roles
          </p>
        </div>
      </div>
    </div>

    <!-- Controls -->
    <div class="bg-white rounded-lg shadow mb-6">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">Matrix Controls</h2>
          <div class="flex items-center space-x-3">
            <button
              @click="expandAll"
              class="text-sm text-primary-600 hover:text-primary-700"
            >
              Expand All
            </button>
            <button
              @click="collapseAll"
              class="text-sm text-primary-600 hover:text-primary-700"
            >
              Collapse All
            </button>
            <button
              @click="exportMatrix"
              class="inline-flex items-center px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
            >
              <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
              Export
            </button>
          </div>
        </div>
      </div>
      <div class="px-6 py-4">
        <div class="flex items-center space-x-4">
          <div class="flex-1">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Search roles or permissions..."
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
          <div>
            <select
              v-model="filterResource"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">All Resources</option>
              <option v-for="resource in availableResources" :key="resource" :value="resource">
                {{ resource }}
              </option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Permission Matrix -->
    <div v-else class="bg-white rounded-lg shadow overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-4 text-left text-xs font-medium text-gray-500 uppercase tracking-wider sticky left-0 bg-gray-50 z-10">
                <div class="flex items-center space-x-2">
                  <span>Role / Permission</span>
                  <button
                    @click="toggleAllPermissions"
                    class="text-primary-600 hover:text-primary-700"
                    :title="allPermissionsSelected ? 'Deselect All' : 'Select All'"
                  >
                    <CheckIcon v-if="allPermissionsSelected" class="h-4 w-4" />
                    <Square3Stack3DIcon v-else class="h-4 w-4" />
                  </button>
                </div>
              </th>
              <th
                v-for="permission in filteredPermissions"
                :key="permission.id"
                class="px-3 py-4 text-center text-xs font-medium text-gray-500 uppercase tracking-wider min-w-32"
              >
                <div class="transform -rotate-45 origin-center">
                  <div class="flex items-center justify-center">
                    <span class="truncate max-w-24" :title="permission.name">
                      {{ permission.name }}
                    </span>
                  </div>
                </div>
              </th>
            </tr>
            <tr class="bg-gray-50 border-t border-gray-200">
              <th class="px-6 py-2 text-left text-xs text-gray-400 sticky left-0 bg-gray-50 z-10">
                Resource
              </th>
              <td
                v-for="permission in filteredPermissions"
                :key="`resource-${permission.id}`"
                class="px-3 py-2 text-center text-xs text-gray-400"
              >
                {{ permission.resource }}
              </td>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="role in filteredRoles"
              :key="role.id"
              class="hover:bg-gray-50"
            >
              <td class="px-6 py-4 whitespace-nowrap sticky left-0 bg-white z-10 border-r border-gray-200">
                <div class="flex items-center space-x-3">
                  <div
                    class="w-8 h-8 rounded-md flex items-center justify-center text-white text-sm font-medium"
                    :style="{ backgroundColor: role.color }"
                  >
                    {{ role.name.charAt(0).toUpperCase() }}
                  </div>
                  <div>
                    <div class="text-sm font-medium text-gray-900">{{ role.name }}</div>
                    <div class="text-xs text-gray-500">
                      {{ role.isSystemRole ? 'System' : 'Custom' }} • {{ role.userCount }} users
                    </div>
                  </div>
                </div>
              </td>
              <td
                v-for="permission in filteredPermissions"
                :key="`${role.id}-${permission.id}`"
                class="px-3 py-4 text-center"
              >
                <input
                  type="checkbox"
                  :checked="hasPermission(role, permission)"
                  @change="togglePermission(role, permission, $event)"
                  :disabled="role.isSystemRole"
                  class="rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  :class="{
                    'bg-green-100 border-green-300': hasPermission(role, permission) && !role.isSystemRole,
                    'bg-blue-100 border-blue-300': hasPermission(role, permission) && role.isSystemRole
                  }"
                />
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Legend -->
    <div class="mt-6 bg-gray-50 rounded-lg p-4">
      <h3 class="text-sm font-medium text-gray-900 mb-3">Legend</h3>
      <div class="flex items-center space-x-6">
        <div class="flex items-center space-x-2">
          <input type="checkbox" checked disabled class="rounded border-gray-300 text-primary-600 bg-green-100 border-green-300" />
          <span class="text-sm text-gray-700">Custom role permission (editable)</span>
        </div>
        <div class="flex items-center space-x-2">
          <input type="checkbox" checked disabled class="rounded border-gray-300 text-primary-600 bg-blue-100 border-blue-300" />
          <span class="text-sm text-gray-700">System role permission (read-only)</span>
        </div>
        <div class="flex items-center space-x-2">
          <input type="checkbox" disabled class="rounded border-gray-300 text-gray-400" />
          <span class="text-sm text-gray-700">Permission not granted</span>
        </div>
      </div>
    </div>

    <!-- Permission Details Panel -->
    <div v-if="selectedPermission" class="fixed inset-y-0 right-0 w-96 bg-white shadow-xl z-50 overflow-y-auto">
      <div class="p-6">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-medium text-gray-900">Permission Details</h3>
          <button
            @click="selectedPermission = null"
            class="text-gray-400 hover:text-gray-600"
          >
            <XMarkIcon class="h-5 w-5" />
          </button>
        </div>
        
        <div class="space-y-4">
          <div>
            <div class="text-sm font-medium text-gray-700">Name</div>
            <div class="text-gray-900">{{ selectedPermission.name }}</div>
          </div>
          
          <div>
            <div class="text-sm font-medium text-gray-700">Resource</div>
            <div class="text-gray-900">{{ selectedPermission.resource }}</div>
          </div>
          
          <div>
            <div class="text-sm font-medium text-gray-700">Action</div>
            <div class="text-gray-900">{{ selectedPermission.action }}</div>
          </div>
          
          <div>
            <div class="text-sm font-medium text-gray-700">Scope</div>
            <div class="text-gray-900">{{ selectedPermission.scope }}</div>
          </div>
          
          <div v-if="selectedPermission.description">
            <div class="text-sm font-medium text-gray-700">Description</div>
            <div class="text-gray-900">{{ selectedPermission.description }}</div>
          </div>
          
          <div>
            <div class="text-sm font-medium text-gray-700">Roles with this permission</div>
            <div class="mt-2 space-y-2">
              <div
                v-for="role in rolesWithPermission(selectedPermission)"
                :key="role.id"
                class="flex items-center space-x-2 p-2 bg-gray-50 rounded-md"
              >
                <div
                  class="w-6 h-6 rounded-md flex items-center justify-center text-white text-xs font-medium"
                  :style="{ backgroundColor: role.color }"
                >
                  {{ role.name.charAt(0).toUpperCase() }}
                </div>
                <span class="text-sm text-gray-900">{{ role.name }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Overlay for permission details panel -->
    <div
      v-if="selectedPermission"
      class="fixed inset-0 bg-black bg-opacity-25 z-40"
      @click="selectedPermission = null"
    ></div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  CheckIcon,
  Square3Stack3DIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { UserService } from '@/services/userService'
import type { Role, Permission } from '@/types/user'

// Data
const roles = ref<Role[]>([])
const permissions = ref<Permission[]>([])
const loading = ref(true)
const searchQuery = ref('')
const filterResource = ref('')
const selectedPermission = ref<Permission | null>(null)
const expandedResources = ref<Set<string>>(new Set())

// Computed
const availableResources = computed(() => {
  const resources = new Set(permissions.value.map(p => p.resource))
  return Array.from(resources).sort()
})

const filteredRoles = computed(() => {
  if (!searchQuery.value) return roles.value
  
  const query = searchQuery.value.toLowerCase()
  return roles.value.filter(role =>
    matchesSearch(role.name, query) ||
    matchesSearch(role.description, query)
  )
})

const filteredPermissions = computed(() => {
  let filtered = permissions.value

  if (filterResource.value) {
    filtered = filtered.filter(p => p.resource === filterResource.value)
  }

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(p =>
      matchesSearch(p.name, query) ||
      matchesSearch(p.resource, query) ||
      matchesSearch(p.action, query)
    )
  }

  return filtered.sort((a, b) => {
    if (a.resource !== b.resource) {
      return a.resource.localeCompare(b.resource)
    }
    return a.name.localeCompare(b.name)
  })
})

const allPermissionsSelected = computed(() => {
  return filteredRoles.value.every(role =>
    filteredPermissions.value.every(permission =>
      hasPermission(role, permission)
    )
  )
})

// Methods
const loadData = async () => {
  loading.value = true
  try {
    const [rolesData, permissionsData] = await Promise.all([
      UserService.getRoles(),
      UserService.getPermissions()
    ])
    roles.value = rolesData
    permissions.value = permissionsData
  } catch (error) {
    console.error('Failed to load data:', error)
  } finally {
    loading.value = false
  }
}

const hasPermission = (role: Role, permission: Permission): boolean => {
  return role.permissions.some(p => p.id === permission.id)
}

const togglePermission = async (role: Role, permission: Permission, event: Event) => {
  if (role.isSystemRole) return

  const target = event.target as HTMLInputElement
  const hasPermissionNow = target.checked

  try {
    // Update local state immediately for better UX
    const roleIndex = roles.value.findIndex(r => r.id === role.id)
    if (roleIndex !== -1) {
      if (hasPermissionNow) {
        if (!roles.value[roleIndex].permissions.some(p => p.id === permission.id)) {
          roles.value[roleIndex].permissions.push(permission)
        }
      } else {
        roles.value[roleIndex].permissions = roles.value[roleIndex].permissions.filter(
          p => p.id !== permission.id
        )
      }
    }

    // Here you would typically make an API call to update the role permissions
    // await RoleService.updateRolePermissions(role.id, updatedPermissions)
  } catch (error) {
    console.error('Failed to update permission:', error)
    // Revert the change on error
    target.checked = !hasPermissionNow
  }
}

const toggleAllPermissions = () => {
  const shouldSelectAll = !allPermissionsSelected.value
  
  filteredRoles.value.forEach(role => {
    if (role.isSystemRole) return
    
    const roleIndex = roles.value.findIndex(r => r.id === role.id)
    if (roleIndex !== -1) {
      if (shouldSelectAll) {
        // Add all filtered permissions
        const newPermissions = [...role.permissions]
        filteredPermissions.value.forEach(permission => {
          if (!newPermissions.some(p => p.id === permission.id)) {
            newPermissions.push(permission)
          }
        })
        roles.value[roleIndex].permissions = newPermissions
      } else {
        // Remove all filtered permissions
        roles.value[roleIndex].permissions = role.permissions.filter(
          p => !filteredPermissions.value.some(fp => fp.id === p.id)
        )
      }
    }
  })
}

const rolesWithPermission = (permission: Permission): Role[] => {
  return roles.value.filter(role => hasPermission(role, permission))
}

const expandAll = () => {
  expandedResources.value = new Set(availableResources.value)
}

const collapseAll = () => {
  expandedResources.value.clear()
}

const exportMatrix = () => {
  try {
    const matrix = {
      roles: roles.value.map(role => ({
        id: role.id,
        name: role.name,
        permissions: role.permissions.map(p => p.id)
      })),
      permissions: permissions.value,
      exportedAt: new Date().toISOString()
    }
    
    const data = JSON.stringify(matrix, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `permission-matrix-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Export failed:', error)
  }
}

// Lifecycle
onMounted(() => {
  loadData()
})
</script>