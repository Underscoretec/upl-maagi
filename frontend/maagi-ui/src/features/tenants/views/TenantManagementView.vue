<template>
  <div class="p-6">
    <!-- Header -->
    <div class="flex items-center justify-between mb-8">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('tenants.management.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ $t('tenants.management.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('tenants.management.createTenant') }}
        </button>
      </div>
    </div>

    <!-- Tenant Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center">
            <BuildingOfficeIcon class="h-5 w-5 text-blue-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ tenantStats.totalTenants }}</div>
            <div class="text-sm text-gray-500">{{ $t('tenants.management.stats.totalTenants') }}</div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-green-100 rounded-lg flex items-center justify-center">
            <CheckCircleIcon class="h-5 w-5 text-green-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ tenantStats.activeTenants }}</div>
            <div class="text-sm text-gray-500">{{ $t('tenants.management.stats.activeTenants') }}</div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-purple-100 rounded-lg flex items-center justify-center">
            <UsersIcon class="h-5 w-5 text-purple-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ tenantStats.totalUsers }}</div>
            <div class="text-sm text-gray-500">{{ $t('tenants.management.stats.totalUsers') }}</div>
          </div>
        </div>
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
                :placeholder="$t('tenants.management.searchPlaceholder')"
                class="pl-10 w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>
          </div>
          <div>
            <select
              v-model="statusFilter"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ $t('tenants.management.filters.allStatus') }}</option>
              <option value="active">{{ $t('tenants.status.active') }}</option>
              <option value="inactive">{{ $t('tenants.status.inactive') }}</option>
              <option value="suspended">{{ $t('tenants.status.suspended') }}</option>
              <option value="pending">{{ $t('tenants.status.pending') }}</option>
            </select>
          </div>
          <div>
            <select
              v-model="planFilter"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ $t('tenants.management.filters.allPlans') }}</option>
              <option value="starter">{{ $t('tenants.plans.starter') }}</option>
              <option value="professional">{{ $t('tenants.plans.professional') }}</option>
              <option value="enterprise">{{ $t('tenants.plans.enterprise') }}</option>
            </select>
          </div>
          <div>
            <select
              v-model="healthFilter"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ $t('tenants.management.filters.allHealth') }}</option>
              <option value="healthy">{{ $t('tenants.status.healthy') }}</option>
              <option value="warning">{{ $t('tenants.status.warning') }}</option>
              <option value="critical">{{ $t('tenants.status.critical') }}</option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Tenants List -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>
      
      <div v-else>
        <!-- Bulk Actions Bar -->
        <div
          v-if="selectedTenants.length > 0"
          class="px-6 py-3 border-b border-gray-200 bg-primary-50 flex items-center justify-between"
        >
          <div class="flex items-center">
            <span class="text-sm font-medium text-primary-700">
              {{ $t('tenants.management.bulk.selected', { count: selectedTenants.length }) }}
            </span>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="bulkSuspend"
              class="inline-flex items-center px-3 py-1.5 border border-yellow-300 rounded-md text-sm font-medium text-yellow-700 bg-yellow-50 hover:bg-yellow-100"
            >
              <PauseCircleIcon class="h-4 w-4 mr-1.5" />
              {{ $t('tenants.management.bulk.suspendSelected') }}
            </button>
            <button
              @click="bulkActivate"
              class="inline-flex items-center px-3 py-1.5 border border-green-300 rounded-md text-sm font-medium text-green-700 bg-green-50 hover:bg-green-100"
            >
              <ArrowPathIcon class="h-4 w-4 mr-1.5" />
              {{ $t('tenants.management.bulk.activateSelected') }}
            </button>
            <button
              @click="openBulkDeleteModal"
              class="inline-flex items-center px-3 py-1.5 border border-red-300 rounded-md text-sm font-medium text-red-700 bg-red-50 hover:bg-red-100"
            >
              <TrashIcon class="h-4 w-4 mr-1.5" />
              {{ $t('tenants.management.bulk.deleteSelected') }}
            </button>
            <button
              @click="clearSelection"
              class="text-sm text-gray-500 hover:text-gray-700"
            >
              {{ $t('tenants.management.bulk.clearSelection') }}
            </button>
          </div>
        </div>

        <!-- Table Header -->
        <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
          <div class="grid grid-cols-12 gap-4 text-xs font-medium text-gray-500 uppercase tracking-wider items-center">
            <div class="col-span-1 flex items-center">
              <input
                type="checkbox"
                :checked="isAllSelected"
                :indeterminate="isPartiallySelected"
                @change="toggleSelectAll"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded cursor-pointer"
              />
            </div>
            <div class="col-span-2">{{ $t('tenants.management.table.tenant') }}</div>
            <div class="col-span-1">{{ $t('tenants.management.table.plan') }}</div>
            <div class="col-span-1">{{ $t('tenants.management.table.status') }}</div>
            <div class="col-span-2">{{ $t('tenants.management.table.health') }}</div>
            <div class="col-span-2">{{ $t('tenants.management.table.users') }}</div>
            <div class="col-span-1">{{ $t('tenants.management.table.lastActivity') }}</div>
            <div class="col-span-2">{{ $t('tenants.management.table.actions') }}</div>
          </div>
        </div>

        <!-- Table Body -->
        <div class="divide-y divide-gray-200">
          <div
            v-for="tenant in filteredTenants"
            :key="tenant.id"
            class="px-6 py-4 hover:bg-gray-50 transition-colors"
            :class="{ 'bg-primary-50': isSelected(tenant.id) }"
          >
            <div class="grid grid-cols-12 gap-4 items-center">
              <!-- Checkbox -->
              <div class="col-span-1 flex items-center">
                <input
                  type="checkbox"
                  :checked="isSelected(tenant.id)"
                  @change="toggleTenantSelection(tenant.id)"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded cursor-pointer"
                />
              </div>
              <!-- Tenant Info -->
              <div class="col-span-2">
                <div class="flex items-center">
                  <div
                    class="w-10 h-10 rounded-lg flex items-center justify-center text-white text-sm font-medium"
                    :style="{ backgroundColor: tenant.settings.branding.primaryColor }"
                  >
                    {{ tenant.name.charAt(0).toUpperCase() }}
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-gray-900">{{ tenant.name }}</div>
                    <div class="text-xs text-gray-500">{{ tenant.domain }}</div>
                    <div class="flex items-center mt-1 text-xs text-gray-500">
                      <BuildingOfficeIcon class="h-3 w-3 mr-1" />
                      {{ tenant.stats.propertyCount }} {{ $t('tenants.management.row.propertiesSuffix') }}
                    </div>
                  </div>
                </div>
              </div>

              <!-- Plan -->
              <div class="col-span-1">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getPlanClass(tenant.plan)"
                >
                  {{ $t(`tenants.plans.${tenant.plan}`) }}
                </span>
              </div>

              <!-- Status -->
              <div class="col-span-1">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getStatusClass(tenant.status)"
                >
                  {{ $t(`tenants.status.${tenant.status}`) }}
                </span>
              </div>

              <!-- Health Status -->
              <div class="col-span-2">
                <div class="flex items-center">
                  <component
                    :is="getHealthIcon(getHealthScore(tenant))"
                    class="h-5 w-5 mr-2"
                    :class="getHealthIconClass(getHealthScore(tenant))"
                  />
                  <div>
                    <div class="text-sm font-medium" :class="getHealthTextClass(getHealthScore(tenant))">
                      {{ getHealthStatusLabel(getHealthScore(tenant)) }}
                    </div>
                    <div class="text-xs text-gray-500">{{ getHealthScore(tenant) }}%</div>
                  </div>
                </div>
              </div>

              <!-- Users -->
              <div class="col-span-2">
                <div class="flex items-center">
                  <span
                    class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-purple-100 text-purple-800"
                  >
                    {{ tenant.stats.userCount }}
                  </span>
                  <span class="ml-2 text-xs text-gray-500">{{ $t('tenants.management.row.usersSuffix') }}</span>
                </div>
                <div class="flex items-center mt-1">
                  <span class="text-xs text-gray-500">{{ tenant.stats.activeSessionCount }} {{ $t('tenants.management.row.activeSuffix') }}</span>
                  <span
                    class="ml-2 text-xs font-medium"
                    :class="getUserGrowthClass(getUserGrowth(tenant))"
                  >
                    {{ getUserGrowthLabel(getUserGrowth(tenant)) }}
                  </span>
                </div>
              </div>

              <!-- Last Activity -->
              <div class="col-span-1">
                <div class="text-xs text-gray-900">{{ formatDate(tenant.stats.lastActivity) }}</div>
              </div>

              <!-- Actions -->
              <div class="col-span-2">
                <div class="flex items-center space-x-1">
                  <button
                    @click="viewTenant(tenant)"
                    class="inline-flex items-center p-1.5 rounded-md text-primary-600 hover:text-primary-900 hover:bg-primary-50 transition-colors"
                    :title="$t('tenants.management.actions.view')"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="editTenant(tenant)"
                    class="inline-flex items-center p-1.5 rounded-md text-gray-600 hover:text-gray-900 hover:bg-gray-100 transition-colors"
                    :title="$t('tenants.management.actions.edit')"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-if="tenant.status !== 'suspended'"
                    @click="openSuspendModal(tenant)"
                    class="inline-flex items-center p-1.5 rounded-md text-yellow-600 hover:text-yellow-900 hover:bg-yellow-50 transition-colors"
                    :title="$t('tenants.management.actions.suspend')"
                  >
                    <PauseCircleIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-else
                    @click="activateTenant(tenant)"
                    class="inline-flex items-center p-1.5 rounded-md text-green-600 hover:text-green-900 hover:bg-green-50 transition-colors"
                    :title="$t('tenants.management.actions.activate')"
                  >
                    <ArrowPathIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="openDeleteModal(tenant)"
                    class="inline-flex items-center p-1.5 rounded-md text-red-600 hover:text-red-900 hover:bg-red-50 transition-colors"
                    :title="$t('tenants.management.actions.delete')"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Tenant Modal -->
    <TenantDeleteModal
      v-if="showDeleteModal"
      :tenant="selectedTenant"
      :is-deleting="isDeleting"
      @confirm="handleDeleteConfirm"
      @cancel="closeDeleteModal"
    />

    <!-- Suspend Tenant Modal -->
    <TenantSuspendModal
      v-if="showSuspendModal"
      :tenant="selectedTenant"
      :is-suspending="isSuspending"
      @confirm="handleSuspendConfirm"
      @cancel="closeSuspendModal"
    />

    <!-- Bulk Delete Modal -->
    <div v-if="showBulkDeleteModal" class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-20 mx-auto p-5 border w-96 shadow-lg rounded-md bg-white">
        <div class="mt-3">
          <div class="flex items-center justify-center mb-4">
            <div class="w-12 h-12 bg-red-100 rounded-full flex items-center justify-center">
              <TrashIcon class="h-6 w-6 text-red-600" />
            </div>
          </div>
          <h3 class="text-lg font-medium text-gray-900 text-center mb-2">{{ $t('tenants.management.bulkDeleteModal.title', { count: selectedTenants.length }) }}</h3>
          <p class="text-sm text-gray-500 text-center mb-4">
            {{ $t('tenants.management.bulkDeleteModal.warning') }}
          </p>

          <form @submit.prevent="handleBulkDeleteConfirm" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.bulkDeleteModal.reasonLabel') }}</label>
              <textarea
                v-model="bulkDeleteReason"
                rows="2"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-red-500 focus:ring-red-500"
                :placeholder="$t('tenants.management.bulkDeleteModal.reasonPlaceholder')"
              ></textarea>
            </div>

            <div class="flex justify-end space-x-3 pt-4">
              <button
                type="button"
                @click="closeBulkDeleteModal"
                class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
                :disabled="isBulkProcessing"
              >
                {{ $t('common.cancel') }}
              </button>
              <button
                type="submit"
                class="px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
                :disabled="isBulkProcessing"
              >
                <span v-if="isBulkProcessing" class="flex items-center">
                  <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  {{ $t('tenants.management.bulkDeleteModal.deleting') }}
                </span>
                <span v-else>{{ $t('tenants.management.bulkDeleteModal.confirm', { count: selectedTenants.length }) }}</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Create Tenant Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-20 mx-auto p-5 border w-96 shadow-lg rounded-md bg-white">
        <div class="mt-3">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-medium text-gray-900">{{ $t('tenants.management.createModal.title') }}</h3>
            <button
              @click="showCreateModal = false"
              class="text-gray-400 hover:text-gray-600"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <form @submit.prevent="createTenant" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.createModal.orgName') }}</label>
              <input
                v-model="newTenant.name"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.createModal.domain') }}</label>
              <input
                v-model="newTenant.domain"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.createModal.plan') }}</label>
              <select
                v-model="newTenant.plan"
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              >
                <option value="starter">{{ $t('tenants.plans.starter') }}</option>
                <option value="professional">{{ $t('tenants.plans.professional') }}</option>
                <option value="enterprise">{{ $t('tenants.plans.enterprise') }}</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.createModal.adminEmail') }}</label>
              <input
                v-model="newTenant.adminEmail"
                type="email"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.management.createModal.adminName') }}</label>
              <input
                v-model="newTenant.adminName"
                type="text"
                required
                class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
            </div>

            <div class="flex justify-end space-x-3 pt-4">
              <button
                type="button"
                @click="showCreateModal = false"
                class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
              >
                {{ $t('common.cancel') }}
              </button>
              <button
                type="submit"
                class="px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
              >
                {{ $t('tenants.management.createModal.submit') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  BuildingOfficeIcon,
  CheckCircleIcon,
  UsersIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  EyeIcon,
  PencilIcon,
  PauseCircleIcon,
  TrashIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import { TenantService } from '@/features/tenants/services/tenantService'
import type { Tenant, CreateTenantRequest } from '@/features/tenants/types/tenant'
import TenantDeleteModal from '@/features/tenants/components/TenantDeleteModal.vue'
import TenantSuspendModal from '@/features/tenants/components/TenantSuspendModal.vue'

const router = useRouter()
const { t } = useI18n()

// Data
const tenants = ref<Tenant[]>([])
const loading = ref(true)
const searchQuery = ref('')
const statusFilter = ref('')
const planFilter = ref('')
const healthFilter = ref('')
const showCreateModal = ref(false)
const showDeleteModal = ref(false)
const showSuspendModal = ref(false)
const selectedTenant = ref<Tenant | null>(null)
const isDeleting = ref(false)
const isSuspending = ref(false)

const newTenant = ref<CreateTenantRequest>({
  name: '',
  domain: '',
  plan: 'starter',
  adminEmail: '',
  adminName: ''
})

const tenantStats = ref({
  totalTenants: 0,
  activeTenants: 0,
  totalUsers: 0
})

// Bulk selection state
const selectedTenants = ref<string[]>([])
const showBulkDeleteModal = ref(false)
const isBulkProcessing = ref(false)
const bulkDeleteReason = ref('')

// Computed
const isAllSelected = computed(() => {
  return filteredTenants.value.length > 0 && selectedTenants.value.length === filteredTenants.value.length
})

const isPartiallySelected = computed(() => {
  return selectedTenants.value.length > 0 && selectedTenants.value.length < filteredTenants.value.length
})

const filteredTenants = computed(() => {
  let filtered = tenants.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(tenant =>
      matchesSearch(tenant.name, query) ||
      matchesSearch(tenant.domain, query)
    )
  }

  if (statusFilter.value) {
    filtered = filtered.filter(tenant => tenant.status === statusFilter.value)
  }

  if (planFilter.value) {
    filtered = filtered.filter(tenant => tenant.plan === planFilter.value)
  }

  if (healthFilter.value) {
    filtered = filtered.filter(tenant => {
      const score = getHealthScore(tenant)
      const status = getHealthStatus(score)
      return status.toLowerCase() === healthFilter.value
    })
  }

  return filtered
})

// Methods
const loadTenants = async () => {
  loading.value = true
  try {
    tenants.value = await TenantService.getTenants()
    updateStats()
  } catch (error) {
    console.error('Failed to load tenants:', error)
  } finally {
    loading.value = false
  }
}

const updateStats = () => {
  tenantStats.value = {
    totalTenants: tenants.value.length,
    activeTenants: tenants.value.filter(t => t.status === 'active').length,
    totalUsers: tenants.value.reduce((sum, t) => sum + t.stats.userCount, 0)
  }
}

const createTenant = async () => {
  try {
    await TenantService.createTenant(newTenant.value)
    await loadTenants()
    showCreateModal.value = false
    
    // Reset form
    newTenant.value = {
      name: '',
      domain: '',
      plan: 'starter',
      adminEmail: '',
      adminName: ''
    }
  } catch (error) {
    console.error('Failed to create tenant:', error)
  }
}

const viewTenant = (tenant: Tenant) => {
  router.push({ name: 'tenant-detail', params: { id: tenant.id } })
}

const editTenant = (tenant: Tenant) => {
  router.push({ name: 'tenant-edit', params: { id: tenant.id } })
}

const switchToTenant = async (tenant: Tenant) => {
  try {
    await TenantService.switchTenant(tenant.id)
    // Redirect to dashboard or refresh the application
    router.push({ name: 'dashboard' })
  } catch (error) {
    console.error('Failed to switch tenant:', error)
  }
}

const openDeleteModal = (tenant: Tenant) => {
  selectedTenant.value = tenant
  showDeleteModal.value = true
}

const closeDeleteModal = () => {
  showDeleteModal.value = false
  selectedTenant.value = null
}

const handleDeleteConfirm = async (reason: string) => {
  if (!selectedTenant.value) return

  isDeleting.value = true
  try {
    await TenantService.deleteTenant(selectedTenant.value.id, reason)
    await loadTenants()
    closeDeleteModal()
  } catch (error) {
    console.error('Failed to delete tenant:', error)
  } finally {
    isDeleting.value = false
  }
}

const openSuspendModal = (tenant: Tenant) => {
  selectedTenant.value = tenant
  showSuspendModal.value = true
}

const closeSuspendModal = () => {
  showSuspendModal.value = false
  selectedTenant.value = null
}

const handleSuspendConfirm = async (reason: string) => {
  if (!selectedTenant.value) return

  isSuspending.value = true
  try {
    await TenantService.suspendTenant(selectedTenant.value.id, reason)
    await loadTenants()
    closeSuspendModal()
  } catch (error) {
    console.error('Failed to suspend tenant:', error)
  } finally {
    isSuspending.value = false
  }
}

// Activate single tenant.
// Migrated 2026-06-09 to PATCH /:id { action:"activate" } — legacy POST
// /:id/activate deprecated, sunsets 2026-08-11.
const activateTenant = async (tenant: Tenant) => {
  try {
    const apiClient = (await import('@/services/apiClient')).createApiClient()
    await apiClient.patch(`/admin/tenants/${tenant.id}`, { action: 'activate' })
    await loadTenants()
  } catch (error) {
    console.error('Failed to activate tenant:', error)
  }
}

// Bulk selection methods
const isSelected = (tenantId: string): boolean => {
  return selectedTenants.value.includes(tenantId)
}

const toggleTenantSelection = (tenantId: string) => {
  const index = selectedTenants.value.indexOf(tenantId)
  if (index === -1) {
    selectedTenants.value.push(tenantId)
  } else {
    selectedTenants.value.splice(index, 1)
  }
}

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selectedTenants.value = []
  } else {
    selectedTenants.value = filteredTenants.value.map(t => t.id)
  }
}

