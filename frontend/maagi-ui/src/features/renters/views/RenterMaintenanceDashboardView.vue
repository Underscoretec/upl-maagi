<template>
  <div class="renter-maintenance-dashboard min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-2xl font-bold text-gray-900">
                {{ $t('renter.maintenance.overview') }}
              </h1>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('renter.maintenance.dashboard.subtitle') }}
              </p>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Emergency Contact Button -->
              <button
                @click="showEmergencyContacts = true"
                class="inline-flex items-center px-3 py-2 border border-red-300 shadow-sm text-sm leading-4 font-medium rounded-md text-red-700 bg-red-50 hover:bg-red-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
              >
                <PhoneIcon class="h-4 w-4 mr-2" />
                {{ $t('renter.emergency.title') }}
              </button>
              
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
            <div class="mt-3">
              <button
                @click="refreshMaintenanceData"
                class="inline-flex items-center px-3 py-1 border border-transparent text-xs font-medium rounded text-red-700 bg-red-100 hover:bg-red-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
              >
                {{ $t('actions.retry') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Dashboard Content -->
      <div v-else class="space-y-6">
        <!-- Quick Stats -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Active Requests -->
          <div class="bg-white overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <WrenchScrewdriverIcon class="h-6 w-6 text-blue-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('renter.maintenance.activeRequests') }}
                    </dt>
                    <dd class="text-lg font-medium text-gray-900">
                      {{ pendingRequests.length + inProgressRequests.length }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- Completed This Month -->
          <div class="bg-white overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <CheckCircleIcon class="h-6 w-6 text-green-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('renter.maintenance.completedThisMonth') }}
                    </dt>
                    <dd class="text-lg font-medium text-gray-900">
                      {{ state.maintenance_stats?.completed_requests || 0 }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- Average Response Time -->
          <div class="bg-white overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ClockIcon class="h-6 w-6 text-yellow-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('renter.maintenance.avgResponseTime') }}
                    </dt>
                    <dd class="text-lg font-medium text-gray-900">
                      {{ formatResponseTime(state.maintenance_stats?.average_completion_time || 0) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- Satisfaction Rating -->
          <div class="bg-white overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <StarIcon class="h-6 w-6 text-purple-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('renter.maintenance.avgRating') }}
                    </dt>
                    <dd class="text-lg font-medium text-gray-900">
                      {{ formatRating(averageRating) }}/5
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="bg-white shadow rounded-lg p-6">
          <h3 class="text-lg leading-6 font-medium text-gray-900 mb-4">
            {{ $t('renter.sections.quickActions') }}
          </h3>
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <button
              @click="showRequestForm"
              class="relative group bg-gradient-to-r from-blue-500 to-blue-600 p-6 rounded-lg text-white hover:from-blue-600 hover:to-blue-700 transition-all duration-200"
            >
              <PlusIcon class="h-8 w-8 mb-2" />
              <h4 class="text-base font-medium">{{ $t('renter.maintenance.submitRequest') }}</h4>
              <p class="text-sm text-blue-100 mt-1">{{ $t('renter.maintenance.submitRequestDesc') }}</p>
            </button>

            <button
              @click="navigateToHistory"
              class="relative group bg-gradient-to-r from-gray-500 to-gray-600 p-6 rounded-lg text-white hover:from-gray-600 hover:to-gray-700 transition-all duration-200"
            >
              <ClockIcon class="h-8 w-8 mb-2" />
              <h4 class="text-base font-medium">{{ $t('renter.maintenance.myRequests') }}</h4>
              <p class="text-sm text-gray-100 mt-1">{{ $t('renter.maintenance.viewHistory') }}</p>
            </button>

            <button
              @click="showEmergencyContacts = true"
              class="relative group bg-gradient-to-r from-red-500 to-red-600 p-6 rounded-lg text-white hover:from-red-600 hover:to-red-700 transition-all duration-200"
            >
              <PhoneIcon class="h-8 w-8 mb-2" />
              <h4 class="text-base font-medium">{{ $t('renter.emergency.title') }}</h4>
              <p class="text-sm text-red-100 mt-1">{{ $t('renter.emergency.contactsDesc') }}</p>
            </button>

            <button
              @click="showStatusTracker = true"
              class="relative group bg-gradient-to-r from-green-500 to-green-600 p-6 rounded-lg text-white hover:from-green-600 hover:to-green-700 transition-all duration-200"
            >
              <DocumentMagnifyingGlassIcon class="h-8 w-8 mb-2" />
              <h4 class="text-base font-medium">{{ $t('renter.maintenance.trackStatus') }}</h4>
              <p class="text-sm text-green-100 mt-1">{{ $t('renter.maintenance.trackDesc') }}</p>
            </button>
          </div>
        </div>

        <!-- Current Requests -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Pending Requests -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('renter.maintenance.pendingRequests') }}
              </h3>
            </div>
            <div class="p-6">
              <div v-if="pendingRequests.length === 0" class="text-center py-8">
                <CheckCircleIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renter.maintenance.noPending') }}</h3>
                <p class="mt-1 text-sm text-gray-500">{{ $t('renter.maintenance.noPendingDesc') }}</p>
              </div>
              <div v-else class="space-y-4">
                <MaintenanceRequestCard
                  v-for="request in pendingRequests.slice(0, 3)"
                  :key="request.id"
                  :request="request"
                  @view-details="viewRequestDetails"
                  @contact-support="startCommunication"
                />
                <div v-if="pendingRequests.length > 3" class="text-center">
                  <button
                    @click="navigateToHistory"
                    class="text-blue-600 hover:text-blue-500 text-sm font-medium"
                  >
                    {{ $t('renter.maintenance.viewAll', { count: pendingRequests.length - 3 }) }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- In Progress Requests -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('renter.maintenance.inProgressRequests') }}
              </h3>
            </div>
            <div class="p-6">
              <div v-if="inProgressRequests.length === 0" class="text-center py-8">
                <WrenchScrewdriverIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renter.maintenance.noInProgress') }}</h3>
                <p class="mt-1 text-sm text-gray-500">{{ $t('renter.maintenance.noInProgressDesc') }}</p>
              </div>
              <div v-else class="space-y-4">
                <MaintenanceRequestCard
                  v-for="request in inProgressRequests.slice(0, 3)"
                  :key="request.id"
                  :request="request"
                  @view-details="viewRequestDetails"
                  @contact-support="startCommunication"
                />
                <div v-if="inProgressRequests.length > 3" class="text-center">
                  <button
                    @click="navigateToHistory"
                    class="text-blue-600 hover:text-blue-500 text-sm font-medium"
                  >
                    {{ $t('renter.maintenance.viewAll', { count: inProgressRequests.length - 3 }) }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Activity & Stats -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Recent Activity -->
          <div class="lg:col-span-2 bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('renter.maintenance.recentActivity') }}
              </h3>
            </div>
            <div class="p-6">
              <div v-if="recentRequests.length === 0" class="text-center py-8">
                <DocumentIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('renter.maintenance.noRecentActivity') }}</h3>
                <p class="mt-1 text-sm text-gray-500">{{ $t('renter.maintenance.noRecentActivityDesc') }}</p>
              </div>
              <div v-else class="flow-root">
                <ul role="list" class="-mb-8">
                  <li v-for="(request, index) in recentRequests.slice(0, 5)" :key="request.id">
                    <div class="relative pb-8" :class="{ 'pb-0': index === recentRequests.slice(0, 5).length - 1 }">
                      <span
                        v-if="index !== recentRequests.slice(0, 5).length - 1"
                        class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                        aria-hidden="true"
                      />
                      <div class="relative flex space-x-3">
                        <div>
                          <span class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white" :class="getStatusColor(request.status)">
                            <component :is="getStatusIcon(request.status)" class="h-5 w-5 text-white" />
                          </span>
                        </div>
                        <div class="min-w-0 flex-1 pt-1.5 flex justify-between space-x-4">
                          <div>
                            <p class="text-sm text-gray-500">
                              <button
                                @click="viewRequestDetails(request)"
                                class="font-medium text-gray-900 hover:text-blue-600"
                              >
                                {{ request.title }}
                              </button>
                              <span class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="getStatusBadgeClass(request.status)">
                                {{ $t(`renter.maintenance.status.${request.status}`) }}
                              </span>
                            </p>
                            <p class="mt-0.5 text-sm text-gray-500">{{ request.category }} • {{ request.location }}</p>
                          </div>
                          <div class="text-right text-sm whitespace-nowrap text-gray-500">
                            <time :datetime="request.reportedDate">{{ formatRelativeTime(request.reportedDate) }}</time>
                          </div>
                        </div>
                      </div>
                    </div>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <!-- Statistics -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('renter.maintenance.statistics') }}
              </h3>
            </div>
            <div class="p-6">
              <div v-if="state.maintenance_stats">
                <!-- Requests by Category Chart -->
                <div class="mb-6">
                  <h4 class="text-sm font-medium text-gray-900 mb-3">{{ $t('renter.maintenance.requestsByCategory') }}</h4>
                  <div class="space-y-2">
                    <div v-for="category in requestsByCategory.slice(0, 5)" :key="category.category" class="flex items-center justify-between">
                      <span class="text-sm text-gray-600 capitalize">{{ $t(`renter.maintenance.categories.${category.category}`) }}</span>
                      <div class="flex items-center space-x-2">
                        <div class="w-16 bg-gray-200 rounded-full h-2">
                          <div
                            class="bg-blue-600 h-2 rounded-full"
                            :style="{ width: `${category.percentage}%` }"
                          ></div>
                        </div>
                        <span class="text-xs text-gray-500 w-8">{{ category.count }}</span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Total Requests -->
                <div class="border-t border-gray-200 pt-4">
                  <dl class="grid grid-cols-1 gap-x-4 gap-y-3">
                    <div>
                      <dt class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.totalRequests') }}</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ state.maintenance_stats.total_requests }}</dd>
                    </div>
                    <div>
                      <dt class="text-sm font-medium text-gray-500">{{ $t('renter.maintenance.satisfaction') }}</dt>
                      <dd class="mt-1 text-sm text-gray-900">{{ formatRating(state.maintenance_stats.satisfaction_rating) }}/5</dd>
                    </div>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Emergency Contacts Modal -->
    <EmergencyContactsModal
      v-if="showEmergencyContacts"
      :contacts="state.emergency_contacts"
      @close="showEmergencyContacts = false"
    />

    <!-- Maintenance Request Form Modal -->
    <MaintenanceRequestFormModal
      v-if="state.request_form_visible"
      @close="hideRequestForm"
      @success="handleRequestCreated"
    />

    <!-- Status Tracker Modal -->
    <StatusTrackerModal
      v-if="showStatusTracker"
      :requests="state.requests"
      @close="showStatusTracker = false"
      @view-details="viewRequestDetails"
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
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  PlusIcon,
  PhoneIcon,
  WrenchScrewdriverIcon,
  CheckCircleIcon,
  ClockIcon,
  StarIcon,
  ExclamationTriangleIcon,
  DocumentIcon,
  DocumentMagnifyingGlassIcon
} from '@heroicons/vue/24/outline'
import { 
  CheckCircleIcon as CheckCircleSolidIcon,
  ClockIcon as ClockSolidIcon,
  WrenchScrewdriverIcon as WrenchSolidIcon,
  ExclamationTriangleIcon as ExclamationSolidIcon
} from '@heroicons/vue/24/solid'
import { useMaintenance } from '../composables/useMaintenance'
import type { MaintenanceRequest } from '@/types/maintenance'

