<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <HeartIcon class="h-8 w-8 text-primary-600" />
            </div>
            <div class="ml-4">
              <div class="text-lg font-medium text-gray-900">
                {{ $t('tenant.health.monitoring') }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('tenant.health.subtitle') }}
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Time Range Selector -->
            <select
              v-model="selectedTimeRange"
              @change="refreshData"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            >
              <option value="1h">{{ $t('tenant.health.timeRange.lastHour') }}</option>
              <option value="24h">{{ $t('tenant.health.timeRange.last24Hours') }}</option>
              <option value="7d">{{ $t('tenant.health.timeRange.last7Days') }}</option>
              <option value="30d">{{ $t('tenant.health.timeRange.last30Days') }}</option>
            </select>

            <!-- Refresh Button -->
            <button
              @click="refreshData"
              :disabled="loading"
              class="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm bg-white text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <ArrowPathIcon
                class="h-4 w-4"
                :class="{ 'animate-spin': loading }"
              />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <!-- System Health Overview -->
      <div class="mb-8">
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="metric in systemMetrics"
            :key="metric.key"
            class="bg-white overflow-hidden shadow rounded-lg"
          >
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <component
                    :is="metric.icon"
                    class="h-6 w-6"
                    :class="metric.iconColor"
                  />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ metric.label }}
                    </dt>
                    <dd>
                      <div class="text-lg font-medium text-gray-900">
                        {{ metric.value }}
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
                  :class="getTrendColor(metric)"
                >
                  {{ metric.change }}
                </span>
                <span class="text-gray-500 ml-1">{{ $t('tenant.health.fromPrevious') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Health Dashboard Component -->
      <TenantHealthDashboard
        :time-range="selectedTimeRange"
        :auto-refresh="true"
        @alert-triggered="handleAlert"
      />

      <!-- Tenant Health List -->
      <div class="mt-8 bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              {{ $t('tenant.health.tenantList.title') }}
            </h3>
            <div class="flex items-center space-x-3">
              <!-- Filter by health status -->
              <select
                v-model="healthFilter"
                @change="filterTenants"
                class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
              >
                <option value="all">{{ $t('tenant.health.filters.all') }}</option>
                <option value="critical">{{ $t('tenant.health.filters.critical') }}</option>
                <option value="warning">{{ $t('tenant.health.filters.warning') }}</option>
                <option value="healthy">{{ $t('tenant.health.filters.healthy') }}</option>
              </select>

              <!-- Search -->
              <div class="relative">
                <input
                  v-model="searchQuery"
                  type="text"
                  :placeholder="$t('tenant.health.search.placeholder')"
                  class="block w-full pr-10 sm:text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
                />
                <div class="absolute inset-y-0 right-0 pr-3 flex items-center">
                  <MagnifyingGlassIcon class="h-4 w-4 text-gray-400" />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="text-center py-12">
          <svg class="animate-spin h-8 w-8 text-primary-600 mx-auto" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <p class="mt-2 text-sm text-gray-500">{{ $t('tenant.health.loading') }}</p>
        </div>

        <!-- Tenant Health Table -->
        <div v-else class="overflow-hidden">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('tenant.health.table.tenant') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('tenant.health.table.status') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('tenant.health.table.healthScore') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('tenant.health.table.lastCheck') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ $t('tenant.health.table.alerts') }}
                </th>
                <th scope="col" class="relative px-6 py-3">
                  <span class="sr-only">{{ $t('tenant.health.table.actions') }}</span>
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="tenant in filteredTenants"
                :key="tenant.id"
                class="hover:bg-gray-50"
              >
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
                      <div class="text-sm font-medium text-gray-900">{{ tenant.name }}</div>
                      <div class="text-sm text-gray-500">{{ tenant.domain }}.maagi.com</div>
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
                    <div class="flex-shrink-0 mr-3">
                      <component
                        :is="getHealthIcon(tenant.healthScore)"
                        class="h-5 w-5"
                        :class="getHealthIconColor(tenant.healthScore)"
                      />
                    </div>
                    <div>
                      <div class="text-sm font-medium text-gray-900">
                        {{ Math.round(tenant.healthScore) }}%
                      </div>
                      <div class="w-20 bg-gray-200 rounded-full h-2">
                        <div
                          class="h-2 rounded-full"
                          :class="getHealthBarColor(tenant.healthScore)"
                          :style="{ width: `${tenant.healthScore}%` }"
                        ></div>
                      </div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatRelativeTime(tenant.lastHealthCheck) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div v-if="tenant.activeAlerts > 0" class="flex items-center">
                    <ExclamationTriangleIcon class="h-4 w-4 text-red-500 mr-1" />
                    <span class="text-sm font-medium text-red-600">{{ tenant.activeAlerts }}</span>
                  </div>
                  <span v-else class="text-sm text-gray-500">{{ $t('tenant.health.noAlerts') }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <div class="flex items-center space-x-2">
                    <button
                      @click="viewTenantHealth(tenant)"
                      class="text-primary-600 hover:text-primary-900"
                    >
                      {{ $t('tenant.health.actions.viewDetails') }}
                    </button>
                    <button
                      v-if="tenant.activeAlerts > 0"
                      @click="resolveAlerts(tenant)"
                      class="text-yellow-600 hover:text-yellow-900"
                    >
                      {{ $t('tenant.health.actions.resolveAlerts') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Empty State -->
          <div v-if="filteredTenants.length === 0" class="text-center py-12">
            <HeartIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('tenant.health.empty.title') }}</h3>
            <p class="mt-1 text-sm text-gray-500">{{ $t('tenant.health.empty.description') }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  HeartIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ServerIcon,
  UsersIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import TenantHealthDashboard from '../components/TenantHealthDashboard.vue'
import { useTenantHealthMonitoring } from '../composables/useTenantHealthMonitoring'

const { t } = useI18n()
const healthMonitoring = useTenantHealthMonitoring()

// State
const loading = ref(false)
const selectedTimeRange = ref('24h')
const healthFilter = ref('all')
const searchQuery = ref('')

// System metrics
const systemMetrics = ref([
  {
    key: 'overall_health',
    label: t('tenant.health.metrics.overallHealth'),
    value: '84.2%',
    change: '+2.1%',
    trend: 'up',
    isPositive: true,
    icon: HeartIcon,
    iconColor: 'text-green-600'
  },
  {
    key: 'active_tenants',
    label: t('tenant.health.metrics.activeTenants'),
    value: '127/142',
    change: '+3',
    trend: 'up',
    isPositive: true,
    icon: UsersIcon,
    iconColor: 'text-blue-600'
  },
  {
    key: 'critical_alerts',
    label: t('tenant.health.metrics.criticalAlerts'),
    value: '5',
    change: '-2',
    trend: 'down',
    isPositive: true,
    icon: ExclamationTriangleIcon,
    iconColor: 'text-red-600'
  },
  {
    key: 'avg_response_time',
    label: t('tenant.health.metrics.avgResponseTime'),
    value: '245ms',
    change: '-12ms',
    trend: 'down',
    isPositive: true,
    icon: ClockIcon,
    iconColor: 'text-purple-600'
  }
])

// Mock tenant health data
const tenants = ref([
  {
    id: '1',
    name: 'Agence Immobilière Dakar',
    domain: 'agence-dakar',
    status: 'active',
    healthScore: 96.5,
    lastHealthCheck: new Date(Date.now() - 1000 * 60 * 5).toISOString(), // 5 min ago
    activeAlerts: 0
  },
  {
    id: '2',
    name: 'Sénégal Properties',
    domain: 'senegal-properties',
    status: 'active',
    healthScore: 78.2,
    lastHealthCheck: new Date(Date.now() - 1000 * 60 * 8).toISOString(), // 8 min ago
    activeAlerts: 2
  },
  {
    id: '3',
    name: 'Legacy Real Estate',
    domain: 'legacy-re',
    status: 'active',
    healthScore: 45.8,
    lastHealthCheck: new Date(Date.now() - 1000 * 60 * 15).toISOString(), // 15 min ago
    activeAlerts: 5
  }
])

// Computed
const filteredTenants = computed(() => {
  let filtered = tenants.value

  // Filter by health status
  if (healthFilter.value !== 'all') {
    filtered = filtered.filter(tenant => {
      if (healthFilter.value === 'critical') return tenant.healthScore < 60
      if (healthFilter.value === 'warning') return tenant.healthScore >= 60 && tenant.healthScore < 80
      if (healthFilter.value === 'healthy') return tenant.healthScore >= 80
      return true
    })
  }

  // Filter by search query
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(tenant =>
      matchesSearch(tenant.name, query) ||
      matchesSearch(tenant.domain, query)
    )
  }

  return filtered
})

// Methods
const refreshData = async () => {
  loading.value = true
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))

    // Update tenant health scores (simulate real-time changes)
    tenants.value.forEach(tenant => {
      tenant.healthScore = Math.max(0, Math.min(100, tenant.healthScore + (Math.random() - 0.5) * 5))
      tenant.lastHealthCheck = new Date().toISOString()
    })
  } finally {
    loading.value = false
  }
}