const clearSelection = () => {
  selectedTenants.value = []
}

// Bulk operations
const bulkSuspend = async () => {
  if (selectedTenants.value.length === 0) return

  isBulkProcessing.value = true
  try {
    const reason = 'Bulk suspension by administrator'
    for (const tenantId of selectedTenants.value) {
      await TenantService.suspendTenant(tenantId, reason)
    }
    await loadTenants()
    clearSelection()
  } catch (error) {
    console.error('Failed to bulk suspend tenants:', error)
  } finally {
    isBulkProcessing.value = false
  }
}

const bulkActivate = async () => {
  if (selectedTenants.value.length === 0) return

  isBulkProcessing.value = true
  try {
    // Migrated 2026-06-09 to PATCH /:id { action:"activate" } — legacy
    // POST /:id/activate deprecated, sunsets 2026-08-11.
    const apiClient = (await import('@/services/apiClient')).createApiClient()
    for (const tenantId of selectedTenants.value) {
      await apiClient.patch(`/admin/tenants/${tenantId}`, { action: 'activate' })
    }
    await loadTenants()
    clearSelection()
  } catch (error) {
    console.error('Failed to bulk activate tenants:', error)
  } finally {
    isBulkProcessing.value = false
  }
}

const openBulkDeleteModal = () => {
  if (selectedTenants.value.length === 0) return
  showBulkDeleteModal.value = true
}