// Components (will be created in the next step)
import MaintenanceRequestCard from '../components/maintenance/MaintenanceRequestCard.vue'
import EmergencyContactsModal from '../components/maintenance/EmergencyContactsModal.vue'
import MaintenanceRequestFormModal from '../components/maintenance/MaintenanceRequestFormModal.vue'
import StatusTrackerModal from '../components/maintenance/StatusTrackerModal.vue'
import MaintenanceRequestDetailsModal from '../components/maintenance/MaintenanceRequestDetailsModal.vue'

const { t } = useI18n()
const router = useRouter()

// Maintenance composable
const {
  state,
  pendingRequests,
  inProgressRequests,
  recentRequests,
  requestsByCategory,
  averageRating,
  showRequestForm,
  hideRequestForm,
  refreshMaintenanceData
} = useMaintenance()

// Local state
const showEmergencyContacts = ref(false)
const showStatusTracker = ref(false)
const selectedRequest = ref<MaintenanceRequest | null>(null)

// Methods
const viewRequestDetails = (request: MaintenanceRequest) => {
  selectedRequest.value = request
}


const navigateToHistory = () => {
  router.push('/renter/maintenance/history')
}

const handleRequestCreated = (request: MaintenanceRequest) => {
  hideRequestForm()
  // The composable will automatically update the state
}

