<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <!-- Header -->
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium leading-6 text-gray-900">Tenant Onboarding</h3>
          <p class="mt-1 text-sm text-gray-500">Manage tenant onboarding workflows</p>
        </div>
        <div class="flex space-x-2">
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
            </svg>
            Start New Onboarding
          </button>
        </div>
      </div>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-6">
        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-blue-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Active Workflows</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ activeWorkflows.length }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-green-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Completed</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ completedWorkflows.length }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-red-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Overdue</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ overDueWorkflows.length }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-yellow-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-yellow-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Avg. Duration</dt>
                  <dd class="text-lg font-medium text-gray-900">5.2 days</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="mb-6">
        <div class="flex flex-wrap gap-4">
          <div>
            <label for="status-filter" class="block text-sm font-medium text-gray-700 mb-1">Status</label>
            <select
              id="status-filter"
              v-model="filters.status"
              @change="applyFilters"
              class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">All statuses</option>
              <option value="NOT_STARTED">Not Started</option>
              <option value="IN_PROGRESS">In Progress</option>
              <option value="PENDING_REVIEW">Pending Review</option>
              <option value="PENDING_APPROVAL">Pending Approval</option>
              <option value="COMPLETED">Completed</option>
              <option value="CANCELLED">Cancelled</option>
              <option value="EXPIRED">Expired</option>
            </select>
          </div>
          
          <div>
            <label for="date-from" class="block text-sm font-medium text-gray-700 mb-1">From Date</label>
            <input
              id="date-from"
              v-model="filters.dateFrom"
              type="date"
              @change="applyFilters"
              class="block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>
          
          <div>
            <label for="date-to" class="block text-sm font-medium text-gray-700 mb-1">To Date</label>
            <input
              id="date-to"
              v-model="filters.dateTo"
              type="date"
              @change="applyFilters"
              class="block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>

          <div class="flex items-end">
            <button
              @click="loadWorkflows"
              :disabled="loading"
              class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              Refresh
            </button>
          </div>
        </div>
      </div>

      <div v-if="error" class="mb-4 rounded-md bg-red-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>

      <!-- Workflows List -->
      <div v-if="loading && onboardingWorkflows.length === 0" class="flex justify-center py-12">
        <div class="text-center">
          <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto mb-2" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
          <p class="text-sm text-gray-500">Loading workflows...</p>
        </div>
      </div>

      <div v-else-if="filteredWorkflows.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 5H7a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
        </svg>
        <h3 class="mt-2 text-sm font-semibold text-gray-900">No workflows found</h3>
        <p class="mt-1 text-sm text-gray-500">Get started by creating your first onboarding workflow.</p>
        <div class="mt-6">
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
            </svg>
            Start New Onboarding
          </button>
        </div>
      </div>

      <div v-else class="space-y-4">
        <div
          v-for="workflow in filteredWorkflows"
          :key="workflow.id"
          class="bg-white border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow cursor-pointer"
          @click="selectWorkflow(workflow)"
        >
          <div class="flex items-center justify-between">
            <div class="flex-1">
              <div class="flex items-center space-x-3">
                <div>
                  <h4 class="text-lg font-medium text-gray-900">
                    {{ getTenantName(workflow.tenantId) }}
                  </h4>
                  <p class="text-sm text-gray-500">
                    Property: {{ getPropertyAddress(workflow.propertyId) }}
                  </p>
                </div>
              </div>
              
              <div class="mt-3 flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <span :class="getStatusBadgeClass(workflow.status)">
                    {{ getStatusLabel(workflow.status) }}
                  </span>
                  
                  <div class="text-sm text-gray-500">
                    Step {{ workflow.completedSteps }} of {{ workflow.totalSteps }}
                  </div>
                  
                  <div class="flex items-center text-sm text-gray-500">
                    <svg class="mr-1.5 h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                    Started {{ formatDate(workflow.startedAt) }}
                  </div>
                </div>
                
                <div class="flex items-center space-x-2">
                  <!-- Progress Bar -->
                  <div class="w-32">
                    <div class="bg-gray-200 rounded-full h-2">
                      <div 
                        class="bg-blue-600 h-2 rounded-full transition-all duration-300"
                        :style="{ width: `${(workflow.completedSteps / workflow.totalSteps) * 100}%` }"
                      ></div>
                    </div>
                    <div class="text-xs text-gray-500 mt-1 text-center">
                      {{ Math.round((workflow.completedSteps / workflow.totalSteps) * 100) }}%
                    </div>
                  </div>
                  
                  <!-- Due Date -->
                  <div class="text-right">
                    <div class="text-sm font-medium text-gray-900">
                      {{ formatDate(workflow.estimatedCompletionDate) }}
                    </div>
                    <div :class="getDueDateClass(workflow.estimatedCompletionDate, workflow.status)">
                      {{ getDueDateLabel(workflow.estimatedCompletionDate, workflow.status) }}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="filteredWorkflows.length > 0" class="mt-6 flex items-center justify-between">
        <div class="text-sm text-gray-700">
          Showing {{ filteredWorkflows.length }} workflows
        </div>
        
        <div class="flex items-center space-x-2">
          <button class="relative inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600">
            Previous
          </button>
          <button class="relative ml-3 inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600">
            Next
          </button>
        </div>
      </div>
    </div>

    <!-- Create Workflow Modal -->
    <CreateOnboardingModal
      :isOpen="showCreateModal"
      @close="showCreateModal = false"
      @created="onWorkflowCreated"
    />

    <!-- Workflow Details Modal -->
    <OnboardingWorkflowDetails
      :isOpen="showDetailsModal"
      :workflow="selectedWorkflow"
      @close="showDetailsModal = false"
      @updated="onWorkflowUpdated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import { formatTimestamp } from '@/utils/date'
