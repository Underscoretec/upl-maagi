<template>
  <div class="p-6">
    <!-- Header -->
    <div class="flex items-center justify-between mb-8">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('users.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('users.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <button
          @click="exportUsers"
          :disabled="loading"
          class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
        >
          <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
          {{ t('common.export') }}
        </button>
        <router-link
          :to="{ name: 'users-create' }"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ t('users.addUser') }}
        </router-link>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg shadow mb-6">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">{{ t('common.filter') }}</h2>
          <button
            v-if="hasActiveFilters"
            @click="clearFilters"
            class="text-sm text-primary-600 hover:text-primary-700"
          >
            {{ t('common.clearFilters') }}
          </button>
        </div>
      </div>
      <div class="px-6 py-4">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Search -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('common.search') }}</label>
            <div class="relative">
              <MagnifyingGlassIcon class="h-5 w-5 absolute left-3 top-3 text-gray-400" />
              <input
                v-model="filters.search"
                type="text"
:placeholder="t('users.searchPlaceholder')"
                class="pl-10 w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
                @input="debouncedSearch"
              />
            </div>
          </div>

          <!-- User Type -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('users.userType') }}</label>
            <select
              v-model="filters.userType"
              multiple
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ t('users.filters.allTypes') }}</option>
              <option value="admin">{{ t('users.userTypes.admin') }}</option>
              <option value="manager">{{ t('users.userTypes.manager') }}</option>
              <option value="owner">{{ t('users.userTypes.owner') }}</option>
              <option value="tenant">{{ t('users.userTypes.tenant') }}</option>
            </select>
          </div>

          <!-- Status -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('common.status') }}</label>
            <select
              v-model="filters.status"
              multiple
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ t('users.filters.allStatuses') }}</option>
              <option value="active">{{ t('users.status.active') }}</option>
              <option value="inactive">{{ t('users.status.inactive') }}</option>
              <option value="pending">{{ t('users.status.pending') }}</option>
              <option value="suspended">{{ t('users.status.suspended') }}</option>
              <option value="invited">{{ t('users.status.invited') }}</option>
            </select>
          </div>

          <!-- Roles -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('users.roles') }}</label>
            <select
              v-model="filters.roles"
              multiple
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ t('users.filters.allRoles') }}</option>
              <option v-for="role in availableRoles" :key="role.id" :value="role.id">
                {{ role.name }}
              </option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Bulk Actions -->
    <div v-if="selectedUsers.length > 0" class="bg-primary-50 border border-primary-200 rounded-lg p-4 mb-6">
      <div class="flex items-center justify-between">
        <div class="flex items-center">
          <span class="text-sm text-primary-700">
            {{ t('users.selectedCount', { count: selectedUsers.length }) }}
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <select
            v-model="bulkAction"
            class="rounded-md border-primary-300 shadow-sm text-sm focus:border-primary-500 focus:ring-primary-500"
          >
            <option value="">{{ t('users.bulkActions.chooseAction') }}</option>
            <option value="activate">{{ t('users.bulkActions.activate') }}</option>
            <option value="deactivate">{{ t('users.bulkActions.deactivate') }}</option>
            <option value="suspend">{{ t('users.bulkActions.suspend') }}</option>
            <option value="delete">{{ t('common.delete') }}</option>
            <option value="assignRole">{{ t('users.bulkActions.assignRole') }}</option>
          </select>
          <button
            @click="executeBulkAction"
            :disabled="!bulkAction || bulkActionLoading"
            class="inline-flex items-center px-3 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
          >
            <span v-if="bulkActionLoading" class="animate-spin mr-2">⟳</span>
            {{ t('users.bulkActions.execute') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Users Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="users.length === 0" class="text-center py-12">
        <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('users.noUsersFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">
          {{ hasActiveFilters ? t('users.tryAdjustingFilters') : t('users.getStartedMessage') }}
        </p>
        <div v-if="!hasActiveFilters" class="mt-6">
          <router-link
            :to="{ name: 'users-create' }"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            {{ t('users.addUser') }}
          </router-link>
        </div>
      </div>

      <!-- Users Table -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left">
                <input
                  type="checkbox"
                  :checked="allUsersSelected"
                  @change="toggleAllUsers($event)"
                  @click.stop
                  class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
              </th>
              <th
                v-for="column in tableColumns"
                :key="column.key"
                class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
                @click="toggleSort(column.key)"
              >
                <div class="flex items-center space-x-1">
                  <span>{{ column.label }}</span>
                  <div class="flex flex-col">
                    <ChevronUpIcon
                      class="h-3 w-3"
                      :class="sortField === column.key && sortDirection === 'asc' ? 'text-primary-600' : 'text-gray-400'"
                    />
                    <ChevronDownIcon
                      class="h-3 w-3 -mt-1"
                      :class="sortField === column.key && sortDirection === 'desc' ? 'text-primary-600' : 'text-gray-400'"
                    />
                  </div>
                </div>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="user in users"
              :key="user.id"
              class="hover:bg-gray-50"
              :class="{ 'bg-primary-50': selectedUsers.includes(user.id) }"
            >
              <td class="px-6 py-4">
                <input
                  type="checkbox"
                  :checked="selectedUsers.includes(user.id)"
                  @change="toggleUserSelection(user.id, $event)"
                  @click.stop
                  class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0">
                    <div class="h-10 w-10 rounded-full bg-primary-600 flex items-center justify-center text-white font-medium">
                      {{ user.initials }}
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">{{ user.fullName }}</div>
                    <div class="text-sm text-gray-500">{{ user.email }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800">
                  {{ user.userType }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getStatusClass(user.status)"
                >
                  {{ user.status }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="role in user.roles.slice(0, 2)"
                    :key="role.id"
                    class="inline-flex px-2 py-1 text-xs font-medium rounded-md"
                    :style="{ backgroundColor: role.color + '20', color: role.color }"
                  >
                    {{ role.name }}
                  </span>
                  <span
                    v-if="user.roles.length > 2"
                    class="inline-flex px-2 py-1 text-xs font-medium rounded-md bg-gray-100 text-gray-600"
                  >
                    +{{ user.roles.length - 2 }}
                  </span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(user.lastLoginAt) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(user.createdAt) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end space-x-2">
                  <router-link
                    :to="{ name: 'users-detail', params: { id: user.id } }"
                    class="text-primary-600 hover:text-primary-900"
                  >
                    {{ t('common.view') }}
                  </router-link>
                  <router-link
                    :to="{ name: 'users-edit', params: { id: user.id } }"
                    class="text-primary-600 hover:text-primary-900"
                  >
                    {{ t('common.edit') }}
                  </router-link>
                  <button
                    @click="deleteUser(user.id)"
                    class="text-red-600 hover:text-red-900"
                  >
                    {{ t('common.delete') }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="bg-white px-6 py-4 border-t border-gray-200">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-700">
            {{ t('common.showing') }} {{ (currentPage - 1) * pageSize + 1 }} {{ t('common.to') }} {{ Math.min(currentPage * pageSize, totalUsers) }} {{ t('common.of') }} {{ totalUsers }} {{ t('common.results') }}
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.previous') }}
            </button>
            <span class="px-3 py-2 text-sm font-medium text-gray-700">
              {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
            </span>
            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  UsersIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowDownTrayIcon,
  ChevronUpIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { UserService } from '@/services/userService'
import type { ExtendedUser, UserFilters, UserSortOptions, Role, BulkUserOperation } from '@/types/user'
import { debounce } from '@/utils/debounce'

const { t } = useI18n()

// Data
const users = ref<ExtendedUser[]>([])
const availableRoles = ref<Role[]>([])
const loading = ref(false)
const bulkActionLoading = ref(false)
const selectedUsers = ref<string[]>([])
const bulkAction = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const totalUsers = ref(0)

// Filters
const filters = ref<UserFilters>({
  search: '',
  userType: [],
  status: [],
  roles: []
})

// Sorting
const sortField = ref<UserSortOptions['field']>('createdAt')
const sortDirection = ref<UserSortOptions['direction']>('desc')

// Table configuration
const tableColumns = computed(() => [
  { key: 'name', label: t('users.user') },
  { key: 'userType', label: t('users.type') },
  { key: 'status', label: t('common.status') },
  { key: 'roles', label: t('users.roles') },
  { key: 'lastLoginAt', label: t('users.lastLogin') },
  { key: 'createdAt', label: t('common.created') }
])

// Computed
const totalPages = computed(() => Math.ceil(totalUsers.value / pageSize.value))
const allUsersSelected = computed(() => users.value.length > 0 && selectedUsers.value.length === users.value.length)
const hasActiveFilters = computed(() => {
  return filters.value.search ||
    (filters.value.userType && filters.value.userType.length > 0) ||
    (filters.value.status && filters.value.status.length > 0) ||
    (filters.value.roles && filters.value.roles.length > 0)
})

// Methods
const loadUsers = async () => {
  loading.value = true
  try {
    const sortOptions: UserSortOptions = {
      field: sortField.value,
      direction: sortDirection.value
    }
    
    const response = await UserService.getUsers(
      filters.value,
      sortOptions,
      currentPage.value,
      pageSize.value
    )
    
    users.value = response.users
    totalUsers.value = response.total
  } catch (error) {
    console.error('Failed to load users:', error)
  } finally {
    loading.value = false
  }
}

const loadRoles = async () => {
  try {
    availableRoles.value = await UserService.getRoles()
  } catch (error) {
    console.error('Failed to load roles:', error)
  }
}

const debouncedSearch = debounce(() => {
  currentPage.value = 1
  loadUsers()
}, 300)

const toggleSort = (field: string) => {
  const validField = field as UserSortOptions['field']
  if (sortField.value === validField) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = validField
    sortDirection.value = 'asc'
  }
  loadUsers()
}

const toggleUserSelection = (userId: string, event?: Event) => {
  // Prevent event from bubbling up to avoid double-click issues
  if (event) {
    event.stopPropagation()
  }
  
  const index = selectedUsers.value.indexOf(userId)
  if (index > -1) {
    selectedUsers.value.splice(index, 1)
  } else {
    selectedUsers.value.push(userId)
  }
}

const toggleAllUsers = (event?: Event) => {
  // Prevent event from bubbling up
  if (event) {
    event.stopPropagation()
  }
  
  if (allUsersSelected.value) {
    selectedUsers.value = []
  } else {
    selectedUsers.value = users.value.map(user => user.id)
  }
}

const clearFilters = () => {
  filters.value = {
    search: '',
    userType: [],
    status: [],
    roles: []
  }
  currentPage.value = 1
  loadUsers()
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    loadUsers()
  }
}

const executeBulkAction = async () => {
  if (!bulkAction.value || selectedUsers.value.length === 0) return
  
  bulkActionLoading.value = true
  try {
    await UserService.bulkOperation({
      userIds: selectedUsers.value,
      operation: bulkAction.value as BulkUserOperation['operation']
    })
    
    selectedUsers.value = []
    bulkAction.value = ''
    await loadUsers()
  } catch (error) {
    console.error('Bulk action failed:', error)
  } finally {
    bulkActionLoading.value = false
  }
}

const deleteUser = async (userId: string) => {
  if (await confirmDialog({ message: t('common.confirmDialog.deleteUser'), tone: 'danger' })) {
    try {
      await UserService.deleteUser(userId)
      await loadUsers()
    } catch (error) {
      console.error('Failed to delete user:', error)
    }
  }
}

const exportUsers = async () => {
  try {
    await UserService.exportUsers('csv', filters.value)
  } catch (error) {
    console.error('Export failed:', error)
  }
}

const getStatusClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    pending: 'bg-yellow-100 text-yellow-800',
    suspended: 'bg-red-100 text-red-800',
    invited: 'bg-blue-100 text-blue-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

const formatDate = (dateString?: string) => {
  if (!dateString) return 'Never'
  return formatTimestamp(dateString)
}

// Watchers
watch([() => filters.value.userType, () => filters.value.status, () => filters.value.roles], () => {
  currentPage.value = 1
  loadUsers()
}, { deep: true })

// Lifecycle
onMounted(() => {
  loadUsers()
  loadRoles()
})
</script>