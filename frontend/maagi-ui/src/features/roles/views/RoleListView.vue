<template>
  <div class="p-6">
    <!-- Header -->
    <div class="flex items-center justify-between mb-8">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('roles.list.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ $t('roles.list.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <router-link
          :to="{ name: 'roles-create' }"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('roles.common.createRole') }}
        </router-link>
      </div>
    </div>

    <!-- Search and Filters -->
    <div class="bg-white rounded-lg shadow mb-6">
      <div class="px-6 py-4">
        <div class="flex items-center space-x-4">
          <div class="flex-1">
            <div class="relative">
              <MagnifyingGlassIcon class="h-5 w-5 absolute left-3 top-3 text-gray-400" />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="$t('roles.list.searchPlaceholder')"
                class="pl-10 w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
          </div>
          <div>
            <select
              v-model="filterType"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ $t('roles.list.allTypes') }}</option>
              <option value="system">{{ $t('roles.list.systemRoles') }}</option>
              <option value="custom">{{ $t('roles.list.customRoles') }}</option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Roles Grid -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="loadError" class="text-center py-12">
      <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('roles.list.loadErrorTitle') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ $t('roles.list.loadErrorMessage') }}</p>
      <div class="mt-6">
        <button
          @click="loadRoles"
          class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
        >
          {{ $t('roles.list.retry') }}
        </button>
      </div>
    </div>

    <div v-else-if="filteredRoles.length === 0" class="text-center py-12">
      <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('roles.list.emptyTitle') }}</h3>
      <p class="mt-1 text-sm text-gray-500">
        {{ searchQuery ? $t('roles.common.tryAdjustingSearch') : $t('roles.list.emptyDescription') }}
      </p>
      <div v-if="!searchQuery" class="mt-6">
        <router-link
          :to="{ name: 'roles-create' }"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('roles.common.createRole') }}
        </router-link>
      </div>
    </div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div
        v-for="role in filteredRoles"
        :key="role.id"
        class="bg-white rounded-lg shadow hover:shadow-md transition-shadow duration-200 cursor-pointer"
        @click="viewRole(role.id)"
      >
        <div class="p-6">
          <!-- Role Header -->
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div
                class="w-12 h-12 rounded-lg flex items-center justify-center text-white font-bold text-lg"
                :style="{ backgroundColor: role.color }"
              >
                {{ roleName(role).charAt(0).toUpperCase() }}
              </div>
              <div>
                <h3 class="text-lg font-medium text-gray-900">{{ roleName(role) }}</h3>
                <div class="flex items-center space-x-2 mt-1">
                  <span
                    class="inline-flex px-2 py-1 text-xs font-medium rounded-full"
                    :class="role.isSystemRole ? 'bg-blue-100 text-blue-800' : 'bg-green-100 text-green-800'"
                  >
                    {{ role.isSystemRole ? $t('roles.common.system') : $t('roles.common.custom') }}
                  </span>
                </div>
              </div>
            </div>
            
            <div class="flex items-center space-x-2">
              <button
                @click.stop="editRole(role.id)"
                class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              >
                <PencilIcon class="h-4 w-4" />
              </button>
              <button
                v-if="!role.isSystemRole"
                @click.stop="deleteRole(role.id)"
                class="p-2 text-gray-400 hover:text-red-600 rounded-md hover:bg-red-50"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>
          </div>

          <!-- Role Description -->
          <p class="text-gray-600 mt-3 text-sm">{{ roleDescription(role) }}</p>

          <!-- Role Stats -->
          <div class="mt-4 flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="text-sm text-gray-500">
                <span class="font-medium text-gray-900">{{ role.userCount }}</span>
                {{ $t('roles.common.userLabel', role.userCount) }}
              </div>
              <div class="text-sm text-gray-500">
                <span class="font-medium text-gray-900">{{ permissionCount(role) }}</span>
                {{ $t('roles.common.permissionLabel', permissionCount(role)) }}
              </div>
            </div>
          </div>

          <!-- Permissions Preview -->
          <div v-if="role.permissions.length > 0" class="mt-4">
            <div class="text-xs font-medium text-gray-700 mb-2">{{ $t('roles.list.keyPermissions') }}</div>
            <div class="flex flex-wrap gap-1">
              <span
                v-for="permission in role.permissions.slice(0, 3)"
                :key="permission.id"
                class="inline-flex px-2 py-1 text-xs font-medium rounded bg-gray-100 text-gray-700"
              >
                {{ permission.name }}
              </span>
              <span
                v-if="role.permissions.length > 3"
                class="inline-flex px-2 py-1 text-xs font-medium rounded bg-gray-200 text-gray-600"
              >
                {{ $t('roles.list.morePermissions', { count: role.permissions.length - 3 }) }}
              </span>
            </div>
          </div>

          <!-- Role Actions -->
          <div class="mt-6 pt-4 border-t border-gray-200 flex items-center justify-between">
            <div class="text-xs text-gray-500">
              {{ $t('roles.list.updated', { date: formatDate(role.updatedAt) }) }}
            </div>
            <div class="flex items-center space-x-2">
              <button
                @click.stop="duplicateRole(role.id)"
                class="text-xs text-primary-600 hover:text-primary-700 font-medium"
              >
                {{ $t('roles.common.duplicate') }}
              </button>
              <span class="text-gray-300">•</span>
              <router-link
                :to="{ name: 'roles-detail', params: { id: role.id } }"
                @click.stop
                class="text-xs text-primary-600 hover:text-primary-700 font-medium"
              >
                {{ $t('roles.common.viewDetails') }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="mt-8 bg-gray-50 rounded-lg p-6">
      <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('roles.list.quickActions') }}</h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <router-link
          :to="{ name: 'permissions-matrix' }"
          class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow"
        >
          <div class="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center mr-4">
            <Squares2X2Icon class="h-5 w-5 text-blue-600" />
          </div>
          <div>
            <div class="font-medium text-gray-900">{{ $t('roles.list.permissionMatrix') }}</div>
            <div class="text-sm text-gray-500">{{ $t('roles.list.permissionMatrixDesc') }}</div>
          </div>
        </router-link>

        <button
          @click="exportRoles"
          class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow text-left"
        >
          <div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center mr-4">
            <ArrowDownTrayIcon class="h-5 w-5 text-green-600" />
          </div>
          <div>
            <div class="font-medium text-gray-900">{{ $t('roles.list.exportRoles') }}</div>
            <div class="text-sm text-gray-500">{{ $t('roles.list.exportRolesDesc') }}</div>
          </div>
        </button>

        <router-link
          :to="{ name: 'role-assignments' }"
          class="flex items-center p-4 bg-white rounded-lg shadow hover:shadow-md transition-shadow"
        >
          <div class="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center mr-4">
            <UserGroupIcon class="h-5 w-5 text-purple-600" />
          </div>
          <div>
            <div class="font-medium text-gray-900">{{ $t('roles.list.bulkAssignments') }}</div>
            <div class="text-sm text-gray-500">{{ $t('roles.list.bulkAssignmentsDesc') }}</div>
          </div>
        </router-link>
      </div>
    </div>

    <!-- Modals -->
    <RoleDeleteModal
      v-if="showDeleteModal"
      :role="selectedRole"
      :is-deleting="isDeleting"
      @confirm="confirmDelete"
      @cancel="cancelDelete"
    />

    <RoleDuplicateModal
      v-if="showDuplicateModal"
      :role="selectedRole"
      :is-duplicating="isDuplicating"
      @confirm="confirmDuplicate"
      @cancel="cancelDuplicate"
    />
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  PencilIcon,
  TrashIcon,
  UsersIcon,
  Squares2X2Icon,
  ArrowDownTrayIcon,
  UserGroupIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { RoleService } from '@/services/roleService'