import CreateOnboardingModal from './CreateOnboardingModal.vue'
import OnboardingWorkflowDetails from './OnboardingWorkflowDetails.vue'
import type { TenantOnboardingWorkflow, OnboardingStatus } from '@/types/customerExperience'

const customerExperienceStore = useCustomerExperienceStore()

const showCreateModal = ref(false)
const showDetailsModal = ref(false)
const selectedWorkflow = ref<TenantOnboardingWorkflow | null>(null)

const filters = ref({
  status: '' as OnboardingStatus | '',
  dateFrom: '',
  dateTo: ''
})

// Computed properties
const onboardingWorkflows = computed(() => customerExperienceStore.onboardingWorkflows)
const activeWorkflows = computed(() => customerExperienceStore.activeWorkflows)
const completedWorkflows = computed(() => customerExperienceStore.completedWorkflows)
const overDueWorkflows = computed(() => customerExperienceStore.overDueWorkflows)
const loading = computed(() => customerExperienceStore.loading)
const error = computed(() => customerExperienceStore.error)

const filteredWorkflows = computed(() => {
  let workflows = onboardingWorkflows.value
  
  if (filters.value.status) {
    workflows = workflows.filter(w => w.status === filters.value.status)
  }
  
  if (filters.value.dateFrom) {
    workflows = workflows.filter(w => new Date(w.startedAt) >= new Date(filters.value.dateFrom))
  }
  
  if (filters.value.dateTo) {
    workflows = workflows.filter(w => new Date(w.startedAt) <= new Date(filters.value.dateTo))
  }
  
  return workflows.sort((a, b) => new Date(b.startedAt).getTime() - new Date(a.startedAt).getTime())
})

// Lifecycle
onMounted(() => {
  loadWorkflows()
})

// Methods
const loadWorkflows = async () => {
  try {
    await customerExperienceStore.fetchOnboardingWorkflows()
  } catch (error) {
    console.error('Failed to load workflows:', error)
  }
}

const applyFilters = () => {
  // Filters are applied via computed property
  console.log('Filters applied:', filters.value)
}

const selectWorkflow = (workflow: TenantOnboardingWorkflow) => {
  selectedWorkflow.value = workflow
  showDetailsModal.value = true
}

const onWorkflowCreated = (workflow: TenantOnboardingWorkflow) => {
  loadWorkflows()
}

const onWorkflowUpdated = (workflow: TenantOnboardingWorkflow) => {
  loadWorkflows()
}

const formatDate = (dateString: string) => {
  return formatTimestamp(dateString)
}

const getTenantName = (tenantId: string) => {
  // Mock implementation - in real app, would fetch from tenant store
  return `Tenant ${tenantId.slice(-4)}`
}

const getPropertyAddress = (propertyId: string) => {
  // Mock implementation - in real app, would fetch from property store
  return `Property ${propertyId.slice(-4)}`
}

const getStatusLabel = (status: OnboardingStatus) => {
  const labels: Record<OnboardingStatus, string> = {
    NOT_STARTED: 'Not Started',
    IN_PROGRESS: 'In Progress',
    PENDING_REVIEW: 'Pending Review',
    PENDING_APPROVAL: 'Pending Approval',
    COMPLETED: 'Completed',
    CANCELLED: 'Cancelled',
    EXPIRED: 'Expired'
  }
  return labels[status]
}

const getStatusBadgeClass = (status: OnboardingStatus) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  const statusClasses: Record<OnboardingStatus, string> = {
    NOT_STARTED: 'bg-gray-100 text-gray-800',
    IN_PROGRESS: 'bg-blue-100 text-blue-800',
    PENDING_REVIEW: 'bg-yellow-100 text-yellow-800',
    PENDING_APPROVAL: 'bg-orange-100 text-orange-800',
    COMPLETED: 'bg-green-100 text-green-800',
    CANCELLED: 'bg-red-100 text-red-800',
    EXPIRED: 'bg-red-100 text-red-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const getDueDateClass = (estimatedDate: string, status: OnboardingStatus) => {
  if (status === 'COMPLETED') return 'text-xs text-green-600'
  
  const daysUntilDue = Math.ceil((new Date(estimatedDate).getTime() - Date.now()) / (1000 * 60 * 60 * 24))
  
  if (daysUntilDue < 0) return 'text-xs text-red-600'
  if (daysUntilDue <= 2) return 'text-xs text-orange-600'
  return 'text-xs text-gray-500'
}

const getDueDateLabel = (estimatedDate: string, status: OnboardingStatus) => {
  if (status === 'COMPLETED') return 'Completed'
  
  const daysUntilDue = Math.ceil((new Date(estimatedDate).getTime() - Date.now()) / (1000 * 60 * 60 * 24))
  
  if (daysUntilDue < 0) return `${Math.abs(daysUntilDue)} days overdue`
  if (daysUntilDue === 0) return 'Due today'
  if (daysUntilDue === 1) return 'Due tomorrow'
  return `Due in ${daysUntilDue} days`
}
</script>