const handleRequestUpdated = (request: MaintenanceRequest) => {
  // The composable will automatically update the state
}


const formatResponseTime = (hours: number): string => {
  if (hours < 24) {
    return `${hours}h`
  } else {
    const days = Math.floor(hours / 24)
    return `${days}d`
  }
}

const formatRating = (rating: number): string => {
  return rating > 0 ? rating.toFixed(1) : '0.0'
}

const formatRelativeTime = (dateString: string | null | undefined): string => {
  if (!dateString) return '-'
  const date = new Date(dateString)
  if (isNaN(date.getTime())) return '-'

  const now = new Date()
  const diffInHours = (now.getTime() - date.getTime()) / (1000 * 60 * 60)

  if (diffInHours < 1) {
    return t('time.justNow')
  } else if (diffInHours < 24) {
    return t('time.hoursAgo', { hours: Math.floor(diffInHours) })
  } else {
    const days = Math.floor(diffInHours / 24)
    return t('time.daysAgo', { days })
  }
}

const getStatusColor = (status: string): string => {
  // Aligned with backend MaintenanceRequestStatus enum
  const colors: Record<string, string> = {
    submitted: 'bg-blue-500',
    reviewing: 'bg-yellow-500',
    assessing: 'bg-yellow-600',
    approved: 'bg-indigo-500',
    rejected: 'bg-red-500',
    assigned: 'bg-orange-500',
    scheduled: 'bg-cyan-500',
    in_progress: 'bg-purple-500',
    on_hold: 'bg-amber-500',
    follow_up: 'bg-teal-500',
    completed: 'bg-green-500',
    cancelled: 'bg-gray-500'
  }
  return colors[status] || 'bg-gray-500'
}

