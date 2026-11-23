<template>
  <div class="p-6">
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="!tenant" class="text-center py-12">
      <h2 class="text-lg font-medium text-gray-900">{{ $t('tenants.common.notFound.title') }}</h2>
      <p class="mt-1 text-sm text-gray-500">{{ $t('tenants.common.notFound.message') }}</p>
      <div class="mt-6">
        <router-link
          :to="{ name: 'tenants-list' }"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
        >
          {{ $t('tenants.common.notFound.backToList') }}
        </router-link>
      </div>
    </div>

    <div v-else>
      <!-- Header -->
      <div class="flex items-center justify-between mb-8">
        <div class="flex items-center space-x-4">
          <div
            class="w-16 h-16 rounded-xl flex items-center justify-center text-white text-xl font-bold"
            :style="{ backgroundColor: tenant.settings.branding.primaryColor }"
          >
            {{ tenant.name.charAt(0).toUpperCase() }}
          </div>
          <div>
            <h1 class="text-2xl font-bold text-gray-900">{{ tenant.name }}</h1>
            <p class="text-sm text-gray-500">{{ tenant.domain }}</p>
            <div class="flex items-center mt-1 space-x-2">
              <span
                class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                :class="getStatusClass(tenant.status)"
              >
                {{ $t(`tenants.status.${tenant.status}`) }}
              </span>
              <span
                class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                :class="getPlanClass(tenant.plan)"
              >
                {{ $t(`tenants.plans.${tenant.plan}`) }}
              </span>
              <!-- Quick Health Status -->
              <span
                v-if="healthScore"
                class="inline-flex items-center px-2 py-1 text-xs font-semibold rounded-full"
                :class="getHealthStatusClass(healthScore.overall_score)"
              >
                <span class="mr-1">❤️</span>
                {{ Math.round(healthScore.overall_score) }}
              </span>
            </div>
          </div>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="switchToTenant"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
          >
            <ArrowRightOnRectangleIcon class="h-4 w-4 mr-2" />
            {{ $t('tenants.detail.switchToTenant') }}
          </button>
          <router-link
            :to="{ name: 'tenant-edit', params: { id: tenant.id } }"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
          >
            <PencilIcon class="h-4 w-4 mr-2" />
            {{ $t('tenants.detail.editTenant') }}
          </router-link>
        </div>
      </div>

      <!-- Tab Navigation -->
      <div class="border-b border-gray-200 mb-6">
        <nav class="-mb-px flex space-x-8" :aria-label="$t('tenants.detail.tabsAriaLabel')">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              activeTab === tab.id
                ? 'border-primary-600 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
            :aria-current="activeTab === tab.id ? 'page' : undefined"
          >
            {{ tab.label }}
          </button>
        </nav>
      </div>

      <!-- Tab Content: Overview -->
      <div v-if="activeTab === 'overview'">
        <!-- Overview Cards -->
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center">
              <UsersIcon class="h-5 w-5 text-blue-600" />
            </div>
            <div class="ml-4">
              <div class="text-2xl font-bold text-gray-900">{{ tenant.stats.userCount }}</div>
              <div class="text-sm text-gray-500">{{ $t('tenants.detail.overview.users') }}</div>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="w-8 h-8 bg-green-100 rounded-lg flex items-center justify-center">
              <BuildingOfficeIcon class="h-5 w-5 text-green-600" />
            </div>
            <div class="ml-4">
              <div class="text-2xl font-bold text-gray-900">{{ tenant.stats.propertyCount }}</div>
              <div class="text-sm text-gray-500">{{ $t('tenants.detail.overview.properties') }}</div>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="w-8 h-8 bg-purple-100 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="h-5 w-5 text-purple-600" />
            </div>
            <div class="ml-4">
              <div class="text-2xl font-bold text-gray-900">{{ tenant.stats.activeSessionCount }}</div>
              <div class="text-sm text-gray-500">{{ $t('tenants.detail.overview.activeSessions') }}</div>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="w-8 h-8 bg-yellow-100 rounded-lg flex items-center justify-center">
              <CircleStackIcon class="h-5 w-5 text-yellow-600" />
            </div>
            <div class="ml-4">
              <div class="text-2xl font-bold text-gray-900">{{ formatStorage(tenant.stats.storageUsed) }}</div>
              <div class="text-sm text-gray-500">{{ $t('tenants.detail.overview.storageUsed') }}</div>
            </div>
          </div>
        </div>
      </div>

        <!-- Details Sections -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- General Information -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.overview.generalInfo') }}</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.orgName') }}</label>
              <div class="mt-1 text-sm text-gray-900">{{ tenant.name }}</div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.domain') }}</label>
              <div class="mt-1 text-sm text-gray-900">{{ tenant.domain }}</div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.plan') }}</label>
              <div class="mt-1">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getPlanClass(tenant.plan)"
                >
                  {{ $t(`tenants.plans.${tenant.plan}`) }}
                </span>
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.status') }}</label>
              <div class="mt-1">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getStatusClass(tenant.status)"
                >
                  {{ $t(`tenants.status.${tenant.status}`) }}
                </span>
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.created') }}</label>
              <div class="mt-1 text-sm text-gray-900">{{ formatDate(tenant.createdAt) }}</div>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.overview.lastUpdated') }}</label>
              <div class="mt-1 text-sm text-gray-900">{{ formatDate(tenant.updatedAt) }}</div>
            </div>
          </div>
        </div>

          <!-- Feature Limits moved here -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.overview.featureLimits') }}</h3>
            <div class="space-y-4">
              <div>
                <div class="flex justify-between text-sm">
                  <span class="font-medium text-gray-700">{{ $t('tenants.detail.overview.usersLabel') }}</span>
                  <span class="text-gray-900">{{ tenant.stats.userCount }} / {{ tenant.settings.features.maxUsers }}</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="bg-blue-600 h-2 rounded-full"
                    :style="{ width: `${Math.min((tenant.stats.userCount / tenant.settings.features.maxUsers) * 100, 100)}%` }"
                  ></div>
                </div>
              </div>

              <div>
                <div class="flex justify-between text-sm">
                  <span class="font-medium text-gray-700">{{ $t('tenants.detail.overview.propertiesLabel') }}</span>
                  <span class="text-gray-900">{{ tenant.stats.propertyCount }} / {{ tenant.settings.features.maxProperties }}</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="bg-green-600 h-2 rounded-full"
                    :style="{ width: `${Math.min((tenant.stats.propertyCount / tenant.settings.features.maxProperties) * 100, 100)}%` }"
                  ></div>
                </div>
              </div>

              <div>
                <div class="flex justify-between text-sm">
                  <span class="font-medium text-gray-700">{{ $t('tenants.detail.overview.storageLabel') }}</span>
                  <span class="text-gray-900">{{ formatStorage(tenant.stats.storageUsed) }} / {{ formatStorage(tenant.stats.storageLimit) }}</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="bg-yellow-600 h-2 rounded-full"
                    :style="{ width: `${Math.min((tenant.stats.storageUsed / tenant.stats.storageLimit) * 100, 100)}%` }"
                  ></div>
                </div>
              </div>

              <div class="border-t pt-4">
                <h4 class="text-sm font-medium text-gray-700 mb-2">{{ $t('tenants.detail.overview.enabledModules') }}</h4>
                <div class="space-y-2">
                  <div class="flex items-center">
                    <CheckCircleIcon
                      v-if="tenant.settings.features.analyticsEnabled"
                      class="h-4 w-4 text-green-500 mr-2"
                    />
                    <XCircleIcon
                      v-else
                      class="h-4 w-4 text-gray-400 mr-2"
                    />
                    <span class="text-sm text-gray-900">{{ $t('tenants.detail.overview.modules.analytics') }}</span>
                  </div>
                  <div class="flex items-center">
                    <CheckCircleIcon
                      v-if="tenant.settings.features.maintenanceModule"
                      class="h-4 w-4 text-green-500 mr-2"
                    />
                    <XCircleIcon
                      v-else
                      class="h-4 w-4 text-gray-400 mr-2"
                    />
                    <span class="text-sm text-gray-900">{{ $t('tenants.detail.overview.modules.maintenance') }}</span>
                  </div>
                  <div class="flex items-center">
                    <CheckCircleIcon
                      v-if="tenant.settings.features.financialModule"
                      class="h-4 w-4 text-green-500 mr-2"
                    />
                    <XCircleIcon
                      v-else
                      class="h-4 w-4 text-gray-400 mr-2"
                    />
                    <span class="text-sm text-gray-900">{{ $t('tenants.detail.overview.modules.financial') }}</span>
                  </div>
                  <div class="flex items-center">
                    <CheckCircleIcon
                      v-if="tenant.settings.features.reportsModule"
                      class="h-4 w-4 text-green-500 mr-2"
                    />
                    <XCircleIcon
                      v-else
                      class="h-4 w-4 text-gray-400 mr-2"
                    />
                    <span class="text-sm text-gray-900">{{ $t('tenants.detail.overview.modules.reports') }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab Content: Health & Analytics -->
      <div v-else-if="activeTab === 'health'" class="space-y-6">
        <!-- Health Metrics -->
        <DetailedHealthMetricsCard
          :health-score="healthScore"
          :loading="healthLoading"
          :tenant-name="tenant.name"
          @dimension-clicked="handleDimensionClick"
        />

        <!-- Health Trend Chart -->
        <HealthTrendChart
          :trend-data="healthTrends"
          :period="healthPeriod"
          :loading="healthTrendsLoading"
          @period-changed="handlePeriodChange"
        />

        <!-- Usage Analytics -->
        <TenantUsageAnalytics
          :tenant-id="tenant.id"
          :period="healthPeriod"
        />

        <!-- Health Prediction Panel -->
        <HealthPredictionPanel
          :prediction="healthPrediction"
          :trend-strength="healthScore?.trend_strength"
          :current-score="healthScore?.overall_score"
          :loading="healthPredictionLoading"
        />
      </div>

      <!-- Tab Content: Settings -->
      <div v-else-if="activeTab === 'settings'" class="space-y-6">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <!-- Security Settings -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.settingsTab.securitySettings') }}</h3>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.sessionTimeout') }}</label>
                <div class="mt-1 text-sm text-gray-900">{{ tenant.settings.security.sessionTimeout }} {{ $t('tenants.detail.settingsTab.seconds') }}</div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.twoFactorAuth') }}</label>
                <div class="mt-1">
                  <span class="text-sm text-gray-900">
                    {{ tenant.settings.security.twoFactorRequired ? $t('tenants.detail.settingsTab.required') : $t('tenants.detail.settingsTab.optional') }}
                  </span>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.passwordPolicy') }}</label>
                <div class="mt-1 text-sm text-gray-500">
                  <ul class="list-disc list-inside space-y-1">
                    <li>{{ $t('tenants.detail.settingsTab.minCharacters', { count: tenant.settings.security.passwordPolicy.minLength }) }}</li>
                    <li v-if="tenant.settings.security.passwordPolicy.requireUppercase">{{ $t('tenants.detail.settingsTab.uppercaseRequired') }}</li>
                    <li v-if="tenant.settings.security.passwordPolicy.requireLowercase">{{ $t('tenants.detail.settingsTab.lowercaseRequired') }}</li>
                    <li v-if="tenant.settings.security.passwordPolicy.requireNumbers">{{ $t('tenants.detail.settingsTab.numbersRequired') }}</li>
                    <li v-if="tenant.settings.security.passwordPolicy.requireSpecialChars">{{ $t('tenants.detail.settingsTab.specialCharsRequired') }}</li>
                  </ul>
                </div>
              </div>
              <div v-if="tenant.settings.security.ipWhitelist && tenant.settings.security.ipWhitelist.length > 0">
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.ipWhitelist') }}</label>
                <div class="mt-1">
                  <div
                    v-for="ip in tenant.settings.security.ipWhitelist"
                    :key="ip"
                    class="inline-block bg-gray-100 rounded px-2 py-1 text-xs font-mono text-gray-700 mr-2 mb-1"
                  >
                    {{ ip }}
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Branding -->
          <div class="bg-white rounded-lg shadow p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.settingsTab.branding') }}</h3>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.primaryColor') }}</label>
                <div class="mt-1 flex items-center">
                  <div
                    class="w-8 h-8 rounded border border-gray-300 mr-3"
                    :style="{ backgroundColor: tenant.settings.branding.primaryColor }"
                  ></div>
                  <span class="text-sm font-mono text-gray-900">{{ tenant.settings.branding.primaryColor }}</span>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.secondaryColor') }}</label>
                <div class="mt-1 flex items-center">
                  <div
                    class="w-8 h-8 rounded border border-gray-300 mr-3"
                    :style="{ backgroundColor: tenant.settings.branding.secondaryColor }"
                  ></div>
                  <span class="text-sm font-mono text-gray-900">{{ tenant.settings.branding.secondaryColor }}</span>
                </div>
              </div>
              <div v-if="tenant.settings.branding.logo">
                <label class="block text-sm font-medium text-gray-700">{{ $t('tenants.detail.settingsTab.logo') }}</label>
                <div class="mt-1">
                  <img :src="tenant.settings.branding.logo" :alt="$t('tenants.detail.settingsTab.logo')" class="h-12 w-auto" />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab Content: Users -->
      <div v-else-if="activeTab === 'users'" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.usersTab.title') }}</h3>
        <p class="text-gray-500">{{ $t('tenants.detail.usersTab.comingSoon') }}</p>
      </div>

      <!-- Tab Content: Activity Log -->
      <div v-else-if="activeTab === 'activity'" class="bg-white rounded-lg shadow p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ $t('tenants.detail.activityTab.title') }}</h3>
        <p class="text-gray-500">{{ $t('tenants.detail.activityTab.comingSoon') }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  PencilIcon,
  ArrowRightOnRectangleIcon,
  UsersIcon,
  BuildingOfficeIcon,
  GlobeAltIcon,
  CircleStackIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { TenantService } from '@/features/tenants/services/tenantService'
import type { Tenant } from '@/features/tenants/types/tenant'
import { healthApi } from '@/services/healthApi'
import type {
  HealthScore,
  HealthTrendDataPoint,
  HealthTrendAnalysis
} from '@/services/healthApi'
import DetailedHealthMetricsCard from '@/components/health/DetailedHealthMetricsCard.vue'
import HealthTrendChart from '@/components/health/HealthTrendChart.vue'
import HealthPredictionPanel from '@/components/health/HealthPredictionPanel.vue'
import TenantUsageAnalytics from '@/components/tenant/TenantUsageAnalytics.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

// Tab configuration
const tabs = computed(() => [
  { id: 'overview', label: t('tenants.detail.tabs.overview') },
  { id: 'health', label: t('tenants.detail.tabs.health') },
  { id: 'settings', label: t('tenants.detail.tabs.settings') },
  { id: 'users', label: t('tenants.detail.tabs.users') },
  { id: 'activity', label: t('tenants.detail.tabs.activity') }
])

// Data
const tenant = ref<Tenant | null>(null)
const loading = ref(true)
const activeTab = ref('overview')

// Health data
const healthScore = ref<HealthScore | null>(null)
const healthLoading = ref(false)
const healthTrends = ref<HealthTrendDataPoint[]>([])
const healthTrendsLoading = ref(false)
const healthPrediction = ref<HealthTrendAnalysis | null>(null)
const healthPredictionLoading = ref(false)
const healthPeriod = ref('30d')

// Methods
const loadTenant = async () => {
  loading.value = true
  try {
    const tenantId = route.params.id as string
    tenant.value = await TenantService.getTenant(tenantId)

    // Load health data in parallel
    loadHealthData(tenantId)
  } catch (error) {
    console.error('Failed to load tenant:', error)
  } finally {
    loading.value = false
  }
}

const loadHealthData = async (tenantId: string) => {
  try {
    // Load health score
    healthLoading.value = true
    const healthResponse = await healthApi.getTenantHealthScore(tenantId)
    healthScore.value = healthResponse.score

    // Load health trends
    healthTrendsLoading.value = true
    const trendsResponse = await healthApi.getHealthTrends(tenantId, healthPeriod.value)
    healthTrends.value = trendsResponse.data_points
    healthPrediction.value = trendsResponse.analysis
  } catch (error) {
    console.error('Failed to load health data:', error)
  } finally {
    healthLoading.value = false
    healthTrendsLoading.value = false
    healthPredictionLoading.value = false
  }
}

const handlePeriodChange = async (period: string) => {
  healthPeriod.value = period
  if (tenant.value) {
    healthTrendsLoading.value = true
    try {
      const trendsResponse = await healthApi.getHealthTrends(tenant.value.id, period)
      healthTrends.value = trendsResponse.data_points
      healthPrediction.value = trendsResponse.analysis
    } catch (error) {
      console.error('Failed to load health trends:', error)
    } finally {
      healthTrendsLoading.value = false
    }
  }
}

const handleDimensionClick = (dimension: string) => {
  console.log('Dimension clicked:', dimension)
  // Could navigate to detailed dimension view or open a modal
}

const switchToTenant = async () => {
  if (!tenant.value) return
  
  try {
    await TenantService.switchTenant(tenant.value.id)
    router.push({ name: 'dashboard' })
  } catch (error) {
    console.error('Failed to switch tenant:', error)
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

const getHealthStatusClass = (score: number) => {
  if (score >= 75) return 'bg-green-100 text-green-800'
  if (score >= 50) return 'bg-yellow-100 text-yellow-800'
  return 'bg-red-100 text-red-800'
}

const formatDate = (dateString: string) => {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const formatStorage = (gb: number) => {
  return `${gb} ${t('tenants.detail.overview.storageUnit')}`
}

// Lifecycle
onMounted(() => {
  loadTenant()
})
</script>