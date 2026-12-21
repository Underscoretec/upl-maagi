<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <BuildingOfficeIcon class="h-8 w-8 text-primary-600" />
            </div>
            <div class="ml-4">
              <div class="text-lg font-medium text-gray-900">
                {{ $t('tenant.operationsCenter.title') }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('tenant.operationsCenter.subtitle') }}
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <PlusIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.actions.createExpress') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <!-- Quick Stats Cards -->
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <div
          v-for="stat in dashboardStats"
          :key="stat.name"
          class="bg-white overflow-hidden shadow rounded-lg"
        >
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <component
                  :is="stat.icon"
                  class="h-6 w-6"
                  :class="stat.iconColor"
                />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">
                    {{ stat.name }}
                  </dt>
                  <dd>
                    <div class="text-lg font-medium text-gray-900">
                      {{ stat.value }}
                    </div>
                  </dd>
                </dl>
              </div>
            </div>
          </div>
          <div class="bg-gray-50 px-5 py-3">
            <div class="text-sm">
              <span
                class="font-medium"
                :class="{
                  'text-green-600': stat.changeType === 'increase',
                  'text-red-600': stat.changeType === 'decrease',
                  'text-gray-500': stat.changeType === 'neutral'
                }"
              >
                {{ stat.change }}
              </span>
              <span class="text-gray-500 ml-1">{{ $t('common.dates.thisMonth') }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Dashboard Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left Column - Tenant List & Quick Actions -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Tenant List -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <div class="flex items-center justify-between">
                <h3 class="text-lg leading-6 font-medium text-gray-900">
                  {{ $t('tenant.list.title') }}
                </h3>
                <div class="flex items-center space-x-3">
                  <!-- Bulk operations button -->
                  <button
                    v-if="hasSelection"
                    @click="showBulkOperationsModal = true"
                    class="inline-flex items-center px-3 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    data-testid="bulk-operations-button"
                  >
                    <CogIcon class="h-4 w-4 mr-2" />
                    {{ $t('tenant.bulkOperations.title') }} ({{ selectionCount }})
                  </button>

                  <div class="relative">
                    <input
                      v-model="searchQuery"
                      type="text"
                      :placeholder="$t('tenant.list.search.placeholder')"
                      class="block w-full pr-10 sm:text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
                      data-testid="search-input"
                    />
                    <div class="absolute inset-y-0 right-0 pr-3 flex items-center">
                      <MagnifyingGlassIcon class="h-4 w-4 text-gray-400" />
                    </div>
                  </div>

                  <!-- Advanced filters toggle -->
                  <button
                    @click="showAdvancedFilters = true"
                    :class="[
                      'inline-flex items-center p-2 border rounded-md shadow-sm text-sm font-medium focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500',
                      hasActiveFilters
                        ? 'border-primary-300 bg-primary-50 text-primary-700'
                        : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50'
                    ]"
                    data-testid="advanced-filters-button"
                  >
                    <AdjustmentsHorizontalIcon class="h-4 w-4" />
                    <span v-if="hasActiveFilters" class="ml-1 text-xs bg-primary-100 text-primary-800 rounded-full px-2 py-1">
                      {{ activeFilterCount }}
                    </span>
                  </button>

                  <button
                    @click="refreshTenants"
                    :disabled="loading"
                    class="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm bg-white text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                    data-testid="refresh-button"
                  >
                    <ArrowPathIcon
                      class="h-4 w-4"
                      :class="{ 'animate-spin': loading }"
                    />
                  </button>
                </div>
              </div>
            </div>

            <!-- Tenant Table -->
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <!-- Bulk selection column -->
                    <th scope="col" class="relative px-6 py-3">
                      <input
                        type="checkbox"
                        :checked="allSelected"
                        :indeterminate="someSelected"
                        @change="toggleSelectAll"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                        data-testid="select-all-checkbox"
                      />
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                    >
                      {{ $t('tenant.list.columns.organization') }}
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                    >
                      {{ $t('tenant.list.columns.status') }}
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                    >
                      {{ $t('tenant.list.columns.health') }}
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider"
                    >
                      {{ $t('tenant.list.columns.users') }}
                    </th>
                    <th scope="col" class="relative px-6 py-3">
                      <span class="sr-only">{{ $t('tenant.list.columns.actions') }}</span>
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="tenant in filteredTenants" :key="tenant.id" :data-testid="`tenant-row-${tenant.id}`">
                    <!-- Selection checkbox -->
                    <td class="relative px-6 py-4 whitespace-nowrap">
                      <input
                        type="checkbox"
                        :checked="isTenantSelected(tenant.id)"
                        @change="toggleTenantSelection(tenant.id)"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                        :data-testid="`tenant-checkbox-${tenant.id}`"
                      />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="flex-shrink-0 h-10 w-10">
                          <div class="h-10 w-10 rounded-full bg-primary-100 flex items-center justify-center">
                            <span class="text-sm font-medium text-primary-700">
                              {{ tenant.name.charAt(0).toUpperCase() }}
                            </span>
                          </div>
                        </div>
                        <div class="ml-4">
                          <div class="text-sm font-medium text-gray-900">
                            {{ tenant.name }}
                          </div>
                          <div class="text-sm text-gray-500">
                            {{ tenant.domain }}.maagi.com
                          </div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span
                        class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                        :class="getStatusBadgeClass(tenant.status)"
                      >
                        {{ $t(`tenant.status.${tenant.status}`) }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="flex-shrink-0 mr-2">
                          <component
                            :is="getHealthIcon(tenant.healthScore)"
                            class="h-5 w-5"
                            :class="getHealthIconColor(tenant.healthScore)"
                          />
                        </div>
                        <div class="text-sm text-gray-900">
                          {{ Math.round(tenant.healthScore) }}%
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {{ tenant.activeUsers }}/{{ tenant.maxUsers }}
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <div class="flex items-center justify-end gap-1">
                        <button
                          @click="viewTenantDetails(tenant)"
                          class="p-1.5 text-gray-500 hover:text-primary-700 hover:bg-primary-50 rounded-md transition-colors"
                          :title="$t('tenant.list.actions.view')"
                        >
                          <EyeIcon class="h-4 w-4" />
                        </button>
                        <button
                          @click="viewTenantHealth(tenant)"
                          class="p-1.5 text-gray-500 hover:text-green-700 hover:bg-green-50 rounded-md transition-colors"
                          :title="$t('tenant.list.actions.health')"
                        >
                          <HeartIcon class="h-4 w-4" />
                        </button>
                        <button
                          @click="initiateReset(tenant)"
                          :disabled="isSystemTenant(tenant)"
                          :class="[
                            'p-1.5 rounded-md transition-colors',
                            isSystemTenant(tenant)
                              ? 'text-gray-300 cursor-not-allowed'
                              : 'text-gray-500 hover:text-red-700 hover:bg-red-50'
                          ]"
                          :title="isSystemTenant(tenant) ? $t('tenant.resetData.systemTenantDisabled') : $t('tenant.resetData.button')"
                        >
                          <ArrowPathRoundedSquareIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                  <tr v-if="filteredTenants.length === 0">
                    <td colspan="5" class="px-6 py-12 text-center">
                      <div class="text-sm text-gray-500">
                        <template v-if="searchQuery">
                          {{ $t('tenant.list.search.noResults') }}
                        </template>
                        <template v-else>
                          {{ $t('tenant.list.empty.description') }}
                        </template>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Right Column - Quick Actions & Live Metrics -->
        <div class="space-y-6">
          <!-- Quick Actions -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('navigation.quickActions') }}
              </h3>
            </div>
            <div class="px-4 pb-6 space-y-3">
              <button
                @click="showCreateModal = true"
                class="w-full flex items-center px-3 py-2 text-sm font-medium text-left text-gray-700 rounded-md hover:bg-gray-50"
              >
                <PlusIcon class="mr-3 h-4 w-4 text-gray-400" />
                {{ $t('tenant.expressCreation.title') }}
              </button>
              <button
                @click="showTemplatesModal = true"
                class="w-full flex items-center px-3 py-2 text-sm font-medium text-left text-gray-700 rounded-md hover:bg-gray-50"
              >
                <DocumentDuplicateIcon class="mr-3 h-4 w-4 text-gray-400" />
                {{ $t('tenant.templates.title') }}
              </button>
              <button
                @click="exportTenantData"
                class="w-full flex items-center px-3 py-2 text-sm font-medium text-left text-gray-700 rounded-md hover:bg-gray-50"
              >
                <ArrowDownTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                {{ $t('tenant.actions.export') }}
              </button>
            </div>
          </div>

          <!-- Live Metrics -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.performance.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('tenant.health.details.lastUpdated', { time: lastUpdated }) }}
              </p>
            </div>
            <div class="px-4 pb-6 space-y-4">
              <div v-for="metric in performanceMetrics" :key="metric.name">
                <div class="flex items-center justify-between">
                  <div class="text-sm font-medium text-gray-900">
                    {{ metric.name }}
                  </div>
                  <div class="text-sm text-gray-500">
                    {{ metric.value }}
                  </div>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="h-2 rounded-full"
                    :class="getMetricBarColor(metric.score)"
                    :style="{ width: `${metric.score}%` }"
                  ></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Express Tenant Creation Modal -->
    <ExpressTenantCreationModal
      v-if="showCreateModal"
      @close="showCreateModal = false"
      @created="handleTenantCreated"
    />

    <!-- Templates Modal -->
    <TenantTemplatesModal
      v-if="showTemplatesModal"
      @close="showTemplatesModal = false"
      @template-selected="handleTemplateSelected"
    />

    <!-- Phase 2: Advanced Management Features -->
    <!-- Bulk Operations Modal -->
    <BulkOperationsModal
      v-if="showBulkOperationsModal"
      :show="showBulkOperationsModal"
      :selected-tenants="selectedTenants"
      @close="showBulkOperationsModal = false"
      @operation-completed="handleBulkOperationCompleted"
    />

    <!-- Advanced Filter Sidebar -->
    <AdvancedFilterSidebar
      :show="showAdvancedFilters"
      @close="showAdvancedFilters = false"
      @apply="handleFiltersApplied"
    />

    <!-- Reset Data Confirmation Modal -->
    <Teleport to="body">
      <div v-if="showResetModal" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="showResetModal = false" />
          <div class="relative bg-white rounded-lg shadow-xl max-w-lg w-full p-6 z-10">
            <div class="mb-4">
              <div class="flex items-center">
                <ExclamationTriangleIcon class="h-6 w-6 text-red-600 mr-2" />
                <h3 class="text-lg font-medium text-gray-900">{{ $t('tenant.resetData.title') }}</h3>
              </div>
              <p class="mt-2 text-sm text-gray-500">{{ $t('tenant.resetData.warning') }}</p>
              <p class="mt-1 text-sm font-medium text-gray-700">{{ resetTenant?.name }}</p>
            </div>

            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenant.resetData.reason') }}</label>
                <input
                  v-model="resetReason"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-red-500 focus:ring-red-500 sm:text-sm"
                  :placeholder="$t('tenant.resetData.reasonPlaceholder')"
                />
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">
                  {{ $t('tenant.resetData.confirmLabel', { name: resetTenant?.name }) }}
                </label>
                <input
                  v-model="resetConfirmation"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-red-500 focus:ring-red-500 sm:text-sm"
                  :placeholder="resetTenant?.name"
                />
              </div>
            </div>

            <div v-if="resetError" class="mt-4 p-3 bg-red-50 rounded-md">
              <p class="text-sm text-red-700">{{ resetError }}</p>
            </div>

            <div class="mt-6 flex justify-end space-x-3">
              <button
                @click="closeResetModal"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
              >
                {{ $t('common.cancel') }}
              </button>
              <button
                @click="executeReset"
                :disabled="!canReset || resetting"
                class="px-4 py-2 text-sm font-medium text-white bg-red-600 border border-transparent rounded-md hover:bg-red-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <template v-if="resetting">
                  <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white inline" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  {{ $t('tenant.resetData.resetting') }}
                </template>
                <template v-else>
                  {{ $t('tenant.resetData.confirm') }}
                </template>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  BuildingOfficeIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  DocumentDuplicateIcon,
  ArrowDownTrayIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  ClockIcon,
  UsersIcon,
  ServerIcon,
  ChartBarIcon,
  CursorArrowRaysIcon,
  CogIcon,
  AdjustmentsHorizontalIcon,
  EyeIcon,
  HeartIcon,
  ArrowPathRoundedSquareIcon
} from '@heroicons/vue/24/outline'
import ExpressTenantCreationModal from '../components/ExpressTenantCreationModal.vue'
import TenantTemplatesModal from '../components/TenantTemplatesModal.vue'
import BulkOperationsModal from '../components/BulkOperationsModal.vue'
import AdvancedFilterSidebar from '../components/AdvancedFilterSidebar.vue'
import { useTenantOperationsService } from '../composables/useTenantOperationsService'
import { useBulkTenantOperations } from '../composables/useBulkTenantOperations'
import { useAdvancedTenantFiltering } from '../composables/useAdvancedTenantFiltering'
import { tenantApiService } from '../services/tenantApiService'
import type { TenantResetResult } from '../services/tenantApiService'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const route = useRoute()
const router = useRouter()

