<template>
  <div class="p-6 max-w-5xl mx-auto">
    <!-- Breadcrumb -->
    <nav class="mb-6 flex items-center gap-2 text-sm text-gray-500">
      <router-link :to="{ name: 'owner-portal-home' }" class="hover:text-primary-600">
        {{ $t('owner.portal.home') }}
      </router-link>
      <ChevronRightIcon class="h-4 w-4" />
      <router-link :to="{ name: 'owner-portal-properties' }" class="hover:text-primary-600">
        {{ $t('owner.properties.myProperties') }}
      </router-link>
      <ChevronRightIcon class="h-4 w-4" />
      <span class="text-gray-900 font-medium">{{ property?.title || '...' }}</span>
    </nav>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-16">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-3 text-sm text-gray-500">{{ $t('owner.propertyDetail.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-center py-16">
      <ExclamationCircleIcon class="mx-auto h-12 w-12 text-red-400" />
      <h3 class="mt-2 text-lg font-medium text-gray-900">{{ $t('owner.propertyDetail.propertyNotFound') }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ $t('owner.propertyDetail.propertyNotFoundDesc') }}</p>
      <router-link :to="{ name: 'owner-portal-properties' }" class="btn-primary mt-6 inline-flex">
        {{ $t('owner.propertyDetail.backToProperties') }}
      </router-link>
    </div>

    <template v-else-if="property">
      <!-- Section 1: Property Header -->
      <div class="card overflow-hidden mb-6">
        <div class="sm:flex">
          <!-- Image -->
          <div class="sm:w-64 sm:flex-shrink-0 h-48 sm:h-auto bg-gray-200">
            <img
              v-if="property.image_url"
              :src="property.image_url"
              :alt="property.title"
              class="w-full h-full object-cover"
            />
            <div v-else class="w-full h-full flex items-center justify-center">
              <BuildingOfficeIcon class="h-16 w-16 text-gray-400" />
            </div>
          </div>
          <!-- Info -->
          <div class="p-6 flex-1">
            <div class="flex items-start justify-between flex-wrap gap-3">
              <div>
                <div class="flex items-center gap-3 mb-2">
                  <h1 class="text-xl font-bold text-gray-900">{{ property.title }}</h1>
                  <PropertyCodeDisplay
                    v-if="property.property_code"
                    :code="property.property_code"
                    size="sm"
                    variant="badge"
                    :show-q-r="false"
                  />
                </div>
                <div class="flex items-center gap-2 mb-3">
                  <span :class="propertyTypeClasses(property.property_type)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                    {{ $t(`properties.types.${property.property_type}`, property.property_type) }}
                  </span>
                  <PropertyStatusBadge :status="property.status" />
                </div>
              </div>
            </div>

            <div class="flex items-center text-sm text-gray-500 mb-2">
              <MapPinIcon class="h-4 w-4 mr-1.5 flex-shrink-0" />
              {{ [property.address?.neighborhood, property.address?.city, property.address?.region].filter(Boolean).join(', ') }}
            </div>

            <!-- Specs row -->
            <div class="flex flex-wrap items-center gap-4 text-sm text-gray-600 mt-3">
              <div v-if="property.total_units" class="flex items-center gap-1">
                <BuildingOffice2Icon class="h-4 w-4 text-gray-400" />
                {{ property.total_units }} {{ $t('owner.properties.units') }}
              </div>
              <div v-if="property.bedrooms" class="flex items-center gap-1">
                <span class="font-medium">{{ property.bedrooms }}</span> {{ $t('owner.propertyDetail.specs.bedrooms') }}
              </div>
              <div v-if="property.bathrooms" class="flex items-center gap-1">
                <span class="font-medium">{{ property.bathrooms }}</span> {{ $t('owner.propertyDetail.specs.bathrooms') }}
              </div>
              <div v-if="property.area" class="flex items-center gap-1">
                <span class="font-medium">{{ property.area }}</span> m²
              </div>
              <div v-if="property.ownership_percentage && property.ownership_percentage < 100" class="flex items-center gap-1 text-amber-700">
                {{ property.ownership_percentage }}% {{ $t('owner.properties.ownership') }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Section 2: Financial Summary (aggregated from payment records) -->
      <div class="card p-6 mb-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">{{ $t('owner.propertyDetail.financialSummary') }}</h2>
        <div v-if="paymentsLoading" class="py-4 text-center">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>
        <div v-else class="grid grid-cols-2 sm:grid-cols-4 gap-4">
          <div class="p-4 bg-green-50 rounded-lg">
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.monthlyRent') }}</p>
            <p class="mt-1 text-lg font-semibold text-gray-900">
              {{ totalMonthlyRent > 0 ? formatMoney(totalMonthlyRent) : '—' }}
            </p>
          </div>
          <div class="p-4 bg-blue-50 rounded-lg">
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.activeRenters') }}</p>
            <p class="mt-1 text-lg font-semibold text-gray-900">
              {{ activeRenterCount }}
            </p>
          </div>
          <div class="p-4 bg-purple-50 rounded-lg">
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.totalCollected') }}</p>
            <p class="mt-1 text-lg font-semibold text-gray-900">{{ formatMoney(totalCollected.amount) }}</p>
          </div>
          <div class="p-4 rounded-lg" :class="totalOverdue > 0 ? 'bg-red-50' : 'bg-gray-50'">
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.overdueAmount') }}</p>
            <p class="mt-1 text-lg font-semibold" :class="totalOverdue > 0 ? 'text-red-600' : 'text-gray-900'">
              {{ totalOverdue > 0 ? formatMoney(totalOverdue) : '—' }}
            </p>
          </div>
        </div>
      </div>

      <!-- Section 3: Renters & Leases (from payment records — supports multi-unit) -->
      <div class="card p-6 mb-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">
          {{ $t('owner.propertyDetail.rentersLeases') }}
          <span v-if="renterRows.length > 0" class="text-sm font-normal text-gray-500">
            ({{ renterRows.length }})
          </span>
        </h2>
        <div v-if="paymentsLoading" class="py-4 text-center">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>
        <div v-else-if="renterRows.length > 0" class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.renter') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.leasePeriod') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.monthlyRent') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.status') }}</th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="tp in renterRows" :key="tp.id">
                <td class="px-4 py-3 text-sm text-gray-900 font-medium max-w-[180px] truncate" :title="tp.renter_display_name">
                  {{ titledName(tp.renter_display_name, tp.renter_salutation, t) }}
                </td>
                <td class="px-4 py-3 text-sm text-gray-600">
                  {{ formatDate(tp.lease_start_date) }} — {{ formatDate(tp.lease_end_date) }}
                </td>
                <td class="px-4 py-3 text-sm text-gray-900 font-medium">
                  {{ formatMoney(tp.monthly_rent_amount) }}
                </td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="leasePaymentStatusClasses(tp.payment_status)"
                  >
                    {{ $t(`owner.propertyDetail.paymentStatuses.${tp.payment_status}`, tp.payment_status) }}
                  </span>
                  <span v-if="tp.month_year" class="ml-1 text-xs text-gray-500">
                    {{ formatMonthYear(tp.month_year) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="text-center py-8 text-gray-500">
          <HomeIcon class="mx-auto h-10 w-10 text-gray-300 mb-2" />
          <p>{{ $t('owner.propertyDetail.noActiveRenters') }}</p>
        </div>
      </div>

      <!-- Section 4: Maintenance Requests -->
      <div class="card p-6 mb-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-900">{{ $t('owner.propertyDetail.maintenance') }}</h2>
          <router-link
            v-if="maintenanceRequests.length > 0"
            :to="{ name: 'owner-maintenance' }"
            class="text-sm text-primary-600 hover:text-primary-700"
          >
            {{ $t('owner.propertyDetail.viewAllMaintenance') }}
          </router-link>
        </div>

        <div v-if="maintenanceLoading" class="py-6 text-center">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>

        <div v-else-if="maintenanceError" class="text-center py-6 text-red-500">
          <ExclamationCircleIcon class="mx-auto h-10 w-10 text-red-300 mb-2" />
          <p class="text-sm">{{ maintenanceError }}</p>
        </div>

        <div v-else-if="maintenanceRequests.length === 0" class="text-center py-8 text-gray-500">
          <WrenchScrewdriverIcon class="mx-auto h-10 w-10 text-gray-300 mb-2" />
          <p>{{ $t('owner.propertyDetail.noMaintenance') }}</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.maintenanceTitle') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.priority') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.status') }}</th>
                <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.date') }}</th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="req in maintenanceRequests.slice(0, 5)" :key="req.id">
                <td class="px-4 py-3 text-sm text-gray-900">{{ req.title }}</td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="priorityClasses(req.priority)"
                  >
                    {{ $t(`owner.propertyDetail.priorities.${req.priority}`, req.priority) }}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="maintenanceStatusClasses(req.status)"
                  >
                    {{ $t(`owner.propertyDetail.maintenanceStatuses.${req.status}`, req.status) }}
                  </span>
                </td>
                <td class="px-4 py-3 text-sm text-gray-500">{{ formatDateTimestamp(req.created_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Section 5: Management Agreement -->
      <div v-if="property.management_agreement" class="card p-6 mb-6">
        <h2 class="text-lg font-semibold text-gray-900 mb-4">{{ $t('owner.propertyDetail.managementAgreement') }}</h2>
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
          <div>
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.status') }}</p>
            <p class="mt-1 text-sm font-medium text-gray-900 capitalize">{{ property.management_agreement.status }}</p>
          </div>
          <div>
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.commissionType') }}</p>
            <p class="mt-1 text-sm font-medium text-gray-900 capitalize">{{ property.management_agreement.commission_type }}</p>
          </div>
          <div>
            <p class="text-xs font-medium text-gray-500 uppercase">{{ $t('owner.propertyDetail.commissionValue') }}</p>
            <p class="mt-1 text-sm font-medium text-gray-900">
              {{ property.management_agreement.commission_type === 'percentage'
                ? property.management_agreement.commission_value + '%'
                : formatMoney({ amount: property.management_agreement.commission_value, currency: 'XOF' })
              }}
            </p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  ChevronRightIcon,
  BuildingOfficeIcon,
  BuildingOffice2Icon,
  MapPinIcon,
  HomeIcon,
  ExclamationCircleIcon,
  WrenchScrewdriverIcon,
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import { ownerPortalService } from '@/services/ownerPortalService'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import PropertyStatusBadge from '@/features/properties/components/PropertyStatusBadge.vue'
import type { MaintenanceRequest, TenantPaymentStatus } from '@/types/ownerPortal'
import { formatCalendarDate, formatDateTime as _formatDateTime, formatMonthYear as formatMonthYearUtil } from '@/utils/date'

const route = useRoute()
const { t, locale } = useI18n()
const propertyId = computed(() => route.params.id as string)

const {
  properties,
  fetchProperties,
  propertiesLoading,
  payments,
  paymentsLoading,
  fetchPayments,
  formatMoney
} = useOwnerPortal()

const isLoading = ref(true)
const error = ref(false)
const maintenanceRequests = ref<MaintenanceRequest[]>([])
const maintenanceLoading = ref(false)
const maintenanceError = ref<string | null>(null)

const property = computed(() =>
  (properties.value as any[])?.find((p: any) => p.property_id === propertyId.value)
)

// Payment records filtered by this property
const propertyPayments = computed(() =>
  (payments.value as TenantPaymentStatus[])?.filter(p => p.property_id === propertyId.value) || []
)

// Renter rows: payment records deduplicated by renter, with lease fallback
const renterRows = computed(() => {
  // First try: deduplicate payment records by renter (latest month_year wins)
  if (propertyPayments.value.length > 0) {
    const byRenter = new Map<string, TenantPaymentStatus>()
    for (const p of propertyPayments.value) {
      const key = p.renter_id || p.id
      const existing = byRenter.get(key)
      if (!existing || (p.month_year > existing.month_year)) {
        byRenter.set(key, p)
      }
    }
    return Array.from(byRenter.values())
  }
  // Fallback: current_lease from the properties API (populated from rental.leases)
  const lease = property.value?.current_lease
  if (lease) {
    return [{
      id: 'lease',
      tenant_id: '',
      renter_id: 'lease',
      owner_id: '',
      property_id: propertyId.value,
      renter_display_name: lease.tenant_display_name,
      renter_salutation: lease.tenant_salutation,
      lease_start_date: lease.lease_start_date,
      lease_end_date: lease.lease_end_date,
      monthly_rent_amount: lease.monthly_rent?.amount || 0,
      monthly_rent_currency: lease.monthly_rent?.currency || 'XOF',
      payment_status: lease.payment_status || 'pending',
      month_year: '',
      created_at: '',
      updated_at: ''
    } as TenantPaymentStatus]
  }
  return []
})

// Aggregate: total monthly rent across all active renters
const totalMonthlyRent = computed(() => {
  if (renterRows.value.length > 0) {
    return renterRows.value.reduce((sum, p) => sum + (p.monthly_rent_amount || 0), 0)
  }
  return 0
})

// Active renter count
const activeRenterCount = computed(() => renterRows.value.length)

// Total collected (all paid records)
const totalCollected = computed(() => {
  const total = propertyPayments.value
    .filter(p => p.payment_status === 'paid')
    .reduce((sum, p) => sum + (p.monthly_rent_amount || 0), 0)
  return { amount: total, currency: 'XOF' }
})

// Total overdue
const totalOverdue = computed(() =>
  propertyPayments.value
    .filter(p => p.payment_status === 'overdue')
    .reduce((sum, p) => sum + (p.monthly_rent_amount || 0), 0)
)

function formatMonthYear(monthYear: string | null | undefined): string {
  if (!monthYear) return ''
  return formatMonthYearUtil(monthYear, { locale: locale.value })
}

// lease_start_date / lease_end_date are calendar dates (date-only, UTC)
function formatDate(dateStr: string | null | undefined): string {
  if (!dateStr) return '—'
  return formatCalendarDate(dateStr, { locale: locale.value })
}

// created_at on maintenance requests is a real instant
const formatDateTimestamp = (dateStr: string | null | undefined) => _formatDateTime(dateStr, locale.value)

function propertyTypeClasses(type: string): string {
  const map: Record<string, string> = {
    villa: 'bg-emerald-100 text-emerald-800',
    apartment: 'bg-purple-100 text-purple-800',
    residential: 'bg-blue-100 text-blue-800',
    building: 'bg-amber-100 text-amber-800',
    commercial: 'bg-rose-100 text-rose-800',
    concession: 'bg-teal-100 text-teal-800',
    house: 'bg-sky-100 text-sky-800',
    studio: 'bg-indigo-100 text-indigo-800',
    land: 'bg-lime-100 text-lime-800',
    office: 'bg-slate-100 text-slate-800',
    warehouse: 'bg-orange-100 text-orange-800',
    retail: 'bg-pink-100 text-pink-800',
    venue: 'bg-cyan-100 text-cyan-800',
  }
  return map[type] || 'bg-gray-100 text-gray-800'
}

function leasePaymentStatusClasses(status: string): string {
  const map: Record<string, string> = {
    paid: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-amber-100 text-amber-800',
  }
  return map[status] || 'bg-gray-100 text-gray-800'
}

function priorityClasses(priority: string): string {
  const map: Record<string, string> = {
    low: 'bg-gray-100 text-gray-700',
    medium: 'bg-blue-100 text-blue-800',
    high: 'bg-orange-100 text-orange-800',
    urgent: 'bg-red-100 text-red-800',
  }
  return map[priority] || 'bg-gray-100 text-gray-800'
}

function maintenanceStatusClasses(status: string): string {
  const map: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-indigo-100 text-indigo-800',
    assessing: 'bg-purple-100 text-purple-800',
    approved: 'bg-teal-100 text-teal-800',
    rejected: 'bg-red-100 text-red-800',
    in_progress: 'bg-orange-100 text-orange-800',
    completed: 'bg-green-100 text-green-800',
    cancelled: 'bg-gray-100 text-gray-700',
  }
  return map[status] || 'bg-gray-100 text-gray-800'
}

async function loadData() {
  isLoading.value = true
  error.value = false
  try {
    await fetchProperties({ page: 1, limit: 100 })
    if (!property.value) {
      error.value = true
      return
    }
    // Load payments and maintenance in parallel
    await Promise.allSettled([
      fetchPayments({ property_id: propertyId.value } as any),
      loadMaintenance()
    ])
  } catch (e) {
    console.error('Failed to load property detail:', e)
    error.value = true
  } finally {
    isLoading.value = false
  }
}

async function loadMaintenance() {
  maintenanceLoading.value = true
  maintenanceError.value = null
  try {
    const response = await ownerPortalService.getMyMaintenance({
      property_id: propertyId.value,
      limit: 5
    })
    // Response is PaginatedResponse: { data: [...], pagination: {...} }
    // or a flat array for backward compatibility
    if (Array.isArray(response)) {
      maintenanceRequests.value = response
    } else if (response && typeof response === 'object' && 'data' in response) {
      maintenanceRequests.value = Array.isArray(response.data) ? response.data : []
    } else {
      maintenanceRequests.value = []
    }
  } catch (e: any) {
    console.error('Failed to load maintenance for property', propertyId.value, e)
    maintenanceError.value = e?.message || 'Failed to load maintenance requests'
  } finally {
    maintenanceLoading.value = false
  }
}

onMounted(() => {
  loadData()
})
</script>
