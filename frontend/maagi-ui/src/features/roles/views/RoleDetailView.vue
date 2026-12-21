<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <button
            @click="$router.go(-1)"
            class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
          >
            <ArrowLeftIcon class="h-5 w-5" />
          </button>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ $t('roles.detail.title') }}</h1>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('roles.detail.subtitle') }}
            </p>
          </div>
        </div>
        <div v-if="role" class="flex items-center space-x-3">
          <button
            @click="duplicateRole"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <DocumentDuplicateIcon class="h-4 w-4 mr-2" />
            {{ $t('roles.common.duplicate') }}
          </button>
          <router-link
            v-if="!role.isSystemRole"
            :to="{ name: 'roles-edit', params: { id: role.id } }"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <PencilIcon class="h-4 w-4 mr-2" />
            {{ $t('roles.detail.editRole') }}
          </router-link>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Role Details -->
    <div v-else-if="role" class="space-y-8">
      <!-- Role Overview -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-start space-x-6">
          <div
            class="w-20 h-20 rounded-lg flex items-center justify-center text-white text-2xl font-bold"
            :style="{ backgroundColor: role.color }"
          >
            {{ roleName(role).charAt(0).toUpperCase() }}
          </div>
          <div class="flex-1">
            <div class="flex items-center space-x-4">
              <h2 class="text-2xl font-bold text-gray-900">{{ roleName(role) }}</h2>
              <span
                class="inline-flex px-3 py-1 text-sm font-semibold rounded-full"
                :class="role.isSystemRole ? 'bg-blue-100 text-blue-800' : 'bg-green-100 text-green-800'"
              >
                {{ role.isSystemRole ? $t('roles.common.systemRoleFull') : $t('roles.common.customRoleFull') }}
              </span>
            </div>
            <p class="text-gray-600 mt-2">{{ roleDescription(role) }}</p>
            <div class="flex items-center space-x-6 mt-4">
              <div class="text-sm text-gray-500">
                <span class="font-medium text-gray-900">{{ role.userCount }}</span>
                {{ $t('roles.detail.usersAssignedLabel', role.userCount) }}
              </div>
              <div class="text-sm text-gray-500">
                <span class="font-medium text-gray-900">{{ role.permissions.length }}</span>
                {{ $t('roles.common.permissionLabel', role.permissions.length) }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('roles.detail.created', { date: formatDate(role.createdAt) }) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Role Hierarchy -->
      <div v-if="role.parentRoleId || childRoles.length > 0" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">{{ $t('roles.hierarchy.title') }}</h3>

        <!-- Parent Role -->
        <div v-if="parentRole" class="mb-6">
          <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('roles.hierarchy.parentRole') }}</h4>
          <div class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg">
            <div
              class="w-8 h-8 rounded-md flex items-center justify-center text-white text-sm font-medium"
              :style="{ backgroundColor: parentRole.color }"
            >
              {{ roleName(parentRole).charAt(0).toUpperCase() }}
            </div>
            <div>
              <div class="text-sm font-medium text-gray-900">{{ roleName(parentRole) }}</div>
              <div class="text-xs text-gray-500">{{ roleDescription(parentRole) }}</div>
            </div>
          </div>
        </div>

        <!-- Child Roles -->
        <div v-if="childRoles.length > 0">
          <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('roles.hierarchy.childRoles') }}</h4>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div
              v-for="childRole in childRoles"
              :key="childRole.id"
              class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg cursor-pointer hover:bg-gray-100"
              @click="$router.push({ name: 'roles-detail', params: { id: childRole.id } })"
            >
              <div
                class="w-8 h-8 rounded-md flex items-center justify-center text-white text-sm font-medium"
                :style="{ backgroundColor: childRole.color }"
              >
                {{ roleName(childRole).charAt(0).toUpperCase() }}
              </div>
              <div>
                <div class="text-sm font-medium text-gray-900">{{ roleName(childRole) }}</div>
                <div class="text-xs text-gray-500">{{ childRole.userCount }} {{ $t('roles.common.userLabel', childRole.userCount) }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Permissions -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-medium text-gray-900">{{ $t('roles.permissions.title') }}</h3>
          <div class="flex items-center space-x-3">
            <div class="relative">
              <MagnifyingGlassIcon class="h-5 w-5 absolute left-3 top-3 text-gray-400" />
              <input
                v-model="permissionSearch"
                type="text"
                :placeholder="$t('roles.common.searchPermissions')"
                class="pl-10 w-64 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
          </div>
        </div>

        <!-- Permission Categories -->
        <div v-if="filteredGroupedPermissions && Object.keys(filteredGroupedPermissions).length > 0" class="space-y-6">
          <div
            v-for="(permissions, resource) in filteredGroupedPermissions"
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
                <h4 class="text-sm font-medium text-gray-900">{{ categoryLabel(resource) }}</h4>
                <span class="text-xs text-gray-500">({{ $t('roles.permissions.countInline', permissions.length) }})</span>
              </div>
            </div>

            <!-- Permissions List -->
            <div
              v-if="expandedResources.has(resource)"
              class="p-4 space-y-2"
            >
              <div
                v-for="permission in permissions"
                :key="permission.id"
                class="flex items-center space-x-3 p-2.5 bg-gray-50 rounded-lg"
                :title="permission.slug || permission.name"
              >
                <div class="w-5 h-5 rounded bg-green-100 flex items-center justify-center flex-shrink-0">
                  <CheckIcon class="h-3.5 w-3.5 text-green-600" />
                </div>
                <span class="text-sm font-medium text-gray-900">{{ primaryLabel(permission) }}</span>
                <span
                  v-if="scopeLabel(permission)"
                  class="text-xs text-gray-600 bg-gray-200 px-2 py-0.5 rounded-full"
                >
                  {{ scopeLabel(permission) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="text-center py-8">
          <LockClosedIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('roles.permissions.emptyTitle') }}</h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ permissionSearch ? $t('roles.common.tryAdjustingSearch') : $t('roles.permissions.emptyDescription') }}
          </p>
        </div>
      </div>

      <!-- Inherited Permissions -->
      <div v-if="inheritedPermissions.length > 0" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-6">
          {{ $t('roles.permissions.inheritedTitle') }}
          <span class="text-sm font-normal text-gray-500">{{ $t('roles.permissions.inheritedFrom', { name: parentRole ? roleName(parentRole) : '' }) }}</span>
        </h3>
        
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="permission in inheritedPermissions"
            :key="`inherited-${permission.id}`"
            class="flex items-center space-x-3 p-3 bg-blue-50 rounded-lg border border-blue-200"
            :title="permission.slug || permission.name"
          >
            <div class="w-5 h-5 rounded bg-blue-100 flex items-center justify-center flex-shrink-0">
              <ArrowDownIcon class="h-3.5 w-3.5 text-blue-600" />
            </div>
            <span class="text-sm font-medium text-gray-900">{{ categoryLabel(groupKey(permission)) }} · {{ primaryLabel(permission) }}</span>
            <span v-if="scopeLabel(permission)" class="text-xs text-blue-700 bg-blue-100 px-2 py-0.5 rounded-full">
              {{ scopeLabel(permission) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Assigned Users -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-medium text-gray-900">
            {{ $t('roles.detail.assignedUsers') }}
            <span v-if="!loadingUsers" class="text-sm font-normal text-gray-500">({{ assignedUsers.length }})</span>
          </h3>
          <div class="flex items-center space-x-3">
            <button
              v-if="assignedUsers.length > 0"
              @click="loadAssignedUsers"
              :disabled="loadingUsers"
              class="text-sm text-primary-600 hover:text-primary-700 disabled:opacity-50"
            >
              <svg v-if="loadingUsers" class="animate-spin h-4 w-4 inline-block mr-1" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ loadingUsers ? $t('roles.common.refreshing') : $t('roles.common.refresh') }}
            </button>
          </div>
        </div>

        <div v-if="loadingUsers && assignedUsers.length === 0" class="text-center py-8">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto mb-3"></div>
          <p class="text-sm text-gray-500">{{ $t('roles.detail.loadingUsers') }}</p>
        </div>

        <div v-else-if="assignedUsers.length > 0" class="space-y-4">
          <!-- User Grid - Show limited users initially -->
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <div
              v-for="user in displayedUsers"
              :key="user.id"
              class="flex items-center space-x-3 p-3 border border-gray-200 rounded-lg hover:bg-gray-50 cursor-pointer transition-colors group"
              @click="viewUser(user.id)"
            >
              <div class="w-10 h-10 rounded-full bg-primary-600 flex items-center justify-center text-white font-medium text-sm flex-shrink-0">
                {{ user.initials }}
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-sm font-medium text-gray-900 truncate group-hover:text-primary-600">
                  {{ user.fullName }}
                </div>
                <div class="text-xs text-gray-500 truncate">{{ user.email }}</div>
              </div>
              <ChevronRightIcon class="h-4 w-4 text-gray-400 opacity-0 group-hover:opacity-100 transition-opacity" />
            </div>
          </div>

          <!-- Pagination Footer -->
          <div class="flex items-center justify-between pt-4 border-t border-gray-200">
            <p class="text-sm text-gray-500">
              {{ $t('roles.detail.showingUsers', { shown: displayedUsers.length, total: assignedUsers.length }, assignedUsers.length) }}
            </p>
            <div class="flex items-center space-x-2">
              <button
                v-if="!showAllUsers && assignedUsers.length > usersPerPage"
                @click="showAllUsers = true"
                class="text-sm text-primary-600 hover:text-primary-700 font-medium"
              >
                {{ $t('roles.detail.viewAllUsers', { count: assignedUsers.length }) }}
              </button>
              <button
                v-else-if="showAllUsers && assignedUsers.length > usersPerPage"
                @click="showAllUsers = false"
                class="text-sm text-primary-600 hover:text-primary-700 font-medium"
              >
                {{ $t('roles.detail.showLess') }}
              </button>
              <router-link
                v-if="assignedUsers.length > 0"
                :to="{ name: 'users-list', query: { role: role?.id } }"
                class="text-sm text-gray-500 hover:text-gray-700"
              >
                {{ $t('roles.detail.manageInUsers') }}
              </router-link>
            </div>
          </div>
        </div>

        <div v-else class="text-center py-8">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('roles.detail.noUsersTitle') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ $t('roles.detail.noUsersDescription') }}</p>
          <button
            @click="$router.push({ name: 'role-assignments' })"
            class="mt-4 inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            {{ $t('roles.detail.assignUsers') }}
          </button>
        </div>
      </div>

      <!-- Danger Zone -->
      <div v-if="!role.isSystemRole" class="bg-white rounded-lg shadow border border-red-200 p-6">
        <h3 class="text-lg font-medium text-red-900 mb-4">{{ $t('roles.detail.dangerZone') }}</h3>
        <div class="flex items-center justify-between p-4 bg-red-50 rounded-lg">
          <div>
            <div class="text-sm font-medium text-red-900">{{ $t('roles.detail.deleteThisRole') }}</div>
            <div class="text-sm text-red-700">
              {{ $t('roles.detail.deleteWarning') }}
            </div>
          </div>
          <button
            @click="confirmDelete"
            class="px-4 py-2 bg-red-600 text-white text-sm font-medium rounded-md hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
          >
            {{ $t('roles.detail.deleteRole') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Delete Modal -->
    <RoleDeleteModal
      v-if="showDeleteModal"
      :role="role"
      :is-deleting="isDeleting"
      @confirm="handleDeleteConfirm"
      @cancel="handleDeleteCancel"
    />
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  ArrowLeftIcon,
  PencilIcon,
  DocumentDuplicateIcon,
  MagnifyingGlassIcon,
  CheckIcon,
  ArrowDownIcon,
  ChevronRightIcon,
  LockClosedIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'
import { RoleService } from '@/services/roleService'
import type { Role, Permission, ExtendedUser } from '@/types/user'
import { usePermissionLabels } from '@/composables/usePermissionLabels'
import RoleDeleteModal from '../components/RoleDeleteModal.vue'

const notify = useToast()

const router = useRouter()
const route = useRoute()
const { t, te } = useI18n()
const { groupKey, categoryLabel, scopeLabel, primaryLabel } = usePermissionLabels()

// Localize role name/description via slug, falling back to the API-provided value
const roleName = (r: Role) => (r.slug && te('roles.' + r.slug) ? t('roles.' + r.slug) : r.name)
const roleDescription = (r: Role) =>
  r.slug && te('roles.descriptions.' + r.slug) ? t('roles.descriptions.' + r.slug) : r.description

// Data
const role = ref<Role | null>(null)
const allRoles = ref<Role[]>([])
const assignedUsers = ref<ExtendedUser[]>([])
const loading = ref(true)
const loadingUsers = ref(false)
const permissionSearch = ref('')
const expandedResources = ref<Set<string>>(new Set())

// Pagination for users
const showAllUsers = ref(false)
const usersPerPage = 12

// Modal state
const showDeleteModal = ref(false)
const isDeleting = ref(false)

// Computed
const parentRole = computed(() => {
  if (!role.value?.parentRoleId) return null
  return allRoles.value.find(r => r.id === role.value!.parentRoleId) || null
})

const childRoles = computed(() => {
  if (!role.value) return []
  return allRoles.value.filter(r => r.parentRoleId === role.value!.id)
})

const inheritedPermissions = computed((): Permission[] => {
  if (!parentRole.value) return []
  return parentRole.value.permissions || []
})

const filteredPermissions = computed(() => {
  if (!role.value) return []
  
  let permissions = role.value.permissions
  
  if (permissionSearch.value) {
    const query = permissionSearch.value.toLowerCase()
    permissions = permissions.filter(permission =>
      // Match the localized labels the user actually sees, plus the raw slug
      matchesSearch(primaryLabel(permission), query) ||
      matchesSearch(scopeLabel(permission), query) ||
      matchesSearch(categoryLabel(groupKey(permission)), query) ||
      matchesSearch(permission.slug, query)
    )
  }

  return permissions
})

const filteredGroupedPermissions = computed(() => {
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

// Computed for paginated user display
const displayedUsers = computed(() => {
  if (showAllUsers.value) {
    return assignedUsers.value
  }
  return assignedUsers.value.slice(0, usersPerPage)
})

// Methods
const loadRole = async () => {
  const roleId = route.params.id as string
  console.log('[RoleDetailView] loadRole called with roleId:', roleId)

  if (!roleId) {
    router.push({ name: 'roles-list' })
    return
  }

  try {
    // Use optimized endpoint to get role with users and permissions in one call
    // Also fetch all roles for hierarchy display
    console.log('[RoleDetailView] Calling getRoleWithDetails and getRoles...')
    const [roleDetails, rolesData] = await Promise.all([
      RoleService.getRoleWithDetails(roleId),
      RoleService.getRoles()
    ])

    console.log('[RoleDetailView] Got roleDetails:', {
      roleName: roleDetails.role?.name,
      usersCount: roleDetails.users?.length,
      permissionsCount: roleDetails.permissions?.length
    })

    role.value = roleDetails.role
    assignedUsers.value = roleDetails.users
    allRoles.value = rolesData

    console.log('[RoleDetailView] State updated - assignedUsers.length:', assignedUsers.value.length)

    // Auto-expand first few resource groups
    const resources = Object.keys(filteredGroupedPermissions.value).slice(0, 3)
    expandedResources.value = new Set(resources)
  } catch (error) {
    console.error('[RoleDetailView] Failed to load role:', error)
    router.push({ name: 'roles-list' })
  } finally {
    loading.value = false
  }
}

const loadAssignedUsers = async () => {
  if (!role.value) return

  loadingUsers.value = true
  try {
    // Use the dedicated endpoint to get users assigned to this role
    assignedUsers.value = await RoleService.getRoleUsers(role.value.id)
    console.log(`Loaded ${assignedUsers.value.length} users with role "${role.value.name}"`)
  } catch (error) {
    console.error('Failed to load assigned users:', error)
    assignedUsers.value = []
  } finally {
    loadingUsers.value = false
  }
}

const toggleResourceExpansion = (resource: string) => {
  if (expandedResources.value.has(resource)) {
    expandedResources.value.delete(resource)
  } else {
    expandedResources.value.add(resource)
  }
}

const duplicateRole = () => {
  router.push({ 
    name: 'roles-create', 
    query: { duplicate: role.value?.id }
  })
}

const confirmDelete = () => {
  showDeleteModal.value = true
}

const handleDeleteConfirm = async () => {
  if (!role.value) return

  isDeleting.value = true
  try {
    await RoleService.deleteRole(role.value.id)
    showDeleteModal.value = false
    router.push({ name: 'roles-list' })
  } catch (error) {
    console.error('Failed to delete role:', error)
    notify.error(t('roles.common.deleteFailed'))
  } finally {
    isDeleting.value = false
  }
}

const handleDeleteCancel = () => {
  showDeleteModal.value = false
}

const formatDate = (dateString: string) => {
  return formatTimestamp(dateString)
}

const viewUser = (userId: string) => {
  console.log('[RoleDetailView] viewUser called with userId:', userId)
  router.push({ name: 'users-detail', params: { id: userId } })
}

// Lifecycle
onMounted(() => {
  loadRole()
})
</script>