// State
const searchQuery = ref('')
const loading = ref(false)
const showCreateModal = ref(false)
const showTemplatesModal = ref(false)
const lastUpdated = ref(new Date().toLocaleTimeString())

// Phase 2: Advanced Management State
const showBulkOperationsModal = ref(false)
const showAdvancedFilters = ref(false)

// Reset Data state
const showResetModal = ref(false)
const resetTenant = ref<any>(null)
const resetReason = ref('')
const resetConfirmation = ref('')
const resetting = ref(false)
const resetResult = ref<TenantResetResult | null>(null)
const resetError = ref('')

// Service
const {
  tenants,
  dashboardStats,
  performanceMetrics,
  fetchTenants,
  fetchDashboardStats,
  refreshData,
  startRealTimeUpdates,
  stopRealTimeUpdates
} = useTenantOperationsService()

// Bulk Operations
const {
  selectedTenants,
  hasSelection,
  selectionCount,
  toggleTenantSelection,
  selectAllTenants,
  clearSelection,
  isTenantSelected
} = useBulkTenantOperations()

// Advanced Filtering
const {
  hasActiveFilters,
  activeFilterCount
} = useAdvancedTenantFiltering()

// Computed
const filteredTenants = computed(() => {
  if (!searchQuery.value) return tenants.value

  const query = searchQuery.value.toLowerCase()
  return tenants.value.filter(tenant =>
    matchesSearch(tenant.name, query) ||
    matchesSearch(tenant.domain, query) ||
    matchesSearch(tenant.adminEmail, query)
  )
})

