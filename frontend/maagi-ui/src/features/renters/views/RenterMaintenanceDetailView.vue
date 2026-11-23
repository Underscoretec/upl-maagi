<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
    <!-- Header -->
    <div class="mb-8">
      <div class="flex items-center space-x-4 mb-4">
        <router-link
          :to="{ name: 'renter-dashboard', query: { tab: 'maintenance' } }"
          class="inline-flex items-center text-gray-500 hover:text-gray-700"
        >
          <ArrowLeftIcon class="h-5 w-5 mr-2" />
          {{ t('renter.maintenance.backToRequests', 'Back to Maintenance Requests') }}
        </router-link>
      </div>
      <h1 class="text-3xl font-bold text-gray-900">Maintenance Request Details</h1>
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
          <h3 class="text-sm font-medium text-red-800">Error loading maintenance request</h3>
          <p class="mt-1 text-sm text-red-700">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Request Details -->
    <div v-else-if="request" class="space-y-6">
      <!-- Status Banner -->
      <div class="bg-white shadow rounded-lg p-6">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-xl font-semibold text-gray-900">{{ request.title }}</h2>
            <p class="text-sm text-gray-500 mt-1">
              Request ID: {{ request.id }}
            </p>
          </div>
          <div class="flex items-center space-x-4">
            <span
              class="px-3 py-1 inline-flex text-sm font-medium rounded-full"
              :class="getStatusClass(request.status)"
            >
              {{ request.status }}
            </span>
            <span
              class="px-3 py-1 inline-flex text-sm font-medium rounded-full"
              :class="getPriorityClass(request.priority)"
            >
              {{ request.priority }} Priority
            </span>
          </div>
        </div>
      </div>

      <!-- Request Information -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Details -->
        <div class="bg-white shadow rounded-lg p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Request Details</h3>
          <dl class="space-y-4">
            <div>
              <dt class="text-sm font-medium text-gray-500">Description</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ request.description }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Category</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ getCategoryLabel(request.category) }}</dd>
            </div>
            <div v-if="request.location">
              <dt class="text-sm font-medium text-gray-500">Location</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ request.location }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Submitted</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDate(request.created_at) }}</dd>
            </div>
            <div v-if="request.updated_at !== request.created_at">
              <dt class="text-sm font-medium text-gray-500">Last Updated</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDate(request.updated_at) }}</dd>
            </div>
          </dl>
        </div>

        <!-- Contact Information -->
        <div class="bg-white shadow rounded-lg p-6">
          <h3 class="text-lg font-medium text-gray-900 mb-4">Contact Information</h3>
          <dl class="space-y-4" v-if="request.contact_info">
            <div>
              <dt class="text-sm font-medium text-gray-500">Name</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ request.contact_info.name }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Email</dt>
              <dd class="mt-1 text-sm text-gray-900">
                <a :href="`mailto:${request.contact_info.email}`" class="text-blue-600 hover:text-blue-500">
                  {{ request.contact_info.email }}
                </a>
              </dd>
            </div>
            <div v-if="request.contact_info.phone">
              <dt class="text-sm font-medium text-gray-500">Phone</dt>
              <dd class="mt-1 text-sm text-gray-900">
                <a :href="`tel:${request.contact_info.phone}`" class="text-blue-600 hover:text-blue-500">
                  {{ request.contact_info.phone }}
                </a>
              </dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">Preferred Contact Method</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ request.contact_info.preferred_contact }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Status Timeline -->
      <div class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('renter.maintenance.timeline', 'Request Timeline') }}</h3>
        <RequestStatusTimeline :events="statusTimeline" />
      </div>

      <!-- Images -->
      <div v-if="request.before_images && request.before_images.length > 0" class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Before Images</h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
          <div
            v-for="(image, index) in request.before_images"
            :key="index"
            class="relative group"
          >
            <img
              :src="image"
              :alt="`Before image ${index + 1}`"
              class="w-full h-48 object-cover rounded-lg shadow-sm"
              @click="openImageModal(image)"
            />
            <div class="absolute inset-0 bg-black bg-opacity-0 group-hover:bg-opacity-20 transition-opacity rounded-lg cursor-pointer"></div>
          </div>
        </div>
      </div>

      <!-- Progress/Updates -->
      <div v-if="request.updates && request.updates.length > 0" class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Updates</h3>
        <div class="space-y-4">
          <div
            v-for="update in request.updates"
            :key="update.id"
            class="border-l-4 border-blue-400 pl-4"
          >
            <div class="flex items-center justify-between">
              <p class="text-sm font-medium text-gray-900">{{ update.title }}</p>
              <span class="text-sm text-gray-500">{{ formatDate(update.created_at) }}</span>
            </div>
            <p class="text-sm text-gray-700 mt-1">{{ update.description }}</p>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="bg-gray-50 rounded-lg p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">Actions</h3>
        <div class="flex space-x-4">
          <button
            v-if="canCancel"
            @click="cancelRequest"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
          >
            Cancel Request
          </button>
          <router-link
            :to="{ name: 'renter-maintenance-request' }"
            class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            Submit New Request
          </router-link>
        </div>
      </div>
    </div>

    <!-- Image Modal -->
    <div
      v-if="selectedImage"
      class="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50"
      @click="selectedImage = null"
    >
      <div class="max-w-4xl max-h-full p-4">
        <img
          :src="selectedImage"
          alt="Full size image"
          class="max-w-full max-h-full object-contain"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { renterMaintenanceApi } from '../services/maintenanceApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import RequestStatusTimeline from '@/features/maintenance/components/requests/RequestStatusTimeline.vue'
