<template>
  <div class="bg-white rounded-lg border border-gray-200">
    <!-- Current Status Header -->
    <div class="p-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <h3 class="text-lg font-medium text-gray-900">{{ t('property.status.title') }}</h3>
          <PropertyStatusBadge :status="currentStatus" size="lg" />
        </div>
        <button
          v-if="canUpdateStatus"
          @click="showStatusSelector = !showStatusSelector"
          type="button"
          class="btn-secondary text-sm"
        >
          {{ t('property.updateStatus') }}
        </button>
      </div>
      
      <!-- Last Updated Info -->
      <div class="mt-2 text-sm text-gray-500">
        {{ t('common.updated') }}: {{ formatDate(lastUpdated) }}
        <span v-if="updatedBy" class="ml-2">{{ t('common.by') }} {{ updatedBy }}</span>
      </div>
    </div>

    <!-- Status Selector -->
    <div v-if="showStatusSelector" class="p-4 bg-gray-50 border-b border-gray-200">
      <div class="space-y-4">
        <div>
          <label class="label">{{ t('property.status.select') }}</label>
          <select
            v-model="selectedStatus"
            class="input"
            @change="validateStatusChange"
          >
            <option value="">{{ t('property.selectStatus') }}</option>
            <option
              v-for="status in availableStatuses"
              :key="status.value"
              :value="status.value"
              :disabled="!canTransitionTo(status.value as PropertyStatus)"
            >
              {{ t(`property.status.${status.value}`) }}
              <span v-if="!canTransitionTo(status.value as PropertyStatus)"> ({{ t('property.status.notAllowed') }})</span>
            </option>
          </select>
        </div>

        <!-- Status Change Reason -->
        <div v-if="selectedStatus && selectedStatus !== currentStatus">
          <label class="label">{{ t('property.status.changeReason') }}</label>
          <textarea
            v-model="statusChangeReason"
            rows="3"
            class="input"
            :placeholder="t('property.status.reasonPlaceholder')"
          ></textarea>
        </div>

        <!-- Workflow Actions -->
        <div v-if="selectedStatus && selectedStatus !== currentStatus" class="space-y-3">
          <!-- Automated Actions -->
          <div v-if="getAutomatedActions(selectedStatus).length > 0" class="p-3 bg-blue-50 rounded-md">
            <h4 class="text-sm font-medium text-blue-900 mb-2">{{ t('property.status.automatedActions') }}</h4>
            <ul class="text-sm text-blue-800 space-y-1">
              <li v-for="action in getAutomatedActions(selectedStatus)" :key="action" class="flex items-center">
                <CheckIcon class="h-4 w-4 mr-2 text-blue-600" />
                {{ t(`property.status.actions.${action}`) }}
              </li>
            </ul>
          </div>

          <!-- Required Actions -->
          <div v-if="getRequiredActions(selectedStatus).length > 0" class="p-3 bg-yellow-50 rounded-md">
            <h4 class="text-sm font-medium text-yellow-900 mb-2">{{ t('property.status.requiredActions') }}</h4>
            <ul class="text-sm text-yellow-800 space-y-2">
              <li v-for="action in getRequiredActions(selectedStatus)" :key="action.key" class="flex items-start">
                <input
                  :id="`action-${action.key}`"
                  v-model="completedActions"
                  :value="action.key"
                  type="checkbox"
                  class="mt-1 h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label :for="`action-${action.key}`" class="ml-2 block">
                  {{ t(`property.status.actions.${action.key}`) }}
                  <span v-if="action.required" class="text-red-600">*</span>
                </label>
              </li>
            </ul>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200">
          <button
            @click="cancelStatusChange"
            type="button"
            class="btn-secondary"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="confirmStatusChange"
            :disabled="!canConfirmChange"
            type="button"
            class="btn-primary"
            :class="{ 'opacity-50 cursor-not-allowed': !canConfirmChange }"
          >
            <ClockIcon v-if="isUpdating" class="h-4 w-4 mr-2 animate-spin" />
            {{ t('property.status.updateStatus') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Status History -->
    <div class="p-4">
      <div class="flex items-center justify-between mb-4">
        <h4 class="text-md font-medium text-gray-900">{{ t('property.status.history') }}</h4>
        <button
          @click="showHistory = !showHistory"
          type="button"
          class="text-sm text-primary-600 hover:text-primary-700"
        >
          {{ showHistory ? t('common.hide') : t('common.show') }}
        </button>
      </div>

      <div v-if="showHistory" class="space-y-4">
        <div
          v-for="(entry, index) in statusHistory"
          :key="entry.id"
          class="flex items-start space-x-3 pb-4"
          :class="{ 'border-b border-gray-200': index < statusHistory.length - 1 }"
        >
          <!-- Status Icon -->
          <div class="flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center"
               :class="getStatusIconClass(entry.status)">
            <component :is="getStatusIcon(entry.status)" class="h-4 w-4" />
          </div>

          <!-- Status Details -->
          <div class="flex-1 min-w-0">
            <div class="flex items-center space-x-2">
              <PropertyStatusBadge :status="entry.status" size="sm" />
              <span class="text-sm text-gray-500">
                {{ formatDate(entry.timestamp) }}
              </span>
            </div>
            
            <p v-if="entry.reason" class="mt-1 text-sm text-gray-600">
              {{ entry.reason }}
            </p>
            
            <div class="mt-1 text-xs text-gray-500">
              {{ t('common.by') }} {{ entry.updatedBy }}
              <span v-if="entry.duration" class="ml-2">
                ({{ t('property.status.duration') }}: {{ entry.duration }})
              </span>
            </div>
          </div>
        </div>

        <!-- No History -->
        <div v-if="statusHistory.length === 0" class="text-center py-8 text-gray-500">
          <ClockIcon class="h-12 w-12 mx-auto text-gray-400 mb-2" />
          <p>{{ t('property.status.noHistory') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  CheckIcon,
  ClockIcon,
  HomeIcon,
  KeyIcon,
  WrenchScrewdriverIcon,
  DocumentCheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import PropertyStatusBadge from './PropertyStatusBadge.vue'
import type { PropertyStatus } from '@/types/property'

interface Props {
  propertyId: string
  currentStatus: PropertyStatus
  lastUpdated: string
  updatedBy?: string
  canUpdateStatus?: boolean
}

interface StatusHistoryEntry {
  id: string
  status: PropertyStatus
  timestamp: string
  updatedBy: string
  reason?: string
  duration?: string
}

interface StatusAction {
  key: string
  required: boolean
}

const props = withDefaults(defineProps<Props>(), {
  canUpdateStatus: true
})

const emit = defineEmits<{
  (e: 'status-changed', data: { status: PropertyStatus; reason: string }): void
}>()

const { t } = useI18n()

// Component state
const showStatusSelector = ref(false)
const showHistory = ref(false)
const selectedStatus = ref<PropertyStatus | ''>('')
const statusChangeReason = ref('')
const completedActions = ref<string[]>([])
const isUpdating = ref(false)

// Status workflow definitions
const statusWorkflow = {
  draft: ['available', 'maintenance'],
  available: ['sold', 'rented', 'maintenance', 'pending'],
  sold: ['available', 'maintenance'],
  rented: ['available', 'maintenance'],
  maintenance: ['available', 'draft'],
  pending: ['available', 'sold', 'rented', 'draft']
}

const automatedActions = {
  sold: ['updateAvailability', 'notifyStakeholders', 'archiveListings'],
  rented: ['generateLease', 'notifyTenant', 'updateAvailability'],
  maintenance: ['scheduleInspection', 'notifyMaintenance'],
  available: ['updateListings', 'notifyMarketing']
}

const requiredActions = {
  sold: [
    { key: 'confirmPayment', required: true },
    { key: 'transferOwnership', required: true },
    { key: 'updateRecords', required: false }
  ],
  rented: [
    { key: 'signLease', required: true },
    { key: 'collectDeposit', required: true },
    { key: 'conductInspection', required: false }
  ],
  maintenance: [
    { key: 'assessIssues', required: true },
    { key: 'scheduleWork', required: false }
  ]
}

// Mock status history (replace with API call)
const statusHistory = ref<StatusHistoryEntry[]>([
  {
    id: '1',
    status: 'available',
    timestamp: '2024-01-15T10:30:00Z',
    updatedBy: 'John Manager',
    reason: 'Property listing activated',
    duration: '30 days'
  },
  {
    id: '2',
    status: 'draft',
    timestamp: '2024-01-01T09:00:00Z',
    updatedBy: 'System',
    reason: 'Property created'
  }
])

// Static data
const availableStatuses = [
  { value: 'draft', label: 'Draft' },
  { value: 'available', label: 'Available' },
  { value: 'sold', label: 'Sold' },
  { value: 'rented', label: 'Rented' },
  { value: 'maintenance', label: 'Under Maintenance' },
  { value: 'pending', label: 'Pending' }
]

// Computed
const canConfirmChange = computed(() => {
  if (!selectedStatus.value || selectedStatus.value === props.currentStatus) {
    return false
  }
  
  const required = getRequiredActions(selectedStatus.value as PropertyStatus)
    .filter(action => action.required)
    .map(action => action.key)
  
  return required.every(action => completedActions.value.includes(action))
})

// Methods
function canTransitionTo(status: PropertyStatus): boolean {
  const allowedTransitions = (statusWorkflow as any)[props.currentStatus] || []
  return allowedTransitions.includes(status)
}

function getAutomatedActions(status: PropertyStatus): string[] {
  return (automatedActions as any)[status] || []
}

function getRequiredActions(status: PropertyStatus): StatusAction[] {
  return (requiredActions as any)[status] || []
}

function getStatusIcon(status: PropertyStatus) {
  const icons = {
    draft: DocumentCheckIcon,
    available: HomeIcon,
    sold: KeyIcon,
    rented: KeyIcon,
    maintenance: WrenchScrewdriverIcon,
    pending: ClockIcon
  }
  return icons[status] || HomeIcon
}

function getStatusIconClass(status: PropertyStatus): string {
  const classes = {
    draft: 'bg-gray-100 text-gray-600',
    available: 'bg-green-100 text-green-600',
    sold: 'bg-blue-100 text-blue-600',
    rented: 'bg-purple-100 text-purple-600',
    maintenance: 'bg-yellow-100 text-yellow-600',
    pending: 'bg-orange-100 text-orange-600'
  }
  return classes[status] || 'bg-gray-100 text-gray-600'
}

function validateStatusChange() {
  if (selectedStatus.value && !canTransitionTo(selectedStatus.value as PropertyStatus)) {
    selectedStatus.value = ''
    // Show error message
  }
}

function cancelStatusChange() {
  showStatusSelector.value = false
  selectedStatus.value = ''
  statusChangeReason.value = ''
  completedActions.value = []
}

async function confirmStatusChange() {
  if (!selectedStatus.value || !canConfirmChange.value) return
  
  isUpdating.value = true
  
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // Emit status change
    emit('status-changed', {
      status: selectedStatus.value as PropertyStatus,
      reason: statusChangeReason.value
    })
    
    // Add to history
    statusHistory.value.unshift({
      id: Date.now().toString(),
      status: selectedStatus.value as PropertyStatus,
      timestamp: new Date().toISOString(),
      updatedBy: 'Current User', // Replace with actual user
      reason: statusChangeReason.value
    })
    
    // Reset form
    cancelStatusChange()
    
  } catch (error) {
    console.error('Failed to update status:', error)
  } finally {
    isUpdating.value = false
  }
}

function formatDate(dateString: string): string {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

// Watch for status changes to reset form
watch(() => props.currentStatus, () => {
  cancelStatusChange()
})
</script>

<style scoped>
/* Custom styles for status manager */
</style>