const allSelected = computed(() => {
  return filteredTenants.value.length > 0 &&
         filteredTenants.value.every(tenant => isTenantSelected(tenant.id))
})

const someSelected = computed(() => {
  return selectedTenants.value.length > 0 && !allSelected.value
})

const canReset = computed(() => {
  return resetReason.value.trim() !== '' &&
         resetConfirmation.value === resetTenant.value?.name
})

// Methods
const refreshTenants = async () => {
  loading.value = true
  try {
    await refreshData()
    lastUpdated.value = new Date().toLocaleTimeString()
  } finally {
    loading.value = false
  }
}

const viewTenantDetails = (tenant: any) => {
  router.push({ name: 'tenant-detail', params: { id: tenant.id } })
}

const viewTenantHealth = (tenant: any) => {
  router.push({ name: 'tenant-health-monitoring', query: { tenant: tenant.id } })
}

const handleTenantCreated = (tenant: any) => {
  showCreateModal.value = false
  refreshTenants()
  // Show success notification
}

const handleTemplateSelected = (template: any) => {
  showTemplatesModal.value = false
  showCreateModal.value = true
  // Pre-fill modal with template
}

const exportTenantData = () => {
  // Export tenant data
  console.log('Export tenant data')
}

// Phase 2: Advanced Management Methods
const toggleSelectAll = () => {
  if (allSelected.value) {
    clearSelection()
  } else {
    selectAllTenants(filteredTenants.value.map(t => t.id))
  }
}

