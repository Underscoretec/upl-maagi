<template>
  <div class="space-y-6">
    <!-- Summary Stats -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="bg-gray-50 rounded-lg p-4 text-center">
        <p class="text-2xl font-bold text-gray-900">{{ leaseStats.total }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.property.totalLeases') }}</p>
      </div>
      <div class="bg-green-50 rounded-lg p-4 text-center">
        <p class="text-2xl font-bold text-green-600">{{ leaseStats.active }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.property.activeLeases') }}</p>
      </div>
      <div
        class="rounded-lg p-4 text-center cursor-pointer transition-all hover:shadow-md"
        :class="leaseStats.expiring > 0 ? 'bg-orange-50 ring-2 ring-orange-200' : 'bg-gray-50'"
        @click="navigateToLeases({ preset: 'expiring-soon' })"
      >
        <p
          class="text-2xl font-bold"
          :class="leaseStats.expiring > 0 ? 'text-orange-600' : 'text-gray-600'"
        >
          {{ leaseStats.expiring }}
        </p>
        <p class="text-sm text-gray-500">{{ t('leases.property.expiringSoon') }}</p>
      </div>
      <div class="bg-blue-50 rounded-lg p-4 text-center">
        <p class="text-2xl font-bold text-blue-600">{{ formatCurrency(leaseStats.monthlyRent) }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.property.monthlyRent') }}</p>
      </div>
    </div>

    <!-- Leases List -->
    <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
      <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
        <h3 class="text-lg font-medium text-gray-900">
          {{ t('leases.property.leasesList') }}
        </h3>
        <button
          @click="handleCreateLease"
          class="btn-primary text-sm flex items-center gap-2"
        >
          <PlusIcon class="h-4 w-4" />
          {{ t('leases.actions.create') }}
        </button>
      </div>

      <!-- Loading -->
      <div v-if="isLoading" class="p-6">
        <div class="animate-pulse space-y-4">
          <div v-for="i in 3" :key="i" class="flex items-center gap-4">
            <div class="bg-gray-200 h-12 w-12 rounded-lg"></div>
            <div class="flex-1">
              <div class="bg-gray-200 h-4 w-3/4 rounded mb-2"></div>
              <div class="bg-gray-200 h-3 w-1/2 rounded"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="leases.length === 0" class="p-6 text-center">
        <DocumentTextIcon class="h-12 w-12 text-gray-300 mx-auto mb-3" />
        <p class="text-gray-600 font-medium">{{ t('leases.property.noLeases') }}</p>
        <p class="text-sm text-gray-500 mt-1">{{ t('leases.property.noLeasesHint') }}</p>
        <button
          @click="handleCreateLease"
          class="btn-primary mt-4"
        >
          {{ t('leases.actions.createFirst') }}
        </button>
      </div>

      <!-- Leases Table -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('leases.fields.renter') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('leases.fields.unit') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('leases.fields.period') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('leases.fields.rent') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('leases.fields.status') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="lease in leases"
              :key="lease.id"
              class="hover:bg-gray-50 cursor-pointer transition-colors"
              @click="navigateToLease(lease.id)"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-10 w-10 bg-gray-100 rounded-full flex items-center justify-center">
                    <UserIcon class="h-5 w-5 text-gray-500" />
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">
                      {{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('leases.unknownRenter') }}
                    </div>
                    <div class="text-sm text-gray-500">
                      {{ lease.tenantEmail || '' }}
                    </div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span v-if="lease.unitNumber" class="text-sm text-gray-900">
                  {{ t('leases.unitLabel', { unit: lease.unitNumber }) }}
                </span>
                <span v-else class="text-sm text-gray-400">-</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">
                  {{ formatDate(lease.startDate) }} - {{ formatDate(lease.endDate) }}
                </div>
                <div class="text-xs text-gray-500">
                  {{ getDaysRemaining(lease) }} {{ t('leases.daysRemaining') }}
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900">
                  {{ formatCurrency(lease.rentAmount) }}
                </div>
                <div class="text-xs text-gray-500">{{ t('leases.perMonth') }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusClass(lease.status)"
                >
                  {{ t(`leases.status.${lease.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button
                  @click.stop="navigateToLease(lease.id)"
                  class="text-primary-600 hover:text-primary-900 mr-3"
                >
                  {{ t('common.view') }}
                </button>
                <button
                  v-if="lease.status === 'active'"
                  @click.stop="navigateToRenterAccount(lease.id)"
                  class="text-blue-600 hover:text-blue-900 mr-3"
                  :title="t('leases.actions.viewAccount')"
                >
                  <BanknotesIcon class="h-4 w-4 inline" />
                </button>
                <button
                  v-if="lease.status === 'expiring_soon'"
                  @click.stop="handleRenew(lease)"
                  class="text-green-600 hover:text-green-900"
                >
                  {{ t('leases.actions.renew') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import { formatCalendarDate } from '@/utils/date'
import {
  DocumentTextIcon,
  PlusIcon,
  UserIcon,
  BanknotesIcon
} from '@heroicons/vue/24/outline'
import { leaseApi } from '@/services/leaseApi'
import type { Property } from '@/types/property'
import type { Lease, LeaseStatus } from '@/types/lease'
import { getDefaultCurrency } from '@/utils/currency'

const props = defineProps<{
  property: Property
}>()

const { t } = useI18n()
const router = useRouter()

// State
const leases = ref<Lease[]>([])
const isLoading = ref(true)

// Computed stats
const leaseStats = computed(() => {
  const active = leases.value.filter(l => l.status === 'active').length
  const expiring = leases.value.filter(l => l.status === 'expiring_soon' || isExpiringSoon(l)).length
  const monthlyRent = leases.value
    .filter(l => l.status === 'active')
    .reduce((sum, l) => sum + (l.rentAmount || 0), 0)

  return {
    total: leases.value.length,
    active,
    expiring,
    monthlyRent
  }
})

// Methods
async function loadLeases() {
  isLoading.value = true
  try {
    const response = await leaseApi.getLeases({ propertyId: props.property.id })
    leases.value = response.leases
  } catch (error) {
    console.error('Failed to load leases for property:', error)
    leases.value = []
  } finally {
    isLoading.value = false
  }
}

function isExpiringSoon(lease: Lease): boolean {
  const endDate = new Date(lease.endDate)
  const now = new Date()
  const daysRemaining = Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
  return daysRemaining <= 30 && daysRemaining > 0 && lease.status === 'active'
}

function getDaysRemaining(lease: Lease): number {
  const endDate = new Date(lease.endDate)
  const now = new Date()
  return Math.ceil((endDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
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

function navigateToLease(leaseId: string) {
  router.push({ name: 'leases-detail', params: { id: leaseId } })
}

function navigateToLeases(filters?: Record<string, any>) {
  router.push({
    name: 'leases',
    query: { propertyId: props.property.id, ...filters }
  })
}

function handleCreateLease() {
  router.push({
    name: 'leases-create',
    query: { propertyId: props.property.id }
  })
}

function navigateToRenterAccount(leaseId: string) {
  router.push({
    name: 'accounts-list',
    query: { tab: 'renter', leaseId }
  })
}

function handleRenew(lease: Lease) {
  router.push({
    name: 'leases-detail',
    params: { id: lease.id },
    query: { action: 'renew' }
  })
}

// Watch for property changes
watch(() => props.property.id, () => {
  loadLeases()
})

// Load on mount
onMounted(() => {
  loadLeases()
})
</script>
