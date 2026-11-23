<template>
  <div class="space-y-6">
    <!-- Create New Request Button -->
    <div class="flex justify-between items-center">
      <h3 class="text-lg font-semibold text-gray-900">{{ t('properties.maintenance.title') }}</h3>
      <button class="btn-primary" @click="createNewRequest">
        <PlusIcon class="h-5 w-5 mr-2" />
        {{ t('properties.detail.createRequest') }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center h-32">
      <div class="text-center">
        <div class="inline-block h-6 w-6 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent mb-2"></div>
        <p class="text-gray-500 text-sm">{{ t('common.loading') }}</p>
      </div>
    </div>

    <!-- Active Requests Section -->
    <div v-else>
      <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.activeRequests') }}</h4>
      <div v-if="activeRequests.length === 0" class="bg-white border border-gray-200 rounded-lg overflow-hidden">
        <div class="p-8 text-center">
          <WrenchScrewdriverIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
          <p class="text-gray-500 text-sm">{{ t('properties.detail.noActiveRequests') }}</p>
          <p class="text-gray-400 text-xs mt-1">{{ t('properties.detail.activeRequestsWillAppear') }}</p>
        </div>
      </div>
      <div v-else class="space-y-3">
        <div
          v-for="request in activeRequests"
          :key="request.id"
          class="bg-white border border-gray-200 rounded-lg p-4 hover:border-gray-300 transition-colors"
        >
          <div class="flex items-start justify-between">
            <div>
              <h5 class="font-medium text-gray-900">{{ request.title }}</h5>
              <p v-if="getUnitLabel(request) || request.location" class="text-xs text-blue-600 mt-0.5">
                {{ getUnitLabel(request) }}{{ getUnitLabel(request) && request.location ? ' — ' : '' }}{{ request.location }}
              </p>
              <p class="text-sm text-gray-500 mt-1">{{ request.description }}</p>
            </div>
            <span :class="priorityClasses(request.priority)">
              {{ request.priority }}
            </span>
          </div>
          <div class="mt-3 flex items-center gap-4 text-xs text-gray-500">
            <span>{{ formatDate(request.reportedDate) }}</span>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium" :class="statusClasses(request.status)">
              {{ request.status.replace('_', ' ') }}
            </span>
            <span v-if="request.assignedContractorName">{{ request.assignedContractorName }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Maintenance Statistics -->
    <div v-if="!isLoading">
      <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.maintenanceStats') }}</h4>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
          <div class="flex items-center justify-between mb-2">
            <CurrencyDollarIcon class="h-8 w-8 text-blue-600" />
            <span class="text-xs font-medium text-blue-700 bg-blue-100 px-2 py-1 rounded">
              {{ t('common.ytd') }}
            </span>
          </div>
          <p class="text-sm text-blue-900 font-medium">{{ t('properties.detail.ytdMaintenanceSpend') }}</p>
          <p class="text-2xl font-bold text-blue-900 mt-1">{{ formatCurrency(maintenanceStats.totalCost) }}</p>
        </div>

        <div class="bg-purple-50 border border-purple-200 rounded-lg p-4">
          <div class="flex items-center justify-between mb-2">
            <ChartBarIcon class="h-8 w-8 text-purple-600" />
            <span class="text-xs font-medium text-purple-700 bg-purple-100 px-2 py-1 rounded">
              {{ t('common.average') }}
            </span>
          </div>
          <p class="text-sm text-purple-900 font-medium">{{ t('properties.detail.avgCostPerRequest') }}</p>
          <p class="text-2xl font-bold text-purple-900 mt-1">{{ formatCurrency(maintenanceStats.avgCost) }}</p>
        </div>

        <div class="bg-orange-50 border border-orange-200 rounded-lg p-4">
          <div class="flex items-center justify-between mb-2">
            <DocumentTextIcon class="h-8 w-8 text-orange-600" />
            <span class="text-xs font-medium text-orange-700 bg-orange-100 px-2 py-1 rounded">
              {{ t('common.ytd') }}
            </span>
          </div>
          <p class="text-sm text-orange-900 font-medium">{{ t('properties.detail.totalRequests') }}</p>
          <p class="text-2xl font-bold text-orange-900 mt-1">{{ maintenanceStats.total }}</p>
        </div>
      </div>
    </div>

    <!-- Maintenance History -->
    <div>
      <div class="flex items-center justify-between mb-3">
        <h4 class="text-base font-semibold text-gray-900">{{ t('properties.detail.maintenanceHistory') }}</h4>
        <button
          class="text-sm font-medium text-primary-600 hover:text-primary-700 transition-colors"
          @click="viewAllHistory"
        >
          {{ t('properties.detail.viewAll') }}
        </button>
      </div>

      <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('properties.detail.date') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('properties.detail.description') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('properties.detail.vendor') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('properties.detail.cost') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('properties.detail.status') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <template v-if="requests.length === 0">
              <tr>
                <td colspan="5" class="px-6 py-12 text-center">
                  <ClockIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
                  <p class="text-gray-500 text-sm">{{ t('properties.detail.noMaintenanceHistory') }}</p>
                  <p class="text-gray-400 text-xs mt-1">{{ t('properties.detail.historyWillAppear') }}</p>
                </td>
              </tr>
            </template>
            <tr v-else v-for="request in requests" :key="request.id">
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">{{ formatDate(request.reportedDate) }}</td>
              <td class="px-6 py-4 text-sm text-gray-900">
                {{ request.title }}
                <span v-if="getUnitLabel(request)" class="ml-2 text-xs text-blue-600">({{ getUnitLabel(request) }})</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{{ request.assignedContractorName || '-' }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">{{ request.actualCost ? formatCurrency(request.actualCost) : (request.estimatedCost ? formatCurrency(request.estimatedCost) : '-') }}</td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium" :class="statusClasses(request.status)">
                  {{ request.status.replace('_', ' ') }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Maintenance Categories -->
    <div>
      <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.commonCategories') }}</h4>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
        <div v-for="category in maintenanceCategories" :key="category.key" class="bg-gray-50 border border-gray-200 rounded-lg p-3 text-center hover:bg-gray-100 transition-colors cursor-pointer">
          <component :is="category.icon" class="h-6 w-6 text-gray-600 mx-auto mb-2" />
          <p class="text-sm font-medium text-gray-700">{{ t(`properties.maintenance.categories.${category.key}`) }}</p>
          <p class="text-xs text-gray-500 mt-1">0 {{ t('properties.detail.requests') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  WrenchScrewdriverIcon,
  CurrencyDollarIcon,
  ChartBarIcon,
  DocumentTextIcon,
  ClockIcon,
  WrenchIcon,
  BoltIcon,
  FireIcon,
  TvIcon
} from '@heroicons/vue/24/outline'
import { maintenanceApi } from '@/services/maintenanceApi'
import { unitApi } from '@/services/unitApi'
import type { Property } from '@/types/property'
import type { MaintenanceRequest } from '@/types/maintenance'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  property: Property
}

const props = defineProps<Props>()
const { t, locale } = useI18n()

// State
const requests = ref<MaintenanceRequest[]>([])
const isLoading = ref(true)
const unitMap = ref<Record<string, string>>({})

// Computed
const activeRequests = computed(() =>
  requests.value.filter(r =>
    r.status !== 'completed' && r.status !== 'closed' && r.status !== 'cancelled'
  )
)

const maintenanceStats = computed(() => {
  const total = requests.value.length
  const totalCost = requests.value.reduce((sum, r) => sum + (r.actualCost || r.estimatedCost || 0), 0)
  const avgCost = total > 0 ? totalCost / total : 0
  return { total, totalCost, avgCost }
})

// Maintenance categories
const maintenanceCategories = [
  { key: 'plumbing', icon: WrenchIcon },
  { key: 'electrical', icon: BoltIcon },
  { key: 'hvac', icon: FireIcon },
  { key: 'appliances', icon: TvIcon }
]

// Methods
function getUnitLabel(request: MaintenanceRequest): string {
  // Try API-provided unit number first
  if (request.unitNumber) {
    return `Unit ${request.unitNumber}`
  }
  // Fallback: resolve from local unit map using unitId
  if (request.unitId && unitMap.value[request.unitId]) {
    return `Unit ${unitMap.value[request.unitId]}`
  }
  // Fallback for single-unit properties: if only 1 unit exists, show it
  const entries = Object.values(unitMap.value)
  if (entries.length === 1) {
    return `Unit ${entries[0]}`
  }
  return ''
}

async function fetchMaintenanceRequests() {
  isLoading.value = true
  try {
    // Fetch maintenance requests and units in parallel
    const [maintenanceResponse, unitsResponse] = await Promise.all([
      maintenanceApi.getMaintenanceRequests({ propertyId: props.property.id }),
      unitApi.getUnits(props.property.id, 1, 100).catch(() => ({ units: [] }))
    ])

    // Handle various response shapes: { requests: [...] }, [...], or { data: [...] }
    if (Array.isArray(maintenanceResponse)) {
      requests.value = maintenanceResponse
    } else if (Array.isArray(maintenanceResponse.requests)) {
      requests.value = maintenanceResponse.requests
    } else {
      requests.value = []
    }

    // Build unit ID → unit number lookup map
    const units = Array.isArray(unitsResponse) ? unitsResponse : (unitsResponse.units || [])
    const map: Record<string, string> = {}
    for (const unit of units) {
      if (unit.id && unit.unitNumber) {
        map[unit.id] = unit.unitNumber
      }
    }
    unitMap.value = map
  } catch (error) {
    console.error('Failed to load maintenance requests:', error)
    requests.value = []
  } finally {
    isLoading.value = false
  }
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function formatCurrency(amount: number): string {
  const loc = locale.value === 'fr' ? 'fr-FR' : 'en-US'
  return new Intl.NumberFormat(loc, {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function statusClasses(status: string): string {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-indigo-100 text-indigo-800',
    assessing: 'bg-purple-100 text-purple-800',
    approved: 'bg-primary-100 text-primary-800',
    rejected: 'bg-red-100 text-red-800',
    assigned: 'bg-violet-100 text-violet-800',
    scheduled: 'bg-cyan-100 text-cyan-800',
    in_progress: 'bg-yellow-100 text-yellow-800',
    on_hold: 'bg-gray-100 text-gray-600',
    completed: 'bg-green-100 text-green-800',
    follow_up: 'bg-orange-100 text-orange-800',
    cancelled: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function priorityClasses(priority: string): string {
  const base = 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'
  switch (priority) {
    case 'emergency': return `${base} bg-red-100 text-red-800`
    case 'urgent': return `${base} bg-orange-100 text-orange-800`
    case 'normal': return `${base} bg-blue-100 text-blue-800`
    case 'low': return `${base} bg-gray-100 text-gray-800`
    default: return `${base} bg-gray-100 text-gray-800`
  }
}

function createNewRequest() {
  // TODO: Open create maintenance request modal
  console.log('Create new maintenance request')
}

function viewAllHistory() {
  // TODO: Navigate to full maintenance history
  console.log('View all maintenance history')
}

onMounted(() => {
  fetchMaintenanceRequests()
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