import type { Role } from '@/types/user'
import RoleDeleteModal from '../components/RoleDeleteModal.vue'
import RoleDuplicateModal from '../components/RoleDuplicateModal.vue'

const notify = useToast()

const router = useRouter()
const { t, te } = useI18n()

// Localize role name/description via slug, falling back to the API-provided value
const roleName = (role: Role) =>
  role.slug && te('roles.' + role.slug) ? t('roles.' + role.slug) : role.name
const roleDescription = (role: Role) =>
  role.slug && te('roles.descriptions.' + role.slug) ? t('roles.descriptions.' + role.slug) : role.description
// Prefer the backend-provided count (the list endpoint doesn't hydrate permission arrays);
// fall back to the array length when the field is absent.
const permissionCount = (role: Role) => role.permissionCount ?? role.permissions.length

// Data
const roles = ref<Role[]>([])
const loading = ref(true)
const loadError = ref(false)
const searchQuery = ref('')
const filterType = ref('')

// Modal state
const showDeleteModal = ref(false)
const showDuplicateModal = ref(false)
const selectedRole = ref<Role | null>(null)
const isDeleting = ref(false)
const isDuplicating = ref(false)

// Computed
const filteredRoles = computed(() => {
  let filtered = roles.value

  // Filter by search query (match localized name/description as well as raw values)
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(role =>
      matchesSearch(roleName(role), query) ||
      matchesSearch(roleDescription(role), query)
    )
  }

  // Filter by type
  if (filterType.value === 'system') {
    filtered = filtered.filter(role => role.isSystemRole)
  } else if (filterType.value === 'custom') {
    filtered = filtered.filter(role => !role.isSystemRole)
  }

  return filtered
})

