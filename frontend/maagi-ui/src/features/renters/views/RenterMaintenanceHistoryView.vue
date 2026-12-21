<template>
  <div class="renter-maintenance-history min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-2xl font-bold text-gray-900">
                {{ $t('renter.maintenance.maintenanceHistory') }}
              </h1>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('renter.maintenance.history.subtitle') }}
              </p>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Back to Dashboard -->
              <router-link
                :to="{ name: 'renter-maintenance' }"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <ArrowLeftIcon class="h-4 w-4 mr-2" />
                {{ $t('common.navigation.back') }}
              </router-link>
              
              <!-- Create Request Button -->
              <button
                @click="showRequestForm"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <PlusIcon class="h-4 w-4 mr-2" />
                {{ $t('renter.maintenance.submitRequest') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- Filters and Search -->
      <div class="bg-white shadow rounded-lg p-6 mb-6">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Status Filter -->
          <div>
            <label for="status-filter" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('renter.maintenance.status.title') }}
            </label>
            <select
              id="status-filter"
              v-model="filters.status"
              class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
            >
              <option value="">{{ $t('common.filters.allStatuses') }}</option>
              <option value="submitted">{{ $t('renter.maintenance.status.submitted') }}</option>
              <option value="assigned">{{ $t('renter.maintenance.status.assigned') }}</option>
              <option value="in_progress">{{ $t('renter.maintenance.status.in_progress') }}</option>
              <option value="completed">{{ $t('renter.maintenance.status.completed') }}</option>
            </select>
          </div>

          <!-- Category Filter -->
          <div>
            <label for="category-filter" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('renter.maintenance.form.category') }}
            </label>
            <select
              id="category-filter"
              v-model="filters.category"
              class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
            >
              <option value="">{{ $t('common.filters.allCategories') }}</option>
              <option value="plumbing">{{ $t('renter.maintenance.categories.plumbing') }}</option>
              <option value="electrical">{{ $t('renter.maintenance.categories.electrical') }}</option>
              <option value="hvac">{{ $t('renter.maintenance.categories.hvac') }}</option>
              <option value="general">{{ $t('renter.maintenance.categories.general') }}</option>
            </select>
          </div>

          <!-- Date Range -->
          <div>
            <label for="date-from" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('renter.maintenance.history.dateFrom') }}
            </label>
            <input
              id="date-from"
              v-model="filters.date_from"
              type="date"
              class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
            />
          </div>

          <div>
            <label for="date-to" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('renter.maintenance.history.dateTo') }}
            </label>
            <input
              id="date-to"
              v-model="filters.date_to"
              type="date"
              class="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
            />
          </div>
        </div>

        <!-- Search -->
        <div class="mt-4">
          <label for="search" class="block text-sm font-medium text-gray-700 mb-2">
            {{ $t('common.search.placeholder') }}
          </label>
          <div class="relative">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
            <input
              id="search"
              v-model="searchQuery"
              type="text"
              :placeholder="$t('renter.maintenance.searchPlaceholder')"
              class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
            />
          </div>
        </div>

        <!-- Filter Actions -->
        <div class="flex items-center justify-between mt-4">
          <button
            @click="clearFilters"
            class="text-sm text-gray-600 hover:text-gray-900"
          >
            {{ $t('common.filters.clear') }}
          </button>
          <button
            @click="applyFilters"
            class="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            {{ $t('common.filters.apply') }}
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="state.loading" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
          <span class="text-gray-600">{{ $t('common.loading') }}</span>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="state.error" class="bg-red-50 border border-red-200 rounded-md p-4 mb-6">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">
              {{ $t('errors.loadingError') }}
            </h3>
            <p class="mt-1 text-sm text-red-700">{{ state.error.message }}</p>
          </div>
        </div>
      </div>

      <!-- Requests List -->
      <div v-else class="space-y-4">
        <!-- No Requests -->
        <div v-if="filteredRequests.length === 0" class="bg-white shadow rounded-lg p-8 text-center">
          <DocumentIcon class="mx-auto h-12 w-12 text-gray-400 mb-4" />
          <h3 class="text-lg font-medium text-gray-900 mb-2">
            {{ $t('renter.maintenance.history.noRequests') }}
          </h3>
          <p class="text-sm text-gray-500 mb-4">
            {{ $t('renter.maintenance.history.noRequestsDesc') }}
          </p>
          <button
            @click="showRequestForm"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            {{ $t('renter.maintenance.submitRequest') }}
          </button>
        </div>

        <!-- Request Cards -->
        <div v-else class="space-y-4">
          <MaintenanceRequestCard
            v-for="request in paginatedRequests"
            :key="request.id"
            :request="request"
            @view-details="viewRequestDetails"
            @contact-support="startCommunication"
            @edit-request="editRequest"
            @cancel-request="cancelRequest"
            @rate-request="rateRequest"
          />
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6 rounded-lg shadow">
          <div class="flex-1 flex justify-between sm:hidden">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('pagination.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage === totalPages"
              class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('pagination.next') }}
            </button>
          </div>
          <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
            <div>
              <p class="text-sm text-gray-700">
                {{ $t('renter.maintenance.history.showing', { 
                  start: (currentPage - 1) * itemsPerPage + 1,
                  end: Math.min(currentPage * itemsPerPage, filteredRequests.length),
                  total: filteredRequests.length
                }) }}
              </p>
            </div>
            <div>
              <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                <button
                  @click="previousPage"
                  :disabled="currentPage === 1"
                  class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                
                <button
                  v-for="page in visiblePages"
                  :key="page"
                  @click="goToPage(page)"
                  :class="[
                    'relative inline-flex items-center px-4 py-2 border text-sm font-medium',
                    page === currentPage
                      ? 'z-10 bg-blue-50 border-blue-500 text-blue-600'
                      : 'bg-white border-gray-300 text-gray-500 hover:bg-gray-50'
                  ]"
                >
                  {{ page }}
                </button>
                
                <button
                  @click="nextPage"
                  :disabled="currentPage === totalPages"
                  class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </nav>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Maintenance Request Form Modal -->
    <MaintenanceRequestFormModal
      v-if="state.request_form_visible"
      @close="hideRequestForm"
      @success="handleRequestCreated"
    />

    <!-- Request Details Modal -->
    <MaintenanceRequestDetailsModal
      v-if="selectedRequest"
      :request="selectedRequest"
      @close="selectedRequest = null"
      @updated="handleRequestUpdated"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeftIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ExclamationTriangleIcon,
  DocumentIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import { useMaintenance } from '../composables/useMaintenance'