const closeBulkDeleteModal = () => {
  showBulkDeleteModal.value = false
}

const handleBulkDeleteConfirm = async () => {
  if (selectedTenants.value.length === 0) return

  isBulkProcessing.value = true
  try {
    const reason = bulkDeleteReason.value || 'Bulk deletion by administrator'
    for (const tenantId of selectedTenants.value) {
      await TenantService.deleteTenant(tenantId, reason)
    }
    await loadTenants()
    clearSelection()
    closeBulkDeleteModal()
    bulkDeleteReason.value = ''
  } catch (error) {
    console.error('Failed to bulk delete tenants:', error)
  } finally {
    isBulkProcessing.value = false
  }
}

const getPlanClass = (plan: string) => {
  switch (plan) {
    case 'starter': return 'bg-gray-100 text-gray-800'
    case 'professional': return 'bg-blue-100 text-blue-800'
    case 'enterprise': return 'bg-purple-100 text-purple-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

const getStatusClass = (status: string) => {
  switch (status) {
    case 'active': return 'bg-green-100 text-green-800'
    case 'inactive': return 'bg-gray-100 text-gray-800'
    case 'suspended': return 'bg-red-100 text-red-800'
    case 'pending': return 'bg-yellow-100 text-yellow-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

const formatDate = (dateString: string) => {
  return formatTimestamp(dateString)
}

// Health Score Methods
const getHealthScore = (tenant: Tenant): number => {
  // Calculate health score based on multiple factors
  // This is a simplified calculation - in production this would come from the backend
  const userUtilization = (tenant.stats.userCount / tenant.settings.features.maxUsers) * 100
  const propertyUtilization = (tenant.stats.propertyCount / tenant.settings.features.maxProperties) * 100
  const storageUtilization = (tenant.stats.storageUsed / tenant.stats.storageLimit) * 100
  const activityScore = tenant.stats.activeSessionCount > 0 ? 100 : 50

  // Average of all factors (weighted)
  const healthScore = (
    userUtilization * 0.3 +
    propertyUtilization * 0.2 +
    (100 - storageUtilization) * 0.3 + // Inverse storage (lower is better)
    activityScore * 0.2
  )

  return Math.round(Math.min(100, Math.max(0, healthScore)))
}

const getHealthStatus = (score: number): string => {
  if (score >= 90) return 'Healthy'
  if (score >= 70) return 'Warning'
  return 'Critical'
}

// Translated label for display; getHealthStatus() above stays untranslated
// because its return value is also used for filter-value comparisons.
const getHealthStatusLabel = (score: number): string => {
  if (score >= 90) return t('tenants.status.healthy')
  if (score >= 70) return t('tenants.status.warning')
  return t('tenants.status.critical')
}

const getHealthIcon = (score: number) => {
  if (score >= 90) return CheckCircleIcon
  if (score >= 70) return ExclamationTriangleIcon
  return XCircleIcon
}

const getHealthIconClass = (score: number): string => {
  if (score >= 90) return 'text-green-600'
  if (score >= 70) return 'text-yellow-600'
  return 'text-red-600'
}

const getHealthTextClass = (score: number): string => {
  if (score >= 90) return 'text-green-700'
  if (score >= 70) return 'text-yellow-700'
  return 'text-red-700'
}

// User Growth Methods
const getUserGrowth = (tenant: Tenant): number => {
  // Mock user growth percentage - in production this would come from the backend
  // Generate a consistent "random" value based on tenant ID for demonstration
  const hash = tenant.id.split('').reduce((acc, char) => acc + char.charCodeAt(0), 0)
  const growth = ((hash % 26) - 10) // Range: -10 to +15
  return growth
}

const getUserGrowthLabel = (growth: number): string => {
  if (growth === 0) return '0%'
  const arrow = growth > 0 ? '↑' : '↓'
  return `${arrow} ${Math.abs(growth)}%`
}

const getUserGrowthClass = (growth: number): string => {
  if (growth > 0) return 'text-green-600'
  if (growth < 0) return 'text-red-600'
  return 'text-gray-600'
}

// Lifecycle
onMounted(() => {
  loadTenants()
})
</script>