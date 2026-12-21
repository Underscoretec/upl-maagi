<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-green-100 rounded-lg">
          <ArrowPathIcon class="h-6 w-6 text-green-600" />
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('leases.dashboard.renewals.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('leases.dashboard.renewals.subtitle', { days: daysBack }) }}
          </p>
        </div>
      </div>
      <button
        @click="navigateToLeaseList({ status: ['renewed'] })"
        class="btn-outline text-sm flex items-center gap-2"
        :aria-label="t('leases.actions.viewAllRenewals')"
      >
        {{ t('leases.actions.viewAllRenewals') }}
        <ArrowRightIcon class="h-4 w-4" />
      </button>
    </div>

    <div class="p-6">
      <!-- Loading State -->
      <div v-if="isLoading" class="space-y-4">
        <div v-for="i in 3" :key="i" class="animate-pulse flex items-center gap-4">
          <div class="bg-gray-200 h-10 w-10 rounded-full"></div>
          <div class="flex-1">
            <div class="bg-gray-200 h-4 w-3/4 rounded mb-2"></div>
            <div class="bg-gray-200 h-3 w-1/2 rounded"></div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="recentRenewals.length === 0" class="text-center py-8">
        <DocumentTextIcon class="h-12 w-12 text-gray-300 mx-auto mb-3" />
        <p class="text-gray-600 font-medium">{{ t('leases.dashboard.renewals.noRenewals') }}</p>
        <p class="text-sm text-gray-500 mt-1">{{ t('leases.dashboard.renewals.noRenewalsHint') }}</p>
      </div>

      <!-- Renewals List -->
      <div v-else class="space-y-3">
        <div
          v-for="lease in displayedRenewals"
          :key="lease.id"
          class="flex items-center gap-4 p-3 rounded-lg border border-gray-200 hover:border-green-200 hover:bg-green-50 transition-all cursor-pointer"
          @click="navigateToLease(lease.id)"
          @keydown.enter="navigateToLease(lease.id)"
          tabindex="0"
          role="button"
          :aria-label="t('leases.navigation.viewLease')"
        >
          <!-- Success Icon -->
          <div class="flex-shrink-0 w-10 h-10 rounded-full bg-green-100 flex items-center justify-center">
            <CheckCircleIcon class="h-5 w-5 text-green-600" />
          </div>

          <!-- Lease Info -->
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2">
              <p class="font-medium text-gray-900 truncate">
                {{ lease.propertyName || t('leases.unknownProperty') }}
              </p>
              <span
                v-if="lease.unitNumber"
                class="text-xs bg-gray-100 text-gray-600 px-2 py-0.5 rounded"
              >
                {{ t('leases.unitLabel', { unit: lease.unitNumber }) }}
              </span>
            </div>
            <p class="text-sm text-gray-500 truncate">
              {{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('leases.unknownRenter') }}
            </p>
          </div>

          <!-- Renewal Date -->
          <div class="flex-shrink-0 text-right">
            <p class="text-sm font-medium text-green-600">
              {{ t('leases.dashboard.renewals.renewed') }}
            </p>
            <p class="text-xs text-gray-500">
              {{ formatRelativeDate(lease.updatedAt || lease.createdAt) }}
            </p>
          </div>

          <!-- View Button -->
          <div class="flex-shrink-0">
            <button
              @click.stop="navigateToLease(lease.id)"
              class="btn-sm btn-outline"
              :aria-label="t('leases.actions.view')"
            >
              <EyeIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <!-- Show More Link -->
        <div v-if="recentRenewals.length > displayLimit" class="pt-3 text-center">
          <button
            @click="navigateToLeaseList({ status: ['renewed'] })"
            class="text-sm text-primary-600 hover:text-primary-700 font-medium"
          >
            {{ t('leases.dashboard.renewals.showMore', { count: recentRenewals.length - displayLimit }) }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowPathIcon,
  ArrowRightIcon,
  DocumentTextIcon,
  CheckCircleIcon,
  EyeIcon
} from '@heroicons/vue/24/outline'
import { useLease } from '@/features/leases/composables/useLease'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import type { Lease } from '@/types/lease'

const props = withDefaults(defineProps<{
  daysBack?: number
  displayLimit?: number
}>(), {
  daysBack: 30,
  displayLimit: 5
})

const { t } = useI18n()
const { leases, isLoading, fetchLeases } = useLease()
const { navigateToLeaseList, navigateToLease } = useLeaseNavigation()

// Computed: Filter to renewed leases
const recentRenewals = computed(() => {
  const cutoffDate = new Date()
  cutoffDate.setDate(cutoffDate.getDate() - props.daysBack)

  return leases.value.filter(lease => {
    if (lease.status !== 'renewed') return false
    const updateDate = new Date(lease.updatedAt || lease.createdAt)
    return updateDate >= cutoffDate
  })
})

// Limit displayed renewals
const displayedRenewals = computed(() => {
  return recentRenewals.value.slice(0, props.displayLimit)
})

// Format relative date (e.g., "2 days ago")
function formatRelativeDate(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffDays === 0) {
    return t('common.today')
  } else if (diffDays === 1) {
    return t('common.yesterday')
  } else if (diffDays < 7) {
    return t('common.daysAgo', { count: diffDays })
  } else if (diffDays < 30) {
    const weeks = Math.floor(diffDays / 7)
    return t('common.weeksAgo', { count: weeks })
  } else {
    return formatCalendarDate(date, { format: { month: 'short', day: 'numeric' } })
  }
}

// Load leases on mount (filter to renewed status)
onMounted(async () => {
  try {
    await fetchLeases({ status: ['renewed'] })
  } catch {
    // Error handled by composable
  }
})
</script>
