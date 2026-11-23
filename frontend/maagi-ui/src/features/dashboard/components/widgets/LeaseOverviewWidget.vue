<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-primary-100 rounded-lg">
          <DocumentTextIcon class="h-6 w-6 text-primary-600" />
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('leases.dashboard.overview.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('leases.dashboard.overview.subtitle') }}
          </p>
        </div>
      </div>
      <button
        @click="navigateToLeaseList()"
        class="btn-outline text-sm flex items-center gap-2"
        :aria-label="t('leases.actions.viewAll')"
      >
        {{ t('leases.actions.viewAll') }}
        <ArrowRightIcon class="h-4 w-4" />
      </button>
    </div>

    <div class="p-6">
      <!-- Loading State -->
      <div v-if="props.isLoading" class="animate-pulse">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div v-for="i in 4" :key="i" class="bg-gray-200 h-20 rounded-lg"></div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="props.error" class="text-center py-6">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-3" />
        <p class="text-gray-600">{{ t('leases.errors.statsFailed') }}</p>
        <button @click="handleRetry" class="btn-outline mt-4">
          {{ t('common.retry') }}
        </button>
      </div>

      <!-- Stats Display -->
      <div v-else>
        <!-- Main Stats Row -->
        <div class="grid grid-cols-3 md:grid-cols-6 gap-3 mb-6">
          <!-- Total Leases (all including historical) -->
          <div class="bg-gray-50 rounded-lg p-4 text-center">
            <p class="text-3xl font-bold text-gray-900">{{ statsSummary.totalLeases }}</p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.allLeases') }}</p>
          </div>

          <!-- Active Leases -->
          <div class="bg-green-50 rounded-lg p-4 text-center">
            <p class="text-3xl font-bold text-green-600">{{ statsSummary.activeLeases }}</p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.activeLeases') }}</p>
          </div>

          <!-- Expiring Soon -->
          <div
            class="rounded-lg p-4 text-center cursor-pointer transition-all hover:shadow-md"
            :class="statsSummary.expiringLeases > 0 ? 'bg-orange-50 ring-2 ring-orange-200' : 'bg-gray-50'"
            @click="navigateToLeaseList({ preset: 'expiring-soon' })"
            role="button"
            :aria-label="t('leases.navigation.viewExpiring')"
          >
            <p
              class="text-3xl font-bold"
              :class="statsSummary.expiringLeases > 0 ? 'text-orange-600' : 'text-gray-600'"
            >
              {{ statsSummary.expiringLeases }}
            </p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.expiringSoon') }}</p>
          </div>

          <!-- Expired Leases -->
          <div
            class="bg-red-50 rounded-lg p-4 text-center cursor-pointer transition-all hover:shadow-md"
            @click="navigateToLeaseList({ status: ['expired'] })"
            role="button"
            :aria-label="t('leases.navigation.viewExpired')"
          >
            <p class="text-3xl font-bold text-red-600">{{ statsSummary.expiredLeases }}</p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.expiredLeases') }}</p>
          </div>

          <!-- Terminated Leases -->
          <div
            class="bg-gray-100 rounded-lg p-4 text-center cursor-pointer transition-all hover:shadow-md"
            @click="navigateToLeaseList({ status: ['terminated'] })"
            role="button"
            :aria-label="t('leases.navigation.viewTerminated')"
          >
            <p class="text-3xl font-bold text-gray-600">{{ statsSummary.terminatedLeases }}</p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.terminatedLeases') }}</p>
          </div>

          <!-- Draft Leases -->
          <div
            class="bg-yellow-50 rounded-lg p-4 text-center cursor-pointer transition-all hover:shadow-md"
            @click="navigateToLeaseList({ status: ['draft'] })"
            role="button"
            :aria-label="t('leases.navigation.viewDrafts')"
          >
            <p class="text-3xl font-bold text-yellow-600">{{ statsSummary.draftLeases }}</p>
            <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.draftLeases') }}</p>
          </div>
        </div>

        <!-- Secondary Stats Row -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4 pt-4 border-t border-gray-200">
          <!-- Monthly Revenue -->
          <div class="flex items-center gap-3">
            <div class="p-2 bg-green-100 rounded-lg">
              <CurrencyDollarIcon class="h-5 w-5 text-green-600" />
            </div>
            <div>
              <p class="text-lg font-semibold text-gray-900">
                {{ formatCurrency(statsSummary.totalMonthlyRent) }}
              </p>
              <p class="text-xs text-gray-500">{{ t('leases.dashboard.overview.monthlyRent') }}</p>
            </div>
          </div>

          <!-- Occupancy Rate -->
          <div class="flex items-center gap-3">
            <div class="p-2 bg-blue-100 rounded-lg">
              <ChartPieIcon class="h-5 w-5 text-blue-600" />
            </div>
            <div>
              <p class="text-lg font-semibold text-gray-900">
                {{ Math.round(statsSummary.occupancyRate * 10) / 10 }}%
              </p>
              <p class="text-xs text-gray-500">{{ t('leases.dashboard.overview.occupancyRate') }}</p>
            </div>
          </div>

          <!-- Renewal Rate -->
          <div class="flex items-center gap-3">
            <div class="p-2 bg-purple-100 rounded-lg">
              <ArrowPathIcon class="h-5 w-5 text-purple-600" />
            </div>
            <div>
              <p class="text-lg font-semibold text-gray-900">
                {{ statsSummary.renewalRate }}%
              </p>
              <p class="text-xs text-gray-500">{{ t('leases.dashboard.overview.renewalRate') }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import {
  DocumentTextIcon,
  ArrowRightIcon,
  ExclamationTriangleIcon,
  CurrencyDollarIcon,
  ChartPieIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import type { LeaseStatsSummary } from '@/types/lease'

// Props - receive stats from parent for real-time updates
const props = withDefaults(defineProps<{
  stats?: LeaseStatsSummary
  isLoading?: boolean
  error?: string | null
}>(), {
  isLoading: false,
  error: null
})

const emit = defineEmits<{
  retry: []
}>()

const { t } = useI18n()
const { navigateToLeaseList } = useLeaseNavigation()

// Use provided stats or default values
const statsSummary = computed(() => props.stats || {
  totalLeases: 0,
  activeLeases: 0,
  draftLeases: 0,
  expiringLeases: 0,
  expiredLeases: 0,
  terminatedLeases: 0,
  totalMonthlyRent: 0,
  averageRent: 0,
  currency: getDefaultCurrency(),
  occupancyRate: 0,
  renewalRate: 0,
  leasesCreatedThisMonth: 0,
  leasesRenewedThisMonth: 0,
  leasesTerminatedThisMonth: 0
})

// Format currency for display
function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Retry loading
function handleRetry() {
  emit('retry')
}
</script>