const getStatusIcon = (status: string) => {
  // Aligned with backend MaintenanceRequestStatus enum
  const icons: Record<string, typeof ClockSolidIcon> = {
    submitted: ClockSolidIcon,
    reviewing: ClockSolidIcon,
    assessing: ClockSolidIcon,
    approved: CheckCircleSolidIcon,
    rejected: ExclamationSolidIcon,
    assigned: WrenchSolidIcon,
    scheduled: ClockSolidIcon,
    in_progress: WrenchSolidIcon,
    on_hold: ExclamationSolidIcon,
    follow_up: ClockSolidIcon,
    completed: CheckCircleSolidIcon,
    cancelled: ExclamationSolidIcon
  }
  return icons[status] || ClockSolidIcon
}

const getStatusBadgeClass = (status: string): string => {
  // Aligned with backend MaintenanceRequestStatus enum
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    reviewing: 'bg-yellow-100 text-yellow-800',
    assessing: 'bg-yellow-100 text-yellow-800',
    approved: 'bg-indigo-100 text-indigo-800',
    rejected: 'bg-red-100 text-red-800',
    assigned: 'bg-orange-100 text-orange-800',
    scheduled: 'bg-cyan-100 text-cyan-800',
    in_progress: 'bg-purple-100 text-purple-800',
    on_hold: 'bg-amber-100 text-amber-800',
    follow_up: 'bg-teal-100 text-teal-800',
    completed: 'bg-green-100 text-green-800',
    cancelled: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

onMounted(() => {
  // Data is automatically loaded by the composable
})
</script>

<style scoped>
.renter-maintenance-dashboard {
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

/* Gradient animations */
.bg-gradient-to-r {
  background-image: linear-gradient(to right, var(--tw-gradient-stops));
}

/* Hover effects */
.group:hover .transform {
  transform: scale(1.05);
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .max-w-7xl {
    padding-left: 1rem;
    padding-right: 1rem;
  }
  
  .grid-cols-1.sm\:grid-cols-2.lg\:grid-cols-4 {
    grid-template-columns: repeat(1, minmax(0, 1fr));
  }
  
  .lg\:col-span-2 {
    grid-column: span 1 / span 1;
  }
}

/* Accessibility improvements */
button:focus {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
</style>