const handleBulkOperationCompleted = (result: any) => {
  // Refresh tenant data after bulk operation
  refreshTenants()
  lastUpdated.value = new Date().toLocaleTimeString()

  // Clear selection if operation was successful
  if (result.failed === 0) {
    clearSelection()
  }
}

const handleFiltersApplied = () => {
  showAdvancedFilters.value = false
  // Clear selection when filters change
  clearSelection()
}

const getStatusBadgeClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800',
    onboarding: 'bg-blue-100 text-blue-800',
    trial: 'bg-yellow-100 text-yellow-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

const getHealthIcon = (score: number) => {
  if (score >= 80) return CheckCircleIcon
  if (score >= 60) return ExclamationTriangleIcon
  return XCircleIcon
}

const getHealthIconColor = (score: number) => {
  if (score >= 80) return 'text-green-500'
  if (score >= 60) return 'text-yellow-500'
  return 'text-red-500'
}

const getMetricBarColor = (score: number) => {
  if (score >= 80) return 'bg-green-500'
  if (score >= 60) return 'bg-yellow-500'
  return 'bg-red-500'
}

const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

const isSystemTenant = (tenant: any) => {
  return tenant.id === SYSTEM_TENANT_ID
}

const initiateReset = (tenant: any) => {
  resetTenant.value = tenant
  resetReason.value = ''
  resetConfirmation.value = ''
  resetResult.value = null
  resetError.value = ''
  showResetModal.value = true
}