const filterTenants = () => {
  // Filtering is handled by computed property
}

const viewTenantHealth = (tenant: any) => {
  // Navigate to detailed tenant health view
  console.log('View tenant health details:', tenant)
}

const resolveAlerts = (tenant: any) => {
  // Open alerts resolution modal
  console.log('Resolve alerts for tenant:', tenant)
}

const handleAlert = (alert: any) => {
  // Handle alert from health dashboard
  console.log('Health alert triggered:', alert)
}

// Utility methods
const getTrendColor = (metric: any) => {
  if (metric.trend === 'stable') return 'text-gray-500'

  // For up trends: green if positive, red if negative
  if (metric.trend === 'up') {
    return metric.isPositive ? 'text-green-600' : 'text-red-600'
  }

  // For down trends: red if positive (bad decrease), green if negative (good decrease)
  if (metric.trend === 'down') {
    return metric.isPositive ? 'text-red-600' : 'text-green-600'
  }

  return 'text-gray-500'
}

const getStatusBadgeClass = (status: string) => {
  const classes = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800',
    onboarding: 'bg-blue-100 text-blue-800'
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

const getHealthBarColor = (score: number) => {
  if (score >= 80) return 'bg-green-500'
  if (score >= 60) return 'bg-yellow-500'
  return 'bg-red-500'
}

const formatRelativeTime = (timestamp: string) => {
  const now = new Date()
  const time = new Date(timestamp)
  const diffInMinutes = Math.floor((now.getTime() - time.getTime()) / (1000 * 60))

  if (diffInMinutes < 1) return t('common.time.now')
  if (diffInMinutes < 60) return t('common.time.minutesAgo', { minutes: diffInMinutes })

  const diffInHours = Math.floor(diffInMinutes / 60)
  if (diffInHours < 24) return t('common.time.hoursAgo', { hours: diffInHours })

  const diffInDays = Math.floor(diffInHours / 24)
  return t('common.time.daysAgo', { days: diffInDays })
}

// Auto-refresh every 30 seconds
let refreshInterval: NodeJS.Timeout

onMounted(async () => {
  await refreshData()

  refreshInterval = setInterval(async () => {
    await refreshData()
  }, 30000) // 30 seconds
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>