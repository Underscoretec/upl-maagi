<template>
  <div class="owner-maintenance-view p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.maintenance.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ $t('owner.maintenance.description') }}</p>
        </div>
        <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline">
          {{ $t('owner.portal.backToDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total -->
      <div
        class="card p-6 bg-blue-50 border border-blue-200"
        :class="{ 'animate-pulse': loading }"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <WrenchScrewdriverIcon class="h-10 w-10 text-blue-600" aria-hidden="true" />
          </div>
          <div class="ml-4 min-w-0">
            <p class="truncate text-sm font-medium text-gray-500">
              {{ $t('owner.maintenance.summary.total') }}
            </p>
            <p class="text-2xl font-semibold text-gray-900">
              <template v-if="loading">
                <span class="inline-block h-7 w-10 rounded bg-blue-200" aria-hidden="true" />
              </template>
              <template v-else>{{ totalCount }}</template>
            </p>
          </div>
        </div>
      </div>

      <!-- Pending -->
      <div
        class="card p-6 bg-yellow-50 border border-yellow-200"
        :class="{ 'animate-pulse': loading }"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ClockIcon class="h-10 w-10 text-yellow-600" aria-hidden="true" />
          </div>
          <div class="ml-4 min-w-0">
            <p class="truncate text-sm font-medium text-gray-500">
              {{ $t('owner.maintenance.summary.pending') }}
            </p>
            <p class="text-2xl font-semibold text-gray-900">
              <template v-if="loading">
                <span class="inline-block h-7 w-10 rounded bg-yellow-200" aria-hidden="true" />
              </template>
              <template v-else>{{ pendingCount }}</template>
            </p>
          </div>
        </div>
      </div>

      <!-- In Progress -->
      <div
        class="card p-6 bg-orange-50 border border-orange-200"
        :class="{ 'animate-pulse': loading }"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ArrowPathIcon class="h-10 w-10 text-orange-600" aria-hidden="true" />
          </div>
          <div class="ml-4 min-w-0">
            <p class="truncate text-sm font-medium text-gray-500">
              {{ $t('owner.maintenance.summary.inProgress') }}
            </p>
            <p class="text-2xl font-semibold text-gray-900">
              <template v-if="loading">
                <span class="inline-block h-7 w-10 rounded bg-orange-200" aria-hidden="true" />
              </template>
              <template v-else>{{ inProgressCount }}</template>
            </p>
          </div>
        </div>
      </div>

      <!-- Completed -->
      <div
        class="card p-6 bg-green-50 border border-green-200"
        :class="{ 'animate-pulse': loading }"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CheckCircleIcon class="h-10 w-10 text-green-600" aria-hidden="true" />
          </div>
          <div class="ml-4 min-w-0">
            <p class="truncate text-sm font-medium text-gray-500">
              {{ $t('owner.maintenance.summary.completed') }}
            </p>
            <p class="text-2xl font-semibold text-gray-900">
              <template v-if="loading">
                <span class="inline-block h-7 w-10 rounded bg-green-200" aria-hidden="true" />
              </template>
              <template v-else>{{ completedCount }}</template>
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="card mb-6">
      <div class="p-4">
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Status Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.maintenance.filters.status') }}
            </label>
            <select
              v-model="filters.status"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.maintenance.filters.allStatuses') }}</option>
              <option value="submitted">{{ $t('owner.maintenance.status.submitted') }}</option>
              <option value="reviewing">{{ $t('owner.maintenance.status.reviewing') }}</option>
              <option value="assessing">{{ $t('owner.maintenance.status.assessing') }}</option>
              <option value="approved">{{ $t('owner.maintenance.status.approved') }}</option>
              <option value="in_progress">{{ $t('owner.maintenance.status.in_progress') }}</option>
              <option value="completed">{{ $t('owner.maintenance.status.completed') }}</option>
              <option value="rejected">{{ $t('owner.maintenance.status.rejected') }}</option>
              <option value="cancelled">{{ $t('owner.maintenance.status.cancelled') }}</option>
            </select>
          </div>

          <!-- Property Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.maintenance.filters.property') }}
            </label>
            <select
              v-model="filters.property_id"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.maintenance.filters.allProperties') }}</option>
              <option v-for="property in uniqueProperties" :key="property.id" :value="property.id">
                {{ property.name }}
              </option>
            </select>
          </div>

          <!-- Start Date -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.maintenance.filters.startDate') }}
            </label>
            <input
              v-model="filters.start_date"
              type="date"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <!-- End Date + Clear -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.maintenance.filters.endDate') }}
            </label>
            <div class="flex gap-2">
              <input
                v-model="filters.end_date"
                type="date"
                @change="applyFilters"
                class="flex-1 min-w-0 px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
              <button @click="clearFilters" class="btn-outline shrink-0" :title="$t('owner.maintenance.filters.clearFilters')">
                <XMarkIcon class="h-4 w-4" aria-hidden="true" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Content Area -->
    <div class="card">
      <!-- Loading Skeleton -->
      <div
        v-if="loading"
        class="p-6 space-y-4"
        aria-busy="true"
        :aria-label="$t('owner.maintenance.loading')"
      >
        <div v-for="i in 4" :key="i" class="rounded-lg border border-gray-200 p-4">
          <div class="flex items-start justify-between gap-4">
            <div class="flex-1 space-y-2">
              <span class="block h-5 w-2/3 animate-pulse rounded bg-gray-200" />
              <span class="block h-4 w-1/3 animate-pulse rounded bg-gray-200" />
              <span class="block h-4 w-full animate-pulse rounded bg-gray-200" />
              <span class="block h-4 w-4/5 animate-pulse rounded bg-gray-200" />
            </div>
            <div class="flex flex-col items-end gap-2 shrink-0">
              <span class="inline-block h-6 w-20 animate-pulse rounded-full bg-gray-200" />
              <span class="inline-block h-5 w-16 animate-pulse rounded-full bg-gray-200" />
            </div>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="text-center py-12" role="alert">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.maintenance.error') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ error }}</p>
        <button @click="loadMaintenance" class="btn-primary">
          {{ $t('owner.maintenance.retry') }}
        </button>
      </div>

      <!-- Request Cards -->
      <div v-else-if="requests.length > 0" class="divide-y divide-gray-100">
        <article
          v-for="request in requests"
          :key="request.id"
          class="p-4 sm:p-6 hover:bg-gray-50 transition-colors"
        >
          <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-3">
            <!-- Left: property + title + description -->
            <div class="flex-1 min-w-0">
              <!-- Property & Unit -->
              <div class="flex items-center gap-2 mb-1">
                <BuildingOfficeIcon class="h-4 w-4 text-gray-400 shrink-0" aria-hidden="true" />
                <span class="text-sm font-medium text-gray-700 truncate">
                  {{ request.property_name }}
                </span>
                <template v-if="request.unit">
                  <span class="text-gray-300" aria-hidden="true">&bull;</span>
                  <span class="text-sm text-gray-500">
                    {{ $t('owner.maintenance.card.unit') }}: {{ request.unit }}
                  </span>
                </template>
              </div>

              <!-- Title -->
              <h3 class="text-base font-semibold text-gray-900 mb-1">
                {{ request.title }}
              </h3>

              <!-- Description -->
              <p class="text-sm text-gray-600 line-clamp-2">
                {{ request.description }}
              </p>

              <!-- Dates row -->
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 mt-2">
                <span class="inline-flex items-center gap-1 text-xs text-gray-500">
                  <CalendarIcon class="h-3.5 w-3.5" aria-hidden="true" />
                  {{ $t('owner.maintenance.card.date') }}: {{ formatDate(request.created_at) }}
                </span>
                <span
                  v-if="request.scheduled_date"
                  class="inline-flex items-center gap-1 text-xs text-gray-500"
                >
                  <CalendarDaysIcon class="h-3.5 w-3.5" aria-hidden="true" />
                  {{ $t('owner.maintenance.card.scheduledDate') }}: {{ formatDate(request.scheduled_date) }}
                </span>
                <span
                  v-if="request.completed_date"
                  class="inline-flex items-center gap-1 text-xs text-green-600"
                >
                  <CheckCircleIcon class="h-3.5 w-3.5" aria-hidden="true" />
                  {{ $t('owner.maintenance.card.completedDate') }}: {{ formatDate(request.completed_date) }}
                </span>
                <span
                  v-if="request.vendor_name"
                  class="inline-flex items-center gap-1 text-xs text-gray-500"
                >
                  <UserIcon class="h-3.5 w-3.5" aria-hidden="true" />
                  {{ $t('owner.maintenance.card.vendor') }}: {{ request.vendor_name }}
                </span>
              </div>
            </div>

            <!-- Right: badges -->
            <div class="flex sm:flex-col items-start sm:items-end gap-2 shrink-0">
              <!-- Status Badge -->
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="statusBadgeClass(request.status)"
              >
                {{ $t(`owner.maintenance.status.${request.status}`) }}
              </span>

              <!-- Priority Badge -->
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="priorityBadgeClass(request.priority)"
              >
                {{ $t(`owner.maintenance.priority.${request.priority}`) }}
              </span>
            </div>
          </div>
        </article>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-16">
        <WrenchScrewdriverIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ hasActiveFilters ? $t('owner.maintenance.emptyFiltered') : $t('owner.maintenance.empty') }}
        </h3>
        <p class="text-sm text-gray-500">
          {{ $t('owner.maintenance.emptyDescription') }}
        </p>
        <button
          v-if="hasActiveFilters"
          @click="clearFilters"
          class="mt-4 btn-outline"
        >
          {{ $t('owner.maintenance.filters.clearFilters') }}
        </button>
      </div>

      <!-- Pagination -->
      <div v-if="requests.length > 0 && totalCount > pageSize" class="px-6 py-4 border-t border-gray-200">
        <div class="flex items-center justify-between">
          <p class="text-sm text-gray-500">
            {{ $t('owner.maintenance.pagination.showing', {
              from: (currentPage - 1) * pageSize + 1,
              to: Math.min(currentPage * pageSize, totalCount),
              total: totalCount
            }) }}
          </p>
          <div class="flex gap-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.maintenance.pagination.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.maintenance.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  WrenchScrewdriverIcon,
  BuildingOfficeIcon,
  ClockIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  CalendarIcon,
  CalendarDaysIcon,
  UserIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { ownerPortalService } from '@/services/ownerPortalService'
import { useSSE } from '@/composables/useSSE'
import type { MaintenanceRequest, MaintenanceStatus, MaintenancePriority, MaintenanceFilters } from '@/types/ownerPortal'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// ---- State ----------------------------------------------------------------

const requests = ref<MaintenanceRequest[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const currentPage = ref(1)
const pageSize = 20
const totalCount = ref(0)

const filters = ref<MaintenanceFilters>({
  status: (route.query.status as MaintenanceStatus) || '',
  property_id: (route.query.property_id as string) || '',
  start_date: (route.query.start_date as string) || '',
  end_date: (route.query.end_date as string) || ''
})

// ---- Computed -------------------------------------------------------------

const totalPages = computed(() => Math.ceil(totalCount.value / pageSize))

const pendingCount = computed(() =>
  requests.value.filter(r => r.status === 'pending').length
)

const inProgressCount = computed(() =>
  requests.value.filter(r => r.status === 'in_progress').length
)

const completedCount = computed(() =>
  requests.value.filter(r => r.status === 'completed').length
)

const hasActiveFilters = computed(() =>
  Boolean(filters.value.status || filters.value.property_id || filters.value.start_date || filters.value.end_date)
)

const uniqueProperties = computed(() => {
  const seen = new Set<string>()
  const result: Array<{ id: string; name: string }> = []
  for (const r of requests.value) {
    if (!seen.has(r.property_id)) {
      seen.add(r.property_id)
      result.push({ id: r.property_id, name: r.property_name })
    }
  }
  return result
})

// ---- Badge helpers --------------------------------------------------------

const statusBadgeClass = (status: MaintenanceStatus | string): string => {
  const map: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-indigo-100 text-indigo-800',
    assessing: 'bg-purple-100 text-purple-800',
    approved: 'bg-teal-100 text-teal-800',
    rejected: 'bg-red-100 text-red-800',
    in_progress: 'bg-orange-100 text-orange-800',
    completed: 'bg-green-100 text-green-800',
    cancelled: 'bg-gray-100 text-gray-600'
  }
  return map[status] ?? 'bg-gray-100 text-gray-800'
}

const priorityBadgeClass = (priority: MaintenancePriority): string => {
  const map: Record<MaintenancePriority, string> = {
    low: 'bg-blue-50 text-blue-700',
    medium: 'bg-indigo-50 text-indigo-700',
    high: 'bg-red-100 text-red-700',
    urgent: 'bg-red-200 text-red-900'
  }
  return map[priority] ?? 'bg-gray-100 text-gray-800'
}

// ---- Date formatting -------------------------------------------------------

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

// ---- Data loading ----------------------------------------------------------

const loadMaintenance = async () => {
  loading.value = true
  error.value = null

  try {
    const params: MaintenanceFilters = {
      page: currentPage.value,
      limit: pageSize
    }

    if (filters.value.status) params.status = filters.value.status as MaintenanceStatus
    if (filters.value.property_id) params.property_id = filters.value.property_id
    if (filters.value.start_date) params.start_date = filters.value.start_date
    if (filters.value.end_date) params.end_date = filters.value.end_date

    const response = await ownerPortalService.getMyMaintenance(params)
    // Response is PaginatedResponse: { data: [...], pagination: {...} }
    requests.value = Array.isArray(response) ? response : (response.data ?? [])
    totalCount.value = Array.isArray(response) ? response.length : (response.pagination?.total ?? requests.value.length)
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('owner.maintenance.error')
  } finally {
    loading.value = false
  }
}

// ---- Filter & pagination actions ------------------------------------------

const applyFilters = async () => {
  currentPage.value = 1
  await loadMaintenance()

  router.push({
    query: {
      ...route.query,
      status: filters.value.status || undefined,
      property_id: filters.value.property_id || undefined,
      start_date: filters.value.start_date || undefined,
      end_date: filters.value.end_date || undefined
    }
  })
}

const clearFilters = async () => {
  filters.value = { status: '', property_id: '', start_date: '', end_date: '' }
  currentPage.value = 1
  await loadMaintenance()
  router.push({ query: {} })
}

const nextPage = async () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    await loadMaintenance()
  }
}

const previousPage = async () => {
  if (currentPage.value > 1) {
    currentPage.value--
    await loadMaintenance()
  }
}

// ---- SSE: auto-refresh on maintenance updates -----------------------------

useSSE({
  endpoint: 'owner-dashboard',
  events: ['maintenance-update'],
  onEvent: () => loadMaintenance(),
})

// ---- Lifecycle -------------------------------------------------------------

onMounted(async () => {
  await loadMaintenance()
})

// Sync filter changes driven by external navigation (e.g., dashboard link with ?status=pending)
watch(
  () => route.query.status,
  (newStatus) => {
    if (newStatus !== filters.value.status) {
      filters.value.status = (newStatus as MaintenanceStatus) || ''
      loadMaintenance()
    }
  },
  { immediate: false }
)
</script>