import type { TimelineEvent } from '@/features/maintenance/components/requests/RequestStatusTimeline.vue'

const route = useRoute()
const { t } = useI18n()

// State
const request = ref<any>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const selectedImage = ref<string | null>(null)

// Computed
const canCancel = computed(() => {
  return request.value && ['submitted', 'acknowledged'].includes(request.value.status)
})

// Build a timeline from the request's status and timestamp fields
const statusTimeline = computed<TimelineEvent[]>(() => {
  if (!request.value) return []
  const r = request.value
  const events: TimelineEvent[] = []

  // Workflow steps in order — each maps to a status the request may have passed through
  const steps: Array<{ status: string; type: TimelineEvent['type']; titleKey: string; dateField?: string }> = [
    { status: 'submitted', type: 'submitted', titleKey: 'renter.maintenance.timelineSteps.submitted', dateField: 'created_at' },
    { status: 'acknowledged', type: 'acknowledged', titleKey: 'renter.maintenance.timelineSteps.acknowledged' },
    { status: 'assigned', type: 'assigned', titleKey: 'renter.maintenance.timelineSteps.assigned', dateField: 'assigned_at' },
    { status: 'in_progress', type: 'in_progress', titleKey: 'renter.maintenance.timelineSteps.inProgress' },
    { status: 'completed', type: 'completed', titleKey: 'renter.maintenance.timelineSteps.completed', dateField: 'completed_at' },
  ]

  const currentIndex = steps.findIndex(s => s.status === r.status)
  const isBranch = currentIndex === -1 // cancelled, on_hold, etc.
  const upTo = isBranch ? steps.findIndex(s => s.status === 'acknowledged') : currentIndex

  for (let i = 0; i <= Math.max(upTo, 0); i++) {
    const step = steps[i]
    events.push({
      type: step.type,
      title: t(step.titleKey, step.status.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())),
      description: step.status === 'submitted' && r.contact_info?.name
        ? `${t('common.by', 'By')} ${r.contact_info.name}`
        : step.status === 'assigned' && r.assigned_to_name
          ? r.assigned_to_name
          : undefined,
      date: (step.dateField && r[step.dateField]) ? r[step.dateField] : r.updated_at || r.created_at
    })
  }

  // Add branch status (cancelled, on_hold) as the final step
  if (isBranch) {
    const branchType = (r.status === 'cancelled' ? 'cancelled' : r.status === 'on_hold' ? 'on_hold' : 'update') as TimelineEvent['type']
    events.push({
      type: branchType,
      title: t(`renter.maintenance.timelineSteps.${r.status}`, r.status.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())),
      date: r.updated_at || r.created_at
    })
  }

  return events.reverse()
})

// Methods
async function fetchMaintenanceRequest() {
  const requestId = route.params.id
  if (!requestId) {
    error.value = 'No request ID provided'
    return
  }

  isLoading.value = true
  error.value = null
  
  try {
    request.value = await renterMaintenanceApi.getMaintenanceRequest(String(requestId))
  } catch (err: any) {
    console.error('Error fetching maintenance request:', err)
    error.value = apiErrorMessage(err, t, 'maintenance.loadFailed')
  } finally {
    isLoading.value = false
  }
}

function getStatusClass(status: string) {
  const statusClasses: Record<string, string> = {
    submitted: 'bg-yellow-100 text-yellow-800',
    acknowledged: 'bg-blue-100 text-blue-800',
    assigned: 'bg-purple-100 text-purple-800',
    in_progress: 'bg-indigo-100 text-indigo-800',
    completed: 'bg-green-100 text-green-800',
    closed: 'bg-gray-100 text-gray-800',
    cancelled: 'bg-red-100 text-red-800'
  }
  return statusClasses[status] || 'bg-gray-100 text-gray-800'
}

function getPriorityClass(priority: string) {
  const priorityClasses: Record<string, string> = {
    low: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    high: 'bg-orange-100 text-orange-800',
    urgent: 'bg-red-100 text-red-800'
  }
  return priorityClasses[priority] || 'bg-gray-100 text-gray-800'
}

function getCategoryLabel(category: string) {
  return t(`maintenanceRequest.categories.${category}`, category)
}

function formatDate(dateString: string) {
  const result = formatTimestamp(dateString, { format: { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
  return result === '-' ? 'N/A' : result
}

function openImageModal(image: string) {
  selectedImage.value = image
}

async function cancelRequest() {
  if (!request.value || !canCancel.value) return
  
  try {
    request.value = await renterMaintenanceApi.cancelMaintenanceRequest(request.value.id)
  } catch (err: any) {
    console.error('Error cancelling request:', err)
    error.value = apiErrorMessage(err, t, 'maintenance.cancelFailed')
  }
}

// Lifecycle
onMounted(() => {
  fetchMaintenanceRequest()
})
</script>