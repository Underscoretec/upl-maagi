<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-orange-100 rounded-lg relative">
          <ClockIcon class="h-6 w-6 text-orange-600" />
          <span
            v-if="expiringLeases.length > 0"
            class="absolute -top-1 -right-1 bg-orange-500 text-white text-xs rounded-full h-5 w-5 flex items-center justify-center"
          >
            {{ Math.min(expiringLeases.length, 9) }}{{ expiringLeases.length > 9 ? '+' : '' }}
          </span>
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('leases.dashboard.expiring.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('leases.dashboard.expiring.subtitle', { days: daysAhead }) }}
          </p>
        </div>
      </div>
      <button
        @click="navigateToLeaseList({ preset: 'expiring-soon' })"
        class="btn-outline text-sm flex items-center gap-2"
        :aria-label="t('leases.actions.viewAllExpiring')"
      >
        {{ t('leases.actions.viewAllExpiring') }}
        <ArrowRightIcon class="h-4 w-4" />
      </button>
    </div>

    <div class="p-6">
      <!-- Loading State -->
      <div v-if="isLoading" class="space-y-4">
        <div v-for="i in 3" :key="i" class="animate-pulse flex items-center gap-4">
          <div class="bg-gray-200 h-12 w-12 rounded-lg"></div>
          <div class="flex-1">
            <div class="bg-gray-200 h-4 w-3/4 rounded mb-2"></div>
            <div class="bg-gray-200 h-3 w-1/2 rounded"></div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="expiringLeases.length === 0" class="text-center py-8">
        <CheckCircleIcon class="h-12 w-12 text-green-400 mx-auto mb-3" />
        <p class="text-gray-600 font-medium">{{ t('leases.dashboard.expiring.noExpiring') }}</p>
        <p class="text-sm text-gray-500 mt-1">{{ t('leases.dashboard.expiring.allGood') }}</p>
      </div>

      <!-- Expiring Leases List -->
      <div v-else class="space-y-3">
        <div
          v-for="lease in displayedLeases"
          :key="lease.id"
          class="flex items-center gap-4 p-3 rounded-lg border transition-all cursor-pointer hover:shadow-md"
          :class="getUrgencyClasses(lease)"
          @click="navigateToLease(lease.id)"
          @keydown.enter="navigateToLease(lease.id)"
          tabindex="0"
          role="button"
          :aria-label="t('leases.navigation.viewLease')"
        >
          <!-- Urgency Indicator -->
          <div
            class="flex-shrink-0 w-12 h-12 rounded-lg flex items-center justify-center font-bold text-lg"
            :class="getDaysIndicatorClasses(lease)"
          >
            {{ getDaysRemaining(lease) }}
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
            <p class="text-xs text-gray-400 mt-0.5">
              {{ t('leases.dashboard.expiring.expiresOn', { date: formatDate(lease.endDate) }) }}
            </p>
          </div>

          <!-- Actions -->
          <div class="flex-shrink-0 flex items-center gap-2">
            <button
              @click.stop="handleRenew(lease)"
              class="btn-sm bg-green-50 text-green-700 hover:bg-green-100 border border-green-200"
              :aria-label="t('leases.actions.renew')"
            >
              <ArrowPathIcon class="h-4 w-4" />
              <span class="hidden sm:inline ml-1">{{ t('leases.actions.renew') }}</span>
            </button>
            <button
              @click.stop="handleSendReminder(lease)"
              class="btn-sm bg-blue-50 text-blue-700 hover:bg-blue-100 border border-blue-200"
              :aria-label="t('leases.actions.sendReminder')"
            >
              <EnvelopeIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <!-- Show More Link -->
        <div v-if="expiringLeases.length > displayLimit" class="pt-3 text-center">
          <button
            @click="navigateToLeaseList({ preset: 'expiring-soon' })"
            class="text-sm text-primary-600 hover:text-primary-700 font-medium"
          >
            {{ t('leases.dashboard.expiring.showMore', { count: expiringLeases.length - displayLimit }) }}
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
import {
  ClockIcon,
  ArrowRightIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  EnvelopeIcon
} from '@heroicons/vue/24/outline'
import { useLease } from '@/features/leases/composables/useLease'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import type { Lease } from '@/types/lease'

const props = withDefaults(defineProps<{
  daysAhead?: number
  displayLimit?: number
}>(), {
  daysAhead: 30,
  displayLimit: 5
})

const emit = defineEmits<{
  renew: [lease: Lease]
  sendReminder: [lease: Lease]
}>()

const { t } = useI18n()
const {
  expiringLeases,
  isLoading,
  loadExpiringLeases,
  getDaysRemaining,
  formatDate
} = useLease()
const { navigateToLeaseList, navigateToLease } = useLeaseNavigation()

// Limit displayed leases
const displayedLeases = computed(() => {
  return expiringLeases.value.slice(0, props.displayLimit)
})

// Get urgency-based styling classes
function getUrgencyClasses(lease: Lease): string {
  const days = getDaysRemaining(lease)
  if (days <= 7) {
    return 'border-red-200 bg-red-50'
  }
  if (days <= 14) {
    return 'border-orange-200 bg-orange-50'
  }
  return 'border-yellow-200 bg-yellow-50'
}

// Get days indicator styling
function getDaysIndicatorClasses(lease: Lease): string {
  const days = getDaysRemaining(lease)
  if (days <= 7) {
    return 'bg-red-100 text-red-700'
  }
  if (days <= 14) {
    return 'bg-orange-100 text-orange-700'
  }
  return 'bg-yellow-100 text-yellow-700'
}

// Handle renew action
function handleRenew(lease: Lease) {
  emit('renew', lease)
}

// Handle send reminder action
function handleSendReminder(lease: Lease) {
  emit('sendReminder', lease)
}

// Load expiring leases on mount
onMounted(async () => {
  try {
    await loadExpiringLeases(props.daysAhead)
  } catch {
    // Error handled by composable
  }
})
</script>
