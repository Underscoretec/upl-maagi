<template>
  <div class="card p-6">
    <div class="flex items-center justify-between mb-6">
      <h3 class="text-lg font-medium text-gray-900">{{ t('leases.renter.title') }}</h3>
      <button
        v-if="!isLoading && leases.length === 0"
        @click="handleCreateLease"
        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
      >
        {{ t('leases.actions.create') }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="animate-pulse space-y-4">
      <div class="flex items-center gap-4">
        <div class="bg-gray-200 h-16 w-16 rounded-lg"></div>
        <div class="flex-1">
          <div class="bg-gray-200 h-4 w-3/4 rounded mb-2"></div>
          <div class="bg-gray-200 h-3 w-1/2 rounded"></div>
        </div>
      </div>
    </div>

    <!-- No Leases -->
    <div v-else-if="leases.length === 0" class="text-center py-6">
      <DocumentTextIcon class="h-12 w-12 text-gray-300 mx-auto mb-3" />
      <p class="text-gray-600 font-medium">{{ t('leases.renter.noLeases') }}</p>
      <p class="text-sm text-gray-500 mt-1">{{ t('leases.renter.noLeasesHint') }}</p>
    </div>

    <!-- Leases List -->
    <div v-else class="space-y-4">
      <div
        v-for="lease in leases"
        :key="lease.id"
        class="border rounded-lg p-4 hover:border-primary-300 hover:bg-primary-50 transition-all cursor-pointer"
        :class="getLeaseCardClass(lease)"
        @click="navigateToLease(lease.id)"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1">
            <!-- Property Info -->
            <div class="flex items-center gap-2 mb-2">
              <BuildingOfficeIcon class="h-5 w-5 text-gray-400" />
              <span class="font-medium text-gray-900">
                {{ lease.propertyName || t('leases.unknownProperty') }}
              </span>
              <span
                v-if="lease.unitNumber"
                class="text-xs bg-gray-100 text-gray-600 px-2 py-0.5 rounded"
              >
                {{ t('leases.unitLabel', { unit: lease.unitNumber }) }}
              </span>
            </div>

            <!-- Lease Period -->
            <div class="flex items-center gap-2 text-sm text-gray-600 mb-2">
              <CalendarIcon class="h-4 w-4" />
              <span>{{ formatDate(lease.startDate) }} - {{ formatDate(lease.endDate) }}</span>
            </div>

            <!-- Rent Amount -->
            <div class="flex items-center gap-2 text-sm">
              <CurrencyDollarIcon class="h-4 w-4 text-green-500" />
              <span class="font-medium text-green-600">{{ formatCurrency(lease.rentAmount) }}</span>
              <span class="text-gray-500">{{ t('leases.perMonth') }}</span>
            </div>
          </div>

          <!-- Status & Days Remaining -->
          <div class="text-right">
            <span
              class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
              :class="getStatusClass(lease.status)"
            >
              {{ t(`leases.status.${lease.status}`) }}
            </span>

            <div v-if="lease.status === 'active'" class="mt-2">
              <p class="text-2xl font-bold" :class="getDaysRemainingColor(lease)">
                {{ getDaysRemaining(lease) }}
              </p>
              <p class="text-xs text-gray-500">{{ t('leases.daysRemaining') }}</p>
            </div>
          </div>
        </div>

        <!-- Expiring Soon Warning -->
        <div
          v-if="isExpiringSoon(lease)"
          class="mt-3 p-2 bg-orange-50 border border-orange-200 rounded-md flex items-center justify-between"
        >
          <div class="flex items-center gap-2">
            <ExclamationTriangleIcon class="h-5 w-5 text-orange-500" />
            <span class="text-sm text-orange-700">{{ t('leases.renter.expiringSoonWarning') }}</span>
          </div>
          <button
            @click.stop="handleRenew(lease)"
            class="text-sm font-medium text-orange-700 hover:text-orange-800"
          >
            {{ t('leases.actions.renew') }}
          </button>
        </div>
      </div>

      <!-- View All Link -->
      <div v-if="leases.length > 0" class="pt-3 text-center">
        <button
          @click="navigateToAllLeases"
          class="text-sm text-primary-600 hover:text-primary-700 font-medium"
        >
          {{ t('leases.renter.viewAllLeases') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { useRouter } from 'vue-router'
import { formatCalendarDate } from '@/utils/date'
import {
  DocumentTextIcon,
  BuildingOfficeIcon,
  CalendarIcon,
  CurrencyDollarIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { leaseApi } from '@/services/leaseApi'
import type { Lease, LeaseStatus } from '@/types/lease'

const props = defineProps<{
  renterId: string
}>()

const { t } = useI18n()
const router = useRouter()

// State
const leases = ref<Lease[]>([])
const isLoading = ref(true)

// Methods
async function loadLeases() {
  isLoading.value = true
  try {
    const response = await leaseApi.getLeases({ renterId: props.renterId })
    leases.value = response.leases
  } catch (error) {
    console.error('Failed to load leases for renter:', error)
    leases.value = []
  } finally {
    isLoading.value = false
  }
}

function isExpiringSoon(lease: Lease): boolean {
  if (lease.status !== 'active') return false
  const daysRemaining = getDaysRemaining(lease)
  return daysRemaining <= 30 && daysRemaining > 0
}

function getDaysRemaining(lease: Lease): number {
  const endDate = new Date(lease.endDate)
  const now = new Date()
  return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
}

function getDaysRemainingColor(lease: Lease): string {
  const days = getDaysRemaining(lease)
  if (days <= 7) return 'text-red-600'
  if (days <= 14) return 'text-orange-600'
  if (days <= 30) return 'text-yellow-600'
  return 'text-gray-900'
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function getStatusClass(status: LeaseStatus): string {
  const classes: Record<LeaseStatus, string> = {
    draft: 'bg-gray-100 text-gray-800',
    pending: 'bg-yellow-100 text-yellow-800',
    pending_approval: 'bg-yellow-100 text-yellow-800',
    active: 'bg-green-100 text-green-800',
    expiring_soon: 'bg-orange-100 text-orange-800',
    expired: 'bg-red-100 text-red-800',
    terminated: 'bg-red-100 text-red-800',
    renewed: 'bg-blue-100 text-blue-800',
    cancelled: 'bg-gray-100 text-gray-600'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function getLeaseCardClass(lease: Lease): string {
  if (lease.status === 'active') {
    if (isExpiringSoon(lease)) {
      return 'border-orange-200 bg-orange-50'
    }
    return 'border-green-200'
  }
  if (lease.status === 'expired' || lease.status === 'terminated') {
    return 'border-red-200 bg-red-50'
  }
  return 'border-gray-200'
}

function navigateToLease(leaseId: string) {
  router.push({ name: 'leases-detail', params: { id: leaseId } })
}

function navigateToAllLeases() {
  router.push({ name: 'leases', query: { renterId: props.renterId } })
}

function handleCreateLease() {
  router.push({ name: 'leases-create', query: { renterId: props.renterId } })
}

function handleRenew(lease: Lease) {
  router.push({
    name: 'leases-detail',
    params: { id: lease.id },
    query: { action: 'renew' }
  })
}

// Watch for renter changes
watch(() => props.renterId, () => {
  loadLeases()
})

// Load on mount
onMounted(() => {
  loadLeases()
})
</script>