// Methods
const loadRoles = async () => {
  loading.value = true
  loadError.value = false
  try {
    roles.value = await RoleService.getRoles()
  } catch (error) {
    console.error('Failed to load roles:', error)
    roles.value = []
    loadError.value = true
  } finally {
    loading.value = false
  }
}

const viewRole = (roleId: string) => {
  router.push({ name: 'roles-detail', params: { id: roleId } })
}

const editRole = (roleId: string) => {
  router.push({ name: 'roles-edit', params: { id: roleId } })
}

const deleteRole = (roleId: string) => {
  const role = roles.value.find(r => r.id === roleId)
  if (!role) return

  // Prevent deletion of system roles
  if (role.isSystemRole) {
    notify.warning(t('roles.list.cannotDeleteSystem'))
    return
  }

  selectedRole.value = role
  showDeleteModal.value = true
}

const confirmDelete = async () => {
  if (!selectedRole.value) return

  isDeleting.value = true
  try {
    await RoleService.deleteRole(selectedRole.value.id)
    roles.value = roles.value.filter(r => r.id !== selectedRole.value?.id)
    showDeleteModal.value = false
    selectedRole.value = null
  } catch (error) {
    console.error('Failed to delete role:', error)
    notify.error(t('roles.common.deleteFailed'))
  } finally {
    isDeleting.value = false
  }
}

const cancelDelete = () => {
  showDeleteModal.value = false
  selectedRole.value = null
}

const duplicateRole = (roleId: string) => {
  const role = roles.value.find(r => r.id === roleId)
  if (!role) return

  selectedRole.value = role
  showDuplicateModal.value = true
}

const confirmDuplicate = async (newName: string) => {
  if (!selectedRole.value) return

  isDuplicating.value = true
  try {
    const duplicatedRole = await RoleService.duplicateRole(selectedRole.value.id, newName)
    roles.value.push(duplicatedRole)
    showDuplicateModal.value = false
    selectedRole.value = null
  } catch (error) {
    console.error('Failed to duplicate role:', error)
    notify.error(t('roles.common.duplicateFailed'))
  } finally {
    isDuplicating.value = false
  }
}

const cancelDuplicate = () => {
  showDuplicateModal.value = false
  selectedRole.value = null
}

const exportRoles = () => {
  try {
    const data = JSON.stringify(roles.value, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `roles-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Export failed:', error)
  }
}

const formatDate = (dateString: string | undefined) => {
  const result = formatTimestamp(dateString)
  return result === '-' ? t('roles.common.notAvailable') : result
}

// Lifecycle
onMounted(() => {
  console.log('RoleListView mounted')
  loadRoles()
})
</script>