<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">{{ $t('common.nav.maintenanceRequests') }}</h1>
      <p class="mt-2 text-gray-600">{{ $t('maintenance.listDescription', 'View and manage your maintenance requests') }}</p>
    </div>

    <!-- Action Bar -->
    <div class="mb-6 flex justify-between items-center">
      <div class="flex space-x-4">
        <!-- Status Filter - aligned with backend MaintenanceRequestStatus -->
        <select
          v-model="filters.status"
          @change="fetchMaintenanceRequests"
          class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
        >
          <option value="">{{ $t('maintenance.filters.allStatus', 'All Status') }}</option>
          <optgroup :label="$t('maintenance.statusGroup.active', 'Active')">
            <option value="submitted">{{ $t('maintenance.status.submitted', 'Submitted') }}</option>
            <option value="reviewing">{{ $t('maintenance.status.reviewing', 'Reviewing') }}</option>
            <option value="assessing">{{ $t('maintenance.status.assessing', 'Assessing') }}</option>
            <option value="approved">{{ $t('maintenance.status.approved', 'Approved') }}</option>
            <option value="assigned">{{ $t('maintenance.status.assigned', 'Assigned') }}</option>
            <option value="scheduled">{{ $t('maintenance.status.scheduled', 'Scheduled') }}</option>
            <option value="in_progress">{{ $t('maintenance.status.in_progress', 'In Progress') }}</option>
            <option value="on_hold">{{ $t('maintenance.status.on_hold', 'On Hold') }}</option>
            <option value="follow_up">{{ $t('maintenance.status.follow_up', 'Follow Up') }}</option>
          </optgroup>
          <optgroup :label="$t('maintenance.statusGroup.closed', 'Closed')">
            <option value="completed">{{ $t('maintenance.status.completed', 'Completed') }}</option>
            <option value="cancelled">{{ $t('maintenance.status.cancelled', 'Cancelled') }}</option>
            <option value="rejected">{{ $t('maintenance.status.rejected', 'Rejected') }}</option>
          </optgroup>
        </select>

        <!-- Priority Filter -->
        <select
          v-model="filters.priority"
          @change="fetchMaintenanceRequests"
          class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
        >
          <option value="">All Priorities</option>
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
          <option value="urgent">Urgent</option>
        </select>
      </div>

      <!-- Property Selection -->
      <div v-if="userProperties.length > 1" class="mr-4">
        <select
          v-model="selectedPropertyId"
          @change="fetchMaintenanceRequests"
          class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
        >
          <option value="">All Properties</option>
          <option v-for="property in userProperties" :key="property.id" :value="property.id">
            {{ property.address || `Property ${property.id.slice(0, 8)}` }}
          </option>
        </select>
      </div>
      
      <router-link
        :to="{ name: 'renter-maintenance-request' }"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        <PlusIcon class="h-5 w-5 mr-2" />
        New Request
      </router-link>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4 mb-6">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading maintenance requests</h3>
          <p class="mt-1 text-sm text-red-700">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="maintenanceRequests.length === 0" class="text-center py-12">
      <ClipboardDocumentListIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900">{{ emptyStateTitle }}</h3>
      <p class="mt-1 text-sm text-gray-500">{{ emptyStateMessage }}</p>
      <div class="mt-6">
        <button
          v-if="hasActiveFilters"
          @click="clearFilters"
          class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md shadow-sm text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 mr-3"
        >
          Clear Filters
        </button>
        <router-link
          :to="{ name: 'renter-maintenance-request' }"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <PlusIcon class="h-5 w-5 mr-2" />
          {{ hasActiveFilters ? 'New Request' : 'Submit Your First Request' }}
        </router-link>
      </div>
    </div>

    <!-- Maintenance Requests List -->
    <div v-else class="bg-white shadow overflow-hidden sm:rounded-md">
      <ul class="divide-y divide-gray-200">
        <li v-for="request in maintenanceRequests" :key="request.id">
          <div class="px-4 py-4 sm:px-6 hover:bg-gray-50 cursor-pointer" @click="viewRequest(request)">
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <div class="flex items-center justify-between">
                  <p class="text-sm font-medium text-blue-600 truncate">
                    {{ request.title }}
                  </p>
                  <div class="ml-2 flex-shrink-0 flex">
                    <span
                      class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
                      :class="getStatusClass(request.status)"
                    >
                      {{ request.status }}
                    </span>
                  </div>
                </div>
                <div class="mt-2 sm:flex sm:justify-between">
                  <div class="sm:flex">
                    <p class="flex items-center text-sm text-gray-500">
                      <TagIcon class="flex-shrink-0 mr-1.5 h-5 w-5 text-gray-400" />
                      {{ getCategoryLabel(request.category) }}
                    </p>
                    <p class="mt-2 flex items-center text-sm text-gray-500 sm:mt-0 sm:ml-6">
                      <ExclamationCircleIcon 
                        class="flex-shrink-0 mr-1.5 h-5 w-5"
                        :class="getPriorityClass(request.priority)"
                      />
                      {{ getPriorityLabel(request.priority) }}
                    </p>
                  </div>
                  <div class="mt-2 flex items-center text-sm text-gray-500 sm:mt-0">
                    <CalendarIcon class="flex-shrink-0 mr-1.5 h-5 w-5 text-gray-400" />
                    <p>
                      {{ formatDate(request.requested_at || request.created_at) }}
                    </p>
                  </div>
                </div>
              </div>
              <ChevronRightIcon class="h-5 w-5 text-gray-400 ml-4" />
            </div>
          </div>
        </li>
      </ul>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="mt-6 flex items-center justify-between">
      <div class="flex-1 flex justify-between sm:hidden">
        <button
          @click="previousPage"
          :disabled="currentPage === 1"
          class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          Previous
        </button>
        <button
          @click="nextPage"
          :disabled="currentPage === totalPages"
          class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          Next
        </button>
      </div>
      <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
        <div>
          <p class="text-sm text-gray-700">
            Showing <span class="font-medium">{{ startItem }}</span> to
            <span class="font-medium">{{ endItem }}</span> of
            <span class="font-medium">{{ totalItems }}</span> results
          </p>
        </div>
        <div>
          <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage === totalPages"
              class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </nav>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  ChevronRightIcon,
  ChevronLeftIcon,
  CalendarIcon,
  TagIcon,
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  ClipboardDocumentListIcon
} from '@heroicons/vue/24/outline'
import { apiClient } from '@/services/apiClient'
import { renterMaintenanceApi } from '../services/maintenanceApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'

