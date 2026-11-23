<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <!-- Header -->
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-blue-50 rounded-lg">
            <svg class="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.agencyInfo.title') }}</h3>
        </div>
        <span
          v-if="!isLoading && tenant"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
          :class="getStatusClass(tenant.status)">
          {{ getStatusLabel(tenant.status) }}
        </span>
      </div>

      <!-- Content -->
      <div class="space-y-3">
        <div v-if="isLoading" class="text-sm text-gray-600">{{ t('configuration.agencyInfo.loading') }}</div>
        <template v-else-if="tenant">
          <div>
            <p class="text-sm font-medium text-gray-900">{{ tenant.company_info?.legal_name || tenant.name }}</p>
            <p v-if="tenantLocation" class="text-sm text-gray-600">{{ tenantLocation }}</p>
            <p v-if="tenant.company_info?.email?.address" class="text-sm text-gray-600">{{ tenant.company_info.email.address }}</p>
          </div>

          <div class="pt-3 border-t border-gray-200">
            <p class="text-xs text-gray-500">{{ t('configuration.agencyInfo.lastUpdated') }}: {{ formatDate(tenant.updated_at) }}</p>
            <p v-if="tenant.subscription" class="text-xs text-gray-500 mt-1">
              {{ t('configuration.agencyInfo.plan') }}: {{ tenant.subscription.plan_name }} ({{ tenant.subscription.max_users }} {{ t('configuration.agencyInfo.users') }}, {{ tenant.subscription.max_properties }} {{ t('configuration.agencyInfo.properties') }})
            </p>
          </div>
        </template>
        <div v-else class="text-sm text-gray-600">{{ t('configuration.agencyInfo.unavailable') }}</div>
      </div>

      <!-- Actions -->
      <div class="mt-5 pt-5 border-t border-gray-200">
        <button
          @click="viewDetails"
          class="text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center gap-1"
        >
          {{ t('configuration.agencyInfo.viewDetails') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { tenantApi, type Tenant } from '@/services/tenantApi'
import { formatCalendarDate } from '@/utils/date'

const router = useRouter()
const { t } = useI18n()

// State
const isLoading = ref(true)
const tenant = ref<Tenant | null>(null)

// Computed
const tenantLocation = computed(() => {
  if (!tenant.value?.company_info?.address) return null

  const addr = tenant.value.company_info.address
  const parts = [addr.city, addr.state, addr.country].filter(Boolean)
  return parts.join(', ')
})

// Methods
function getStatusClass(status: string): string {
  const statusClasses: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    trial: 'bg-blue-100 text-blue-800',
    onboarding: 'bg-yellow-100 text-yellow-800',
    suspended: 'bg-red-100 text-red-800',
    inactive: 'bg-gray-100 text-gray-800'
  }
  return statusClasses[status] || 'bg-gray-100 text-gray-800'
}

function getStatusLabel(status: string): string {
  return t(`configuration.agencyInfo.status.${status}`, status)
}

function formatDate(dateString?: string): string {
  if (!dateString) return t('configuration.agencyInfo.never')

  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffDays === 0) return t('configuration.agencyInfo.today')
  if (diffDays === 1) return t('configuration.agencyInfo.yesterday')
  if (diffDays < 7) return t('configuration.agencyInfo.daysAgo', { count: diffDays })
  if (diffDays < 30) return t('configuration.agencyInfo.weeksAgo', { count: Math.floor(diffDays / 7) })

  return formatCalendarDate(date)
}

const viewDetails = () => {
  router.push({ name: 'agency-overview' })
}

// Fetch tenant on mount
onMounted(async () => {
  try {
    tenant.value = await tenantApi.getCurrentTenant()
  } catch (error) {
    console.error('Failed to load tenant:', error)
    tenant.value = null
  } finally {
    isLoading.value = false
  }
})
</script>
