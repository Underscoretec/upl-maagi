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
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('roles.edit.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('roles.edit.subtitle') }}
          </p>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Form -->
    <form v-else-if="role" @submit.prevent="handleSubmit" class="space-y-8">
      <!-- System Role Warning -->
      <div v-if="role.isSystemRole" class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-yellow-400 mt-0.5" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-yellow-800">{{ $t('roles.edit.systemRoleWarningTitle') }}</h3>
            <p class="text-sm text-yellow-700 mt-1">
              {{ $t('roles.edit.systemRoleWarning') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Basic Information -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ $t('roles.form.roleInformation') }}</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label for="name" class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('roles.form.roleName') }}
            </label>
            <input
              id="name"
              v-model="form.name"
              type="text"
              required
              :disabled="role.isSystemRole"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 disabled:bg-gray-50 disabled:text-gray-500"
              :class="{ 'border-red-300': errors.name }"
            />
            <p v-if="errors.name" class="mt-1 text-sm text-red-600">{{ errors.name }}</p>
          </div>

          <div>
            <label for="color" class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('roles.form.roleColor') }}
            </label>
            <div class="flex items-center space-x-3">
              <input
                id="color"
                v-model="form.color"
                type="color"
                required
                class="h-10 w-16 rounded border border-gray-300 cursor-pointer"
                :disabled="role.isSystemRole"
              />
              <input
                v-model="form.color"
                type="text"
                :disabled="role.isSystemRole"
                class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 disabled:bg-gray-50 disabled:text-gray-500"
              />
            </div>
            <p v-if="errors.color" class="mt-1 text-sm text-red-600">{{ errors.color }}</p>
          </div>

          <div class="md:col-span-2">
            <label for="description" class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('roles.form.description') }}
            </label>
            <textarea
              id="description"
              v-model="form.description"
              rows="3"
              required
              :disabled="role.isSystemRole"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 disabled:bg-gray-50 disabled:text-gray-500"
              :class="{ 'border-red-300': errors.description }"
            ></textarea>
            <p v-if="errors.description" class="mt-1 text-sm text-red-600">{{ errors.description }}</p>
          </div>
        </div>
      </div>

      <!-- Role Hierarchy -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ $t('roles.hierarchy.optionalTitle') }}</h2>
        <div>
          <label for="parentRole" class="block text-sm font-medium text-gray-700 mb-1">
            {{ $t('roles.hierarchy.parentRole') }}
          </label>
          <select
            id="parentRole"
            v-model="form.parentRoleId"
            :disabled="role.isSystemRole"
            class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 disabled:bg-gray-50 disabled:text-gray-500"
          >
            <option value="">{{ $t('roles.hierarchy.noParentRole') }}</option>
            <option
              v-for="availableRole in availableParentRoles"
              :key="availableRole.id"
              :value="availableRole.id"
            >
              {{ roleName(availableRole) }}
            </option>
          </select>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('roles.hierarchy.inheritNote') }}
          </p>
        </div>
      </div>

      <!-- Permission Assignment -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('roles.permissions.title') }}</h2>
          <div v-if="!role.isSystemRole" class="flex items-center space-x-3">
            <button
              type="button"
              @click="selectAllPermissions"
              class="text-sm text-primary-600 hover:text-primary-700 font-medium"
            >
              {{ $t('roles.common.selectAll') }}
            </button>
            <button
              type="button"
              @click="clearAllPermissions"
              class="text-sm text-primary-600 hover:text-primary-700 font-medium"
            >
              {{ $t('roles.common.clearAll') }}
            </button>
          </div>
        </div>
        
        <!-- Permission Search -->
        <div class="mb-6">
          <div class="relative">
            <MagnifyingGlassIcon class="h-5 w-5 absolute left-3 top-3 text-gray-400" />
            <input
              v-model="permissionSearch"
              type="text"
              :placeholder="$t('roles.common.searchPermissions')"
              class="pl-10 w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>

        <!-- Permission Categories -->
        <div class="space-y-6">
          <div
            v-for="(permissions, resource) in groupedPermissions"
            :key="resource"
            class="border border-gray-200 rounded-lg"
          >
            <!-- Resource Header -->
            <div
              class="px-4 py-3 bg-gray-50 border-b border-gray-200 flex items-center justify-between cursor-pointer"
              @click="toggleResourceExpansion(resource)"
            >
              <div class="flex items-center space-x-3">
                <ChevronRightIcon
                  class="h-5 w-5 text-gray-400 transition-transform"
                  :class="{ 'rotate-90': expandedResources.has(resource) }"
                />
                <h3 class="text-sm font-medium text-gray-900">{{ categoryLabel(resource) }}</h3>
                <span class="text-xs text-gray-500">({{ $t('roles.permissions.countInline', permissions.length) }})</span>
              </div>
              <div v-if="!role.isSystemRole" class="flex items-center space-x-2">
                <span class="text-xs text-gray-500">
                  {{ $t('roles.permissions.selectedCount', { selected: getSelectedCount(resource), total: permissions.length }) }}
                </span>
                <button
                  type="button"
                  @click.stop="toggleAllInResource(resource)"
                  class="text-xs text-primary-600 hover:text-primary-700 font-medium"
                >
                  {{ getSelectedCount(resource) === permissions.length ? $t('roles.common.deselectAll') : $t('roles.common.selectAll') }}
                </button>
              </div>
            </div>

            <!-- Permissions List -->
            <div
              v-if="expandedResources.has(resource)"
              class="p-4 space-y-3"
            >
              <div
                v-for="permission in permissions"
                :key="permission.id"
                class="flex items-center space-x-3"
                :title="permission.slug || permission.name"
              >
                <input
                  :id="`permission-${permission.id}`"
                  type="checkbox"
                  :checked="form.permissions.includes(permission.id)"
                  :disabled="role.isSystemRole"
                  @change="togglePermission(permission.id)"
                  class="rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                />
                <label
                  :for="`permission-${permission.id}`"
                  class="text-sm font-medium text-gray-900 cursor-pointer"
                  :class="{ 'cursor-not-allowed text-gray-500': role.isSystemRole }"
                >
                  {{ primaryLabel(permission) }}
                </label>
                <span v-if="scopeLabel(permission)" class="text-xs text-gray-600 bg-gray-100 px-2 py-0.5 rounded-full">
                  {{ scopeLabel(permission) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <p v-if="errors.permissions" class="mt-4 text-sm text-red-600">{{ errors.permissions }}</p>
      </div>

      <!-- Preview -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-6">{{ $t('roles.preview.title') }}</h2>
        <div class="flex items-start space-x-4 p-4 border border-gray-200 rounded-lg">
          <div
            class="w-12 h-12 rounded-lg flex items-center justify-center text-white text-lg font-bold"
            :style="{ backgroundColor: form.color || '#6B7280' }"
          >
            {{ form.name ? form.name.charAt(0).toUpperCase() : 'R' }}
          </div>
          <div class="flex-1">
            <h3 class="text-lg font-medium text-gray-900">
              {{ form.name || $t('roles.preview.roleNamePlaceholder') }}
            </h3>
            <p class="text-gray-600 mt-1">
              {{ form.description || $t('roles.preview.descriptionPlaceholder') }}
            </p>
            <div class="flex items-center space-x-4 mt-3">
              <span class="text-sm text-gray-500">
                {{ $t('roles.common.permissionsSelected', form.permissions.length) }}
              </span>
              <span v-if="form.parentRoleId" class="text-sm text-gray-500">
                {{ $t('roles.common.inheritsFrom', { name: getParentRoleName(form.parentRoleId) }) }}
              </span>
              <span class="text-sm text-gray-500">
                {{ $t('roles.common.usersAssignedCount', role.userCount) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Form Actions -->
      <div class="flex items-center justify-end space-x-4 pt-6">
        <button
          type="button"
          @click="$router.go(-1)"
          class="px-6 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          {{ $t('roles.common.cancel') }}
        </button>
        <button
          type="submit"
          :disabled="submitting || role.isSystemRole"
          class="px-6 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="submitting" class="flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ $t('roles.edit.updating') }}
          </span>
          <span v-else>{{ role.isSystemRole ? $t('roles.edit.readOnly') : $t('roles.edit.updateRole') }}</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  MagnifyingGlassIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { RoleService } from '@/services/roleService'
import type { Role, Permission, UpdateRoleRequest } from '@/types/user'
import { usePermissionLabels } from '@/composables/usePermissionLabels'

const router = useRouter()
const route = useRoute()
const { t, te } = useI18n()
const { groupKey, categoryLabel, scopeLabel, primaryLabel } = usePermissionLabels()

// Localize a role's display name via slug, falling back to the API-provided name
const roleName = (r: Role) => (r.slug && te('roles.' + r.slug) ? t('roles.' + r.slug) : r.name)

// Data
const role = ref<Role | null>(null)
const permissions = ref<Permission[]>([])
const availableRoles = ref<Role[]>([])
const loading = ref(true)
const submitting = ref(false)
const errors = ref<Record<string, string>>({})
const permissionSearch = ref('')
const expandedResources = ref<Set<string>>(new Set())

// Form data
const form = reactive<UpdateRoleRequest & { permissions: string[] }>({
  name: '',
  description: '',
  color: '#2563EB',
  permissions: [],
  parentRoleId: ''
})

// Computed
const filteredPermissions = computed(() => {
  if (!permissionSearch.value) return permissions.value
  
  const query = permissionSearch.value.toLowerCase()
  return permissions.value.filter(permission =>
    matchesSearch(primaryLabel(permission), query) ||
    matchesSearch(scopeLabel(permission), query) ||
    matchesSearch(categoryLabel(groupKey(permission)), query) ||
    matchesSearch(permission.slug, query)
  )
})

const groupedPermissions = computed(() => {
  const groups: Record<string, Permission[]> = {}

  filteredPermissions.value.forEach(permission => {
    const key = groupKey(permission)
    if (!groups[key]) {
      groups[key] = []
    }
    groups[key].push(permission)
  })

  // Sort permissions within each group by their localized label
  Object.keys(groups).forEach(resource => {
    groups[resource].sort((a, b) => primaryLabel(a).localeCompare(primaryLabel(b)))
  })

  return groups
})

const availableParentRoles = computed(() => {
  return availableRoles.value.filter(r => 
    !r.isSystemRole && 
    r.id !== role.value?.id && 
    r.parentRoleId !== role.value?.id // Prevent circular references
  )
})

// Methods
const loadData = async () => {
  const roleId = route.params.id as string
  if (!roleId) {
    router.push({ name: 'roles-list' })
    return
  }

  loading.value = true
  try {
    const [roleData, permissionsData, rolesData] = await Promise.all([
      RoleService.getRoleById(roleId),
      RoleService.getPermissions(),
      RoleService.getRoles()
    ])
    
    role.value = roleData
    permissions.value = permissionsData
    availableRoles.value = rolesData
    
    // Populate form with role data
    Object.assign(form, {
      name: role.value.name,
      description: role.value.description,
      color: role.value.color,
      permissions: role.value.permissions.map(p => p.id),
      parentRoleId: role.value.parentRoleId || ''
    })
    
    // Auto-expand first few resource groups
    const resources = Object.keys(groupedPermissions.value).slice(0, 3)
    expandedResources.value = new Set(resources)
  } catch (error) {
    console.error('Failed to load data:', error)
    router.push({ name: 'roles-list' })
  } finally {
    loading.value = false
  }
}

const toggleResourceExpansion = (resource: string) => {
  if (expandedResources.value.has(resource)) {
    expandedResources.value.delete(resource)
  } else {
    expandedResources.value.add(resource)
  }
}

const togglePermission = (permissionId: string) => {
  const index = form.permissions.indexOf(permissionId)
  if (index > -1) {
    form.permissions.splice(index, 1)
  } else {
    form.permissions.push(permissionId)
  }
}

const toggleAllInResource = (resource: string) => {
  const resourcePermissions = groupedPermissions.value[resource] || []
  const selectedInResource = resourcePermissions.filter(p => 
    form.permissions.includes(p.id)
  )
  
  if (selectedInResource.length === resourcePermissions.length) {
    // Deselect all in this resource
    resourcePermissions.forEach(permission => {
      const index = form.permissions.indexOf(permission.id)
      if (index > -1) {
        form.permissions.splice(index, 1)
      }
    })
  } else {
    // Select all in this resource
    resourcePermissions.forEach(permission => {
      if (!form.permissions.includes(permission.id)) {
        form.permissions.push(permission.id)
      }
    })
  }
}

const selectAllPermissions = () => {
  form.permissions = permissions.value.map(p => p.id)
}

const clearAllPermissions = () => {
  form.permissions = []
}

const getSelectedCount = (resource: string): number => {
  const resourcePermissions = groupedPermissions.value[resource] || []
  return resourcePermissions.filter(p => form.permissions.includes(p.id)).length
}

const getParentRoleName = (parentRoleId: string): string => {
  const parentRole = availableRoles.value.find(r => r.id === parentRoleId)
  return parentRole ? roleName(parentRole) : t('roles.common.unknownRole')
}

const validateForm = (): boolean => {
  errors.value = {}

  if (!form.name?.trim()) {
    errors.value.name = t('roles.form.errors.nameRequired')
  }

  if (!form.description?.trim()) {
    errors.value.description = t('roles.form.errors.descriptionRequired')
  }

  if (!form.color) {
    errors.value.color = t('roles.form.errors.colorRequired')
  }

  if (form.permissions.length === 0) {
    errors.value.permissions = t('roles.form.errors.permissionsRequired')
  }

  return Object.keys(errors.value).length === 0
}

const handleSubmit = async () => {
  if (!validateForm() || !role.value || role.value.isSystemRole) {
    return
  }

  submitting.value = true
  try {
    const updateData: UpdateRoleRequest = {
      name: form.name,
      description: form.description,
      color: form.color,
      permissions: form.permissions,
      parentRoleId: form.parentRoleId || undefined
    }

    await RoleService.updateRole(role.value.id, updateData)
    router.push({ name: 'roles-detail', params: { id: role.value.id } })
  } catch (error) {
    console.error('Failed to update role:', error)
  } finally {
    submitting.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadData()
})
</script>