const router = useRouter()
const { t } = useI18n()

// State
const maintenanceRequests = ref<any[]>([])
const isLoading = ref(false)
const error = ref<string | null>(null)
const currentPage = ref(1)
const itemsPerPage = ref(10)
const totalItems = ref(0)
const userProperties = ref<any[]>([])
const selectedPropertyId = ref('')

// Filters
const filters = ref({
  status: '',
  priority: '',
  category: ''
})

// Fetch user properties for selection
async function fetchUserProperties() {
  try {
    const response = await apiClient.get('/users/me/properties')
    if (response.data.success && Array.isArray(response.data.data)) {
      userProperties.value = response.data.data
    }
  } catch (err: any) {
    console.log('Could not fetch user properties:', err.message)
    userProperties.value = []
  }
}

// Computed
const totalPages = computed(() => Math.ceil(totalItems.value / itemsPerPage.value))
const startItem = computed(() => (currentPage.value - 1) * itemsPerPage.value + 1)
const endItem = computed(() => Math.min(currentPage.value * itemsPerPage.value, totalItems.value))

// Check if any filters are active
const hasActiveFilters = computed(() => {
  return !!(filters.value.status || filters.value.priority || filters.value.category || selectedPropertyId.value)
})

// Dynamic empty state messages based on filters - using i18n for translations
const emptyStateTitle = computed(() => {
  if (hasActiveFilters.value) {
    return t('maintenance.emptyState.noMatchingRequests', 'No matching requests')
  }
  return t('maintenance.emptyState.noRequests', 'No maintenance requests')
})