import type { MaintenanceRequest, MaintenanceRequestFilters } from '@/types/maintenance'

// Components (to be created)
import MaintenanceRequestCard from '../components/maintenance/MaintenanceRequestCard.vue'
import MaintenanceRequestFormModal from '../components/maintenance/MaintenanceRequestFormModal.vue'
import MaintenanceRequestDetailsModal from '../components/maintenance/MaintenanceRequestDetailsModal.vue'

const { t } = useI18n()

// Maintenance composable
const {
  state,
  showRequestForm,
  hideRequestForm,
  fetchMaintenanceRequests
} = useMaintenance()

// Local state
const selectedRequest = ref<MaintenanceRequest | null>(null)
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = ref(10)

const filters = ref<MaintenanceRequestFilters>({
  status: [],
  category: [],
  date_from: '',
  date_to: ''
})

// Computed properties
const filteredRequests = computed(() => {
  let filtered = [...state.requests]
  
  // Apply filters
  if (filters.value.status?.length) {
    filtered = filtered.filter(r => filters.value.status!.includes(r.status))
  }
  
  if (filters.value.category?.length) {
    filtered = filtered.filter(r => filters.value.category!.includes(r.category))
  }
  
  if (filters.value.date_from) {
    filtered = filtered.filter(r => new Date(r.reportedDate) >= new Date(filters.value.date_from!))
  }
  
  if (filters.value.date_to) {
    filtered = filtered.filter(r => new Date(r.reportedDate) <= new Date(filters.value.date_to!))
  }
  
  // Apply search
  if (searchQuery.value.trim()) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(r =>
      matchesSearch(r.title, query) ||
      matchesSearch(r.description, query) ||
      matchesSearch(r.location, query)
    )
  }
  
  return filtered.sort((a, b) => new Date(b.reportedDate).getTime() - new Date(a.reportedDate).getTime())
})

const totalPages = computed(() => {
  return Math.ceil(filteredRequests.value.length / itemsPerPage.value)
})

const paginatedRequests = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredRequests.value.slice(start, end)
})

const visiblePages = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    if (current <= 4) {
      for (let i = 1; i <= 5; i++) {
        pages.push(i)
      }
      pages.push('...', total)
    } else if (current >= total - 3) {
      pages.push(1, '...')
      for (let i = total - 4; i <= total; i++) {
        pages.push(i)
      }
    } else {
      pages.push(1, '...')
      for (let i = current - 1; i <= current + 1; i++) {
        pages.push(i)
      }
      pages.push('...', total)
    }
  }
  
  return pages
})

// Methods
const viewRequestDetails = (request: MaintenanceRequest) => {
  selectedRequest.value = request
}

const startCommunication = (request: MaintenanceRequest) => {
  // Implementation for communication modal
}

const editRequest = (request: MaintenanceRequest) => {
  // Implementation for editing request
}

const cancelRequest = (request: MaintenanceRequest) => {
  // Implementation for canceling request
}

const rateRequest = (request: MaintenanceRequest) => {
  // Implementation for rating request
}

const handleRequestCreated = (request: MaintenanceRequest) => {
  hideRequestForm()
  // Refresh the list
  applyFilters()
}

const handleRequestUpdated = (request: MaintenanceRequest) => {
  // Refresh the list
  applyFilters()
}

const clearFilters = () => {
  filters.value = {
    status: [],
    category: [],
    date_from: '',
    date_to: ''
  }
  searchQuery.value = ''
  currentPage.value = 1
  applyFilters()
}

const applyFilters = () => {
  currentPage.value = 1
  fetchMaintenanceRequests(filters.value)
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

const goToPage = (page: number | string) => {
  if (typeof page === 'number' && page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

// Watch for filter changes
watch(
  () => [filters.value, searchQuery.value],
  () => {
    currentPage.value = 1
  },
  { deep: true }
)

onMounted(() => {
  // Data is automatically loaded by the composable
})
</script>

<style scoped>
.renter-maintenance-history {
  font-family: 'Inter', sans-serif;
}

/* Loading animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .max-w-7xl {
    padding-left: 1rem;
    padding-right: 1rem;
  }
  
  .grid-cols-1.md\:grid-cols-2.lg\:grid-cols-4 {
    grid-template-columns: repeat(1, minmax(0, 1fr));
  }
}

/* Form styling */
select:focus,
input:focus {
  outline: 2px solid #3b82f6;
  outline-offset: 2px;
}

/* Pagination styling */
nav button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

/* Card hover effects */
.space-y-4 > * {
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.space-y-4 > *:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}
</style>