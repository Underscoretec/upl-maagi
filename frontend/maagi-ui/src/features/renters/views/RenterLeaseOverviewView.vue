<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.lifecycle.leaseOverview') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.lifecycle.leaseOverviewDescription') }}
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
      <p class="text-gray-500 mt-2">{{ $t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="loadError" class="card p-6 text-sm text-red-700" data-testid="lease-overview-error">
      {{ loadError }}
    </div>

    <!-- No Lease State -->
    <div v-else-if="leases.length === 0" class="card p-6">
      <div class="text-center py-12">
        <ClipboardDocumentCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renter.lifecycle.noActiveLease') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('renter.lifecycle.noActiveLeaseDescription') }}</p>
      </div>
    </div>

    <!-- Lease Overview Content -->
    <div v-else class="space-y-6">
      <div v-for="lease in leases" :key="lease.id" class="card" data-testid="lease-card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.lifecycle.leaseDetails') }}
              <span v-if="lease.leaseNumber" class="text-sm font-normal text-gray-500">({{ lease.leaseNumber }})</span>
            </h2>
            <span
              class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
              :class="getStatusBadgeClass(lease.status)"
            >
              {{ getStatusLabel(lease.status) }}
            </span>
          </div>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            <!-- Property / unit -->
            <div>
              <p class="text-sm font-medium text-gray-500">{{ $t('renter.lifecycle.property') }}</p>
              <p class="mt-1 text-base text-gray-900" data-testid="lease-property">{{ lease.propertyName }}</p>
              <p v-if="lease.propertyAddress" class="text-sm text-gray-500">{{ lease.propertyAddress }}</p>
              <p v-if="lease.unitNumber" class="text-sm text-gray-500">{{ $t('renter.lifecycle.unit') }} {{ lease.unitNumber }}</p>
            </div>

            <!-- Lease Period -->
            <div>
              <p class="text-sm font-medium text-gray-500">{{ $t('renter.lifecycle.leasePeriod') }}</p>
              <p class="mt-1 text-base text-gray-900">
                {{ formatDate(lease.startDate) }} - {{ formatDate(lease.endDate) }}
              </p>
              <p class="text-sm text-gray-500">{{ getDaysRemaining(lease) }}</p>
            </div>

            <!-- Monthly rent -->
            <div>
              <p class="text-sm font-medium text-gray-500">{{ $t('renter.lifecycle.monthlyRent') }}</p>
              <p class="mt-1 text-base text-gray-900" data-testid="lease-rent">{{ formatMoney(lease.monthlyRent, lease.currency) }}</p>
            </div>

            <!-- Payment Day -->
            <div v-if="lease.paymentDay">
              <p class="text-sm font-medium text-gray-500">{{ $t('renter.lifecycle.paymentDay') }}</p>
              <p class="mt-1 text-base text-gray-900">{{ $t('renter.lifecycle.paymentDayValue', { day: lease.paymentDay }) }}</p>
              <p class="text-sm text-gray-500">{{ $t('renter.lifecycle.nextDue') }}: {{ getNextPaymentDate(lease) }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex flex-wrap gap-4">
        <router-link
          :to="{ name: 'renter-invoices' }"
          class="btn btn-primary"
        >
          <CurrencyDollarIcon class="h-5 w-5 mr-2" />
          {{ $t('renter.lifecycle.makePayment') }}
        </router-link>
        <router-link
          :to="{ name: 'renter-maintenance-request' }"
          class="btn btn-secondary"
        >
          <WrenchScrewdriverIcon class="h-5 w-5 mr-2" />
          {{ $t('renter.lifecycle.requestMaintenance') }}
        </router-link>
        <router-link
          :to="{ name: 'renter-lease-agreement' }"
          class="btn btn-secondary"
        >
          <DocumentTextIcon class="h-5 w-5 mr-2" />
          {{ $t('renter.lifecycle.viewLeaseDocument') }}
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  ClipboardDocumentCheckIcon,
  CurrencyDollarIcon,
  WrenchScrewdriverIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import { formatMoney } from '@/utils/currency'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { loadMyLeaseOverviews, type RenterLeaseOverview } from '../composables/leaseOverview'

const { t } = useI18n()

// State
const isLoading = ref(true)
const leases = ref<RenterLeaseOverview[]>([])
const loadError = ref('')

// Methods
const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'long', day: 'numeric' } })
}

const getDaysRemaining = (lease: RenterLeaseOverview): string => {
  let diffDays = lease.daysUntilExpiry
  if (diffDays === null) {
    if (!lease.endDate) return ''
    diffDays = Math.ceil((new Date(lease.endDate).getTime() - Date.now()) / (1000 * 60 * 60 * 24))
  }

  if (diffDays < 0) return t('renter.lifecycle.leaseExpired')
  if (diffDays === 0) return t('renter.lifecycle.expirestoday')
  if (diffDays === 1) return t('renter.lifecycle.expiresTomorrow')
  if (diffDays <= 30) return t('renter.lifecycle.expiresSoon', { days: diffDays })

  return t('renter.lifecycle.daysRemaining', { days: diffDays })
}

const getNextPaymentDate = (lease: RenterLeaseOverview): string => {
  const today = new Date()
  let nextPayment = new Date(today.getFullYear(), today.getMonth(), lease.paymentDay)
  if (nextPayment <= today) {
    nextPayment = new Date(today.getFullYear(), today.getMonth() + 1, lease.paymentDay)
  }
  return formatCalendarDate(nextPayment, { format: { month: 'short', day: 'numeric' } })
}

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    expiring_soon: 'bg-yellow-100 text-yellow-800',
    expired: 'bg-red-100 text-red-800',
    terminated: 'bg-gray-100 text-gray-800',
    pending_approval: 'bg-blue-100 text-blue-800',
    draft: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getStatusLabel = (status: string): string => {
  const key = `leases.${status}`
  const label = t(key)
  return label === key ? status : label
}

// The renter portal lists the renter's own leases; the agency GET /leases is 403 for renters.
const fetchLeases = async () => {
  try {
    isLoading.value = true
    loadError.value = ''
    leases.value = await loadMyLeaseOverviews()
  } catch (error) {
    console.error('Failed to fetch leases:', error)
    loadError.value = apiErrorMessage(error, t, 'renter.lifecycle.loadFailed')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchLeases()
})
</script>

<style scoped>
.card {
  @apply bg-white rounded-lg shadow-sm border border-gray-200;
}

.btn {
  @apply inline-flex items-center justify-center px-4 py-2 text-sm font-medium rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500;
}

.btn-secondary {
  @apply bg-white text-gray-700 border border-gray-300 hover:bg-gray-50 focus:ring-blue-500;
}
</style>