const emptyStateMessage = computed(() => {
  if (filters.value.status) {
    const statusLabel = getStatusLabel(filters.value.status)
    return t('maintenance.emptyState.noRequestsWithStatus', { status: statusLabel }, `No maintenance requests with status "${statusLabel}" found.`)
  }
  if (filters.value.priority) {
    const priorityLabel = t(`maintenance.priorities.${filters.value.priority}`, filters.value.priority)
    return t('maintenance.emptyState.noRequestsWithPriority', { priority: priorityLabel }, `No ${priorityLabel} priority maintenance requests found.`)
  }
  if (hasActiveFilters.value) {
    return t('maintenance.emptyState.noMatchingFilters', 'No maintenance requests match your current filters.')
  }
  return t('maintenance.emptyState.noRequestsYet', "You haven't submitted any maintenance requests yet.")
})

function getStatusLabel(status: string): string {
  // Use i18n for status labels with fallback to formatted status
  return t(`maintenance.status.${status}`, formatStatusFallback(status))
}

function formatStatusFallback(status: string): string {
  // Convert snake_case to Title Case as fallback
  return status.split('_').map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(' ')
}

function clearFilters() {
  filters.value.status = ''
  filters.value.priority = ''
  filters.value.category = ''
  selectedPropertyId.value = ''
  currentPage.value = 1
  fetchMaintenanceRequests()
}

// Methods
async function fetchMaintenanceRequests() {
  isLoading.value = true
  error.value = null
  
  try {
    // GET /renters/me/maintenance is scoped to the signed-in renter server-side. It only filters by status, so
    // priority/category/property are applied here and the page is sliced locally.
    const { requests } = await renterMaintenanceApi.getMyMaintenanceRequests({
      limit: 100,
      ...(filters.value.status ? { status: [filters.value.status as any] } : {})
    })
    const matching = requests.filter(
      (r: any) =>
        (!filters.value.priority || r.priority === filters.value.priority) &&
        (!filters.value.category || r.category === filters.value.category) &&
        (!selectedPropertyId.value || r.property_id === selectedPropertyId.value)
    )
    totalItems.value = matching.length
    const start = (currentPage.value - 1) * itemsPerPage.value
    maintenanceRequests.value = matching.slice(start, start + itemsPerPage.value)
  } catch (err: any) {
    console.error('Error fetching maintenance requests:', err)
    error.value = apiErrorMessage(err, t, 'maintenance.loadFailed')
    maintenanceRequests.value = []
  } finally {
    isLoading.value = false
  }
}

function viewRequest(request: any) {
  router.push({
    name: 'renter-maintenance-detail',
    params: { id: request.id }
  })
}

function getStatusClass(status: string) {
  const statusClasses: Record<string, string> = {
    // Active statuses
    submitted: 'bg-yellow-100 text-yellow-800',
    reviewing: 'bg-blue-100 text-blue-800',
    assessing: 'bg-cyan-100 text-cyan-800',
    approved: 'bg-emerald-100 text-emerald-800',
    assigned: 'bg-purple-100 text-purple-800',
    scheduled: 'bg-violet-100 text-violet-800',
    in_progress: 'bg-indigo-100 text-indigo-800',
    on_hold: 'bg-orange-100 text-orange-800',
    follow_up: 'bg-amber-100 text-amber-800',
    // Terminal statuses
    completed: 'bg-green-100 text-green-800',
    cancelled: 'bg-red-100 text-red-800',
    rejected: 'bg-rose-100 text-rose-800'
  }
  return statusClasses[status] || 'bg-gray-100 text-gray-800'
}

function getPriorityClass(priority: string) {
  const priorityClasses: Record<string, string> = {
    low: 'text-green-400',
    medium: 'text-yellow-400',
    high: 'text-orange-400',
    urgent: 'text-red-400'
  }
  return priorityClasses[priority] || 'text-gray-400'
}

function getCategoryLabel(category: string) {
  return t(`maintenanceRequest.categories.${category}`, category)
}

function getPriorityLabel(priority: string) {
  return t(`maintenanceRequest.priorities.${priority}`, priority)
}

function formatDate(dateString: string | null | undefined) {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function previousPage() {
  if (currentPage.value > 1) {
    currentPage.value--
    fetchMaintenanceRequests()
  }
}

function nextPage() {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    fetchMaintenanceRequests()
  }
}

// Lifecycle
onMounted(async () => {
  await fetchUserProperties()
  fetchMaintenanceRequests()
})
</script>