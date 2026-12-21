<template>
  <div
    class="card p-4 hover:shadow-md transition-all cursor-pointer"
    :class="{ 'ring-2 ring-orange-200': isExpiringSoon }"
    @click="handleClick"
    @keydown.enter="handleClick"
    tabindex="0"
    role="button"
    :aria-label="t('leases.viewLease')"
  >
    <!-- Header: Property & Status -->
    <div class="flex items-start justify-between mb-3">
      <div class="flex-1 min-w-0">
        <h3 class="text-sm font-semibold text-gray-900 truncate">
          {{ lease.propertyName || t('leases.unknownProperty') }}
        </h3>
        <p v-if="lease.unitNumber" class="text-xs text-gray-500">
          {{ t('leases.unitLabel', { unit: lease.unitNumber }) }}
        </p>
      </div>
      <LeaseStatusBadge :status="lease.status" :show-icon="false" />
    </div>

    <!-- Renter Info -->
    <div class="flex items-center gap-2 mb-3">
      <UserIcon class="h-4 w-4 text-gray-400" />
      <span class="text-sm text-gray-600 truncate">
        {{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('leases.unknownRenter') }}
      </span>
    </div>

    <!-- Lease Details -->
    <div class="grid grid-cols-2 gap-3 mb-3">
      <div>
        <p class="text-xs text-gray-500">{{ t('leases.startDate') }}</p>
        <p class="text-sm font-medium text-gray-900">{{ formatDate(lease.startDate) }}</p>
      </div>
      <div>
        <p class="text-xs text-gray-500">{{ t('leases.endDate') }}</p>
        <p class="text-sm font-medium" :class="endDateClass">{{ formatDate(lease.endDate) }}</p>
      </div>
    </div>

    <!-- Rent & Days Remaining -->
    <div class="flex items-center justify-between pt-3 border-t border-gray-100">
      <div>
        <p class="text-xs text-gray-500">{{ t('leases.monthlyRent') }}</p>
        <p class="text-sm font-semibold text-gray-900">{{ formatCurrency(lease.rentAmount) }}</p>
      </div>
      <div v-if="daysRemaining !== null" class="text-right">
        <p
          class="text-sm font-medium"
          :class="daysRemainingClass"
        >
          <template v-if="daysRemaining > 0">
            {{ t('leases.daysRemaining') }}: {{ daysRemaining }}
          </template>
          <template v-else-if="daysRemaining === 0">
            {{ t('leases.dashboard.expiringWidget.expiresToday') }}
          </template>
          <template v-else>
            {{ t('leases.dashboard.expiringWidget.expired') }}
          </template>
        </p>
      </div>
    </div>

    <!-- Quick Actions -->
    <div v-if="showActions" class="flex items-center gap-2 mt-3 pt-3 border-t border-gray-100">
      <button
        @click.stop="emit('view', lease)"
        class="btn-sm btn-outline flex-1"
        :aria-label="t('leases.actions.view')"
      >
        <EyeIcon class="h-4 w-4 mr-1" />
        {{ t('leases.actions.view') }}
      </button>
      <button
        v-if="canRenew"
        @click.stop="emit('renew', lease)"
        class="btn-sm bg-green-50 text-green-700 hover:bg-green-100 flex-1"
        :aria-label="t('leases.actions.renew')"
      >
        <ArrowPathIcon class="h-4 w-4 mr-1" />
        {{ t('leases.actions.renew') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { UserIcon, EyeIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import LeaseStatusBadge from './LeaseStatusBadge.vue'
import type { Lease } from '@/types/lease'

const props = withDefaults(defineProps<{
  lease: Lease
  showActions?: boolean
}>(), {
  showActions: true
})

const emit = defineEmits<{
  click: [lease: Lease]
  view: [lease: Lease]
  renew: [lease: Lease]
}>()

const { t, locale } = useI18n()

// Calculate days remaining
const daysRemaining = computed(() => {
  if (!props.lease.endDate) return null
  const endDate = new Date(props.lease.endDate)
  const now = new Date()
  return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
})

// Check if expiring soon
const isExpiringSoon = computed(() => {
  return daysRemaining.value !== null && daysRemaining.value > 0 && daysRemaining.value <= 30
})

// Can renew if active or expiring soon
const canRenew = computed(() => {
  return ['active', 'expiring_soon'].includes(props.lease.status)
})

// End date styling based on expiry
const endDateClass = computed(() => {
  if (daysRemaining.value === null) return 'text-gray-900'
  if (daysRemaining.value <= 0) return 'text-red-600'
  if (daysRemaining.value <= 7) return 'text-red-600'
  if (daysRemaining.value <= 30) return 'text-orange-600'
  return 'text-gray-900'
})

// Days remaining styling
const daysRemainingClass = computed(() => {
  if (daysRemaining.value === null) return 'text-gray-500'
  if (daysRemaining.value <= 0) return 'text-red-600'
  if (daysRemaining.value <= 7) return 'text-red-600'
  if (daysRemaining.value <= 30) return 'text-orange-600'
  return 'text-green-600'
})

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

// Format currency
function formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Handle card click
function handleClick() {
  emit('click', props.lease)
}
</script>