const executeReset = async () => {
  if (!resetTenant.value || !canReset.value) return

  resetting.value = true
  resetError.value = ''

  try {
    const result = await tenantApiService.resetTenantData(
      resetTenant.value.id,
      resetReason.value,
      resetConfirmation.value
    )
    // Close modal and show toast notification
    const tablesReset = result.tables_reset
    closeResetModal()
    toast.success(
      t('tenant.resetData.summary', { tables: tablesReset }),
      t('tenant.resetData.success')
    )
    // Refresh tenant list after successful reset
    await refreshTenants()
  } catch (err: any) {
    resetError.value = err.message || 'Failed to reset tenant data'
  } finally {
    resetting.value = false
  }
}

const closeResetModal = () => {
  showResetModal.value = false
  resetTenant.value = null
  resetResult.value = null
  resetError.value = ''
}

// Auto-refresh data every 30 seconds
let refreshInterval: NodeJS.Timeout

onMounted(() => {
  fetchTenants()
  fetchDashboardStats()

  // Start real-time updates for live data
  startRealTimeUpdates()

  // Check for quick action from navigation
  if (route.query.action === 'express-create') {
    showCreateModal.value = true
  }

  refreshInterval = setInterval(() => {
    refreshData()
    lastUpdated.value = new Date().toLocaleTimeString()
  }, 30000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
  // Stop real-time updates
  stopRealTimeUpdates()
})

// Watch for route changes to handle navigation quick actions
watch(() => route.query.action, (newAction) => {
  if (newAction === 'express-create') {
    showCreateModal.value = true
  }
})
</script>