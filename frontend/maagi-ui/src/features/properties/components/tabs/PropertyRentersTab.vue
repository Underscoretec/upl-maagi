<template>
  <div class="space-y-6">
    <!-- Lease Create Modal -->
    <LeaseCreateModal
      :is-open="showLeaseModal"
      :property="property"
      :available-units="availableUnits"
      :available-renters="availableRenters"
      :currency="property.currency || getDefaultCurrency()"
      @close="showLeaseModal = false"
      @submit="handleLeaseCreate"
    />

    <!-- Loading State -->
    <div v-if="isLoadingLeases" class="flex items-center justify-center h-32">
      <div class="text-center">
        <div class="inline-block h-6 w-6 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent mb-2"></div>
        <p class="text-gray-500 text-sm">{{ t('common.loading') }}</p>
      </div>
    </div>

    <!-- Renters -->
    <div v-else-if="leases.length > 0">
      <h3 class="text-lg font-semibold text-gray-900 mb-4">
        {{ activeLeases.length === 1 ? t('properties.detail.currentRenter') : t('properties.detail.tabs.renters') }}
        <span class="text-sm font-normal text-gray-500 ml-2">({{ activeLeases.length }} {{ t('properties.detail.active').toLowerCase() }})</span>
      </h3>

      <!-- Renter Info Cards (one per active lease) -->
      <div v-for="lease in activeLeases" :key="lease.id" class="bg-white border border-gray-200 rounded-lg p-4 mb-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <div class="h-10 w-10 bg-blue-100 rounded-full flex items-center justify-center mr-3">
              <UserCircleIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div>
              <h4 class="text-sm font-semibold text-gray-900">{{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('properties.detail.renterPlaceholder') }}</h4>
              <p v-if="lease.unitNumber" class="text-xs text-gray-500">{{ lease.unitNumber }}</p>
            </div>
          </div>
          <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
            {{ t('properties.detail.active') }}
          </span>
        </div>

        <div class="mt-3 grid grid-cols-3 gap-4 text-sm">
          <div>
            <dt class="text-xs text-gray-500">{{ t('properties.detail.leaseStart') }}</dt>
            <dd class="text-gray-900">{{ formatDate(lease.startDate) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500">{{ t('properties.detail.leaseEnd') }}</dt>
            <dd class="text-gray-900">{{ formatDate(lease.endDate) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500">{{ t('properties.detail.monthlyRent') }}</dt>
            <dd class="font-semibold text-gray-900">{{ formatPrice(lease.rentAmount, lease.rentCurrency || property.currency) }}</dd>
          </div>
        </div>
      </div>

      <!-- Inactive/Expired Leases -->
      <div v-if="inactiveLeases.length > 0" class="mt-6">
        <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.lastOccupant') }}</h4>
        <div v-for="lease in inactiveLeases" :key="lease.id" class="bg-gray-50 border border-gray-200 rounded-lg p-4 mb-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <div class="h-10 w-10 bg-gray-200 rounded-full flex items-center justify-center mr-3">
                <UserCircleIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div>
                <h4 class="text-sm font-medium text-gray-700">{{ titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('properties.detail.renterPlaceholder') }}</h4>
                <p v-if="lease.unitNumber" class="text-xs text-gray-500">{{ lease.unitNumber }}</p>
              </div>
            </div>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-600">
              {{ lease.status }}
            </span>
          </div>
          <div class="mt-2 grid grid-cols-3 gap-4 text-sm">
            <div>
              <dt class="text-xs text-gray-500">{{ t('properties.detail.leaseStart') }}</dt>
              <dd class="text-gray-700">{{ formatDate(lease.startDate) }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500">{{ t('properties.detail.leaseEnd') }}</dt>
              <dd class="text-gray-700">{{ formatDate(lease.endDate) }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500">{{ t('properties.detail.monthlyRent') }}</dt>
              <dd class="text-gray-700">{{ formatPrice(lease.rentAmount, lease.rentCurrency || property.currency) }}</dd>
            </div>
          </div>
        </div>
      </div>

      <!-- Payment Status -->
      <div class="mt-6">
        <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.paymentStatus') }}</h4>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div class="bg-white border border-gray-200 rounded-lg p-4">
            <div class="flex items-center justify-between">
              <p class="text-sm text-gray-600">{{ t('properties.detail.lastPayment') }}</p>
              <CheckCircleIcon class="h-5 w-5 text-green-500" />
            </div>
            <p class="text-lg font-semibold text-gray-900 mt-1">{{ t('common.notAvailable') }}</p>
          </div>

          <div class="bg-white border border-gray-200 rounded-lg p-4">
            <div class="flex items-center justify-between">
              <p class="text-sm text-gray-600">{{ t('properties.detail.nextPayment') }}</p>
              <CalendarIcon class="h-5 w-5 text-blue-500" />
            </div>
            <p class="text-lg font-semibold text-gray-900 mt-1">{{ t('common.notAvailable') }}</p>
          </div>

          <div class="bg-white border border-gray-200 rounded-lg p-4">
            <div class="flex items-center justify-between">
              <p class="text-sm text-gray-600">{{ t('properties.detail.paymentStatus') }}</p>
              <span class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
                {{ t('properties.detail.upToDate') }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Vacant Property -->
    <div v-else>
      <div class="bg-gray-50 border-2 border-dashed border-gray-300 rounded-lg p-12 text-center">
        <HomeIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('properties.detail.vacantProperty') }}</h3>
        <p class="text-gray-600 mb-1">{{ t('properties.detail.noCurrentRenter') }}</p>

        <div class="mt-6 space-y-3">
          <div v-if="property.status === 'available'">
            <p class="text-sm text-gray-500 mb-2">{{ t('properties.detail.vacantSince') }}</p>
            <p class="text-base font-medium text-gray-900">{{ t('common.notAvailable') }}</p>
          </div>

          <div class="mt-6">
            <button class="btn-primary" @click="openLeaseModal">
              <PlusIcon class="h-5 w-5 mr-2" />
              {{ t('properties.detail.addRenter') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Last Occupant (if available) -->
      <div class="mt-6">
        <h4 class="text-base font-semibold text-gray-900 mb-3">{{ t('properties.detail.lastOccupant') }}</h4>
        <div class="bg-white border border-gray-200 rounded-lg p-4">
          <p class="text-sm text-gray-500">{{ t('properties.detail.noHistoricalData') }}</p>
        </div>
      </div>
    </div>

    <!-- Occupancy History -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.detail.occupancyHistory') }}</h3>
      <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
        <div class="p-6 text-center">
          <ClockIcon class="h-12 w-12 text-gray-400 mx-auto mb-3" />
          <p class="text-gray-500 text-sm">{{ t('properties.detail.noOccupancyHistory') }}</p>
          <p class="text-gray-400 text-xs mt-1">{{ t('properties.detail.historyWillAppear') }}</p>
        </div>
      </div>
    </div>

    <!-- Occupancy Statistics -->
    <div>
      <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ t('properties.detail.occupancyStats') }}</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div class="bg-purple-50 border border-purple-200 rounded-lg p-4">
          <p class="text-sm font-medium text-purple-900 mb-1">{{ t('properties.detail.avgOccupancyDuration') }}</p>
          <p class="text-2xl font-bold text-purple-900">{{ t('common.notAvailable') }}</p>
          <p class="text-xs text-purple-700 mt-2">{{ t('properties.detail.placeholderData') }}</p>
        </div>

        <div class="bg-orange-50 border border-orange-200 rounded-lg p-4">
          <p class="text-sm font-medium text-orange-900 mb-1">{{ t('properties.detail.totalOccupants') }}</p>
          <p class="text-2xl font-bold text-orange-900">0</p>
          <p class="text-xs text-orange-700 mt-2">{{ t('properties.detail.placeholderData') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  UserCircleIcon,
  UserIcon,
  EnvelopeIcon,
  CheckCircleIcon,
  CalendarIcon,
  HomeIcon,
  PlusIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { LeaseCreateModal } from '@/components/leases'
import { leaseApi } from '@/services/leaseApi'
import { unitApi } from '@/services/unitApi'
import type { Property, Unit } from '@/types/property'
import type { Lease, CreateLeaseRequest } from '@/types/lease'
import { getDefaultCurrency } from '@/utils/currency'

interface Renter {
  id: string
  name: string
  email: string
}

interface Props {
  property: Property
}

const props = defineProps<Props>()
const { t, locale } = useI18n()

// State
const showLeaseModal = ref(false)
const availableRenters = ref<Renter[]>([])
const availableUnits = ref<Unit[]>([])
const leases = ref<Lease[]>([])
const isLoadingLeases = ref(true)

// Computed
const isMultiUnit = computed(() => props.property?.isMultiUnit === true)

const activeLeases = computed(() =>
  leases.value.filter(l => l.status === 'active')
)

const inactiveLeases = computed(() =>
  leases.value.filter(l => l.status !== 'active')
)

// Methods
function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(price)
}

function viewRenterProfile() {
  // TODO: Navigate to renter profile
  console.log('View renter profile')
}

function contactRenter() {
  // TODO: Open contact modal
  console.log('Contact renter')
}

function openLeaseModal() {
  showLeaseModal.value = true
}

async function handleLeaseCreate(leaseData: CreateLeaseRequest) {
  try {
    await leaseApi.createLease(leaseData)
    showLeaseModal.value = false
    // TODO: Refresh property data or show success message
    console.log('Lease created successfully')
  } catch (error) {
    console.error('Failed to create lease:', error)
  }
}

// Fetch available renters (mock for now)
async function fetchAvailableRenters() {
  // TODO: Replace with actual API call to fetch available renters
  availableRenters.value = [
    { id: '1', name: 'John Doe', email: 'john@example.com' },
    { id: '2', name: 'Jane Smith', email: 'jane@example.com' },
    { id: '3', name: 'Bob Johnson', email: 'bob@example.com' }
  ]
}

// Fetch available units for multi-unit properties
async function fetchAvailableUnits() {
  if (!isMultiUnit.value || !props.property?.id) return

  try {
    // Use getAvailableUnits which returns only units with 'available' status
    availableUnits.value = await unitApi.getAvailableUnits(props.property.id)
  } catch (error) {
    console.error('Failed to fetch units:', error)
    availableUnits.value = []
  }
}

async function fetchLeases() {
  isLoadingLeases.value = true
  try {
    const response = await leaseApi.getLeases({ propertyId: props.property.id })
    leases.value = response.leases || (Array.isArray(response) ? response : [])
  } catch (error) {
    console.error('Failed to load leases:', error)
    leases.value = []
  } finally {
    isLoadingLeases.value = false
  }
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

onMounted(async () => {
  await Promise.all([
    fetchLeases(),
    fetchAvailableRenters(),
    fetchAvailableUnits()
  ])
})

// Re-fetch units when property changes
watch(() => props.property?.id, () => {
  fetchAvailableUnits()
})
</script>

<style scoped>
/* Add any custom styles here */
</style>
