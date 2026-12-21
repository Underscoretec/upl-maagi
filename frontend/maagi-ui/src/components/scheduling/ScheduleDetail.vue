<template>
  <div v-if="schedule" class="space-y-6">
    <!-- Header Section -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div class="flex items-start justify-between gap-4">
        <div class="flex-1">
          <div class="flex items-center gap-3 mb-2">
            <h2 class="text-2xl font-bold text-gray-900">{{ schedule.name }}</h2>
            <ScheduleStatusBadge
              :status="schedule.status"
              :consecutive-failures="schedule.consecutive_failures"
            />
          </div>
          <p v-if="schedule.description" class="text-gray-600 mb-4">
            {{ schedule.description }}
          </p>

          <!-- Schedule Metadata -->
          <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase tracking-wider">Schedule Type</p>
              <p class="mt-1 text-sm text-gray-900">{{ scheduleTypeName }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase tracking-wider">Frequency</p>
              <p class="mt-1 text-sm text-gray-900">{{ cronDescription }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase tracking-wider">Timezone</p>
              <p class="mt-1 text-sm text-gray-900">{{ schedule.timezone }}</p>
            </div>
            <div>
              <p class="text-xs font-medium text-gray-500 uppercase tracking-wider">Next Run</p>
              <p class="mt-1 text-sm text-gray-900">{{ formatNextRun }}</p>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center gap-2">
          <button
            v-if="schedule.status === 'active'"
            @click="handlePause"
            :disabled="isActionInProgress"
            class="px-4 py-2 text-sm font-medium text-yellow-700 bg-yellow-50 border border-yellow-300 rounded-lg hover:bg-yellow-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <svg class="w-4 h-4 inline-block mr-1" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zM7 8a1 1 0 012 0v4a1 1 0 11-2 0V8zm5-1a1 1 0 00-1 1v4a1 1 0 102 0V8a1 1 0 00-1-1z" clip-rule="evenodd" />
            </svg>
            Pause
          </button>
          <button
            v-else-if="schedule.status === 'paused'"
            @click="handleResume"
            :disabled="isActionInProgress"
            class="px-4 py-2 text-sm font-medium text-green-700 bg-green-50 border border-green-300 rounded-lg hover:bg-green-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <svg class="w-4 h-4 inline-block mr-1" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM9.555 7.168A1 1 0 008 8v4a1 1 0 001.555.832l3-2a1 1 0 000-1.664l-3-2z" clip-rule="evenodd" />
            </svg>
            Resume
          </button>

          <button
            @click="handleRunNow"
            :disabled="isActionInProgress || schedule.status !== 'active'"
            class="px-4 py-2 text-sm font-medium text-blue-700 bg-blue-50 border border-blue-300 rounded-lg hover:bg-blue-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            title="Trigger schedule execution now"
          >
            <svg class="w-4 h-4 inline-block mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            Run Now
          </button>

          <button
            @click="handleEdit"
            :disabled="isActionInProgress"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <svg class="w-4 h-4 inline-block mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
            </svg>
            Edit
          </button>

          <button
            @click="handleDelete"
            :disabled="isActionInProgress"
            class="px-4 py-2 text-sm font-medium text-red-700 bg-red-50 border border-red-300 rounded-lg hover:bg-red-100 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <svg class="w-4 h-4 inline-block mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
            </svg>
            Delete
          </button>
        </div>
      </div>
    </div>

    <!-- Metrics Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- Total Runs -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-600">Total Runs</p>
            <p class="mt-2 text-3xl font-bold text-gray-900">{{ schedule.total_runs }}</p>
          </div>
          <div class="p-3 bg-blue-100 rounded-lg">
            <svg class="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
            </svg>
          </div>
        </div>
      </div>

      <!-- Success Rate -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-600">Success Rate</p>
            <p class="mt-2 text-3xl font-bold" :class="successRateColor">
              {{ successRatePercentage }}%
            </p>
          </div>
          <div class="p-3 bg-green-100 rounded-lg">
            <svg class="w-6 h-6 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
        </div>
        <div class="mt-4">
          <div class="relative pt-1">
            <div class="overflow-hidden h-2 text-xs flex rounded bg-gray-200">
              <div
                :style="{ width: successRatePercentage + '%' }"
                :class="successRateBarColor"
                class="shadow-none flex flex-col text-center whitespace-nowrap text-white justify-center transition-all duration-500"
              ></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Successful Runs -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-600">Successful</p>
            <p class="mt-2 text-3xl font-bold text-green-600">{{ schedule.successful_runs }}</p>
          </div>
          <div class="p-3 bg-green-100 rounded-lg">
            <svg class="w-6 h-6 text-green-600" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
          </div>
        </div>
      </div>

      <!-- Failed Runs -->
      <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-600">Failed</p>
            <p class="mt-2 text-3xl font-bold text-red-600">{{ schedule.failed_runs }}</p>
          </div>
          <div class="p-3 bg-red-100 rounded-lg">
            <svg class="w-6 h-6 text-red-600" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
            </svg>
          </div>
        </div>
        <p v-if="schedule.consecutive_failures > 0" class="mt-2 text-xs text-red-600 font-medium">
          {{ schedule.consecutive_failures }} consecutive failures
        </p>
      </div>
    </div>

    <!-- Configuration Details -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <h3 class="text-lg font-semibold text-gray-900 mb-4">Configuration</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <p class="text-sm font-medium text-gray-600">Cron Expression</p>
          <code class="mt-1 block px-3 py-2 bg-gray-50 border border-gray-200 rounded text-sm font-mono text-gray-900">
            {{ schedule.cron_expression }}
          </code>
        </div>

        <div v-if="schedule.start_date || schedule.end_date">
          <p class="text-sm font-medium text-gray-600">Date Range</p>
          <p class="mt-1 text-sm text-gray-900">
            <span v-if="schedule.start_date">From: {{ formatDate(schedule.start_date) }}</span>
            <span v-if="schedule.start_date && schedule.end_date"> | </span>
            <span v-if="schedule.end_date">To: {{ formatDate(schedule.end_date) }}</span>
          </p>
        </div>

        <!-- Custom Configuration Fields -->
        <div v-for="(value, key) in schedule.config" :key="key" class="col-span-1">
          <p class="text-sm font-medium text-gray-600 capitalize">{{ formatConfigKey(key) }}</p>
          <p class="mt-1 text-sm text-gray-900">{{ formatConfigValue(value) }}</p>
        </div>
      </div>
    </div>

    <!-- Last Error (if any) -->
    <div
      v-if="schedule.last_error"
      class="bg-red-50 border border-red-200 rounded-lg p-6"
    >
      <div class="flex items-start gap-3">
        <svg class="w-6 h-6 text-red-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
        </svg>
        <div class="flex-1">
          <h4 class="text-sm font-semibold text-red-900">Last Execution Error</h4>
          <p class="mt-2 text-sm text-red-800 font-mono bg-white border border-red-200 rounded p-3">
            {{ schedule.last_error }}
          </p>
          <p v-if="schedule.last_run_at" class="mt-2 text-xs text-red-700">
            Last run: {{ formatDateTime(schedule.last_run_at) }}
          </p>
        </div>
      </div>
    </div>

    <!-- Execution History Section -->
    <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold text-gray-900">Recent Executions</h3>
        <button
          @click="refreshHistory"
          :disabled="isLoadingHistory"
          class="text-sm text-blue-600 hover:text-blue-700 font-medium transition-colors disabled:opacity-50"
        >
          <svg
            class="w-4 h-4 inline-block mr-1"
            :class="{ 'animate-spin': isLoadingHistory }"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
          Refresh
        </button>
      </div>

      <ExecutionHistory
        :schedule-id="schedule.id"
        :limit="5"
      />
    </div>

    <!-- Audit Information -->
    <div class="bg-gray-50 rounded-lg border border-gray-200 p-4">
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
        <div>
          <p class="text-gray-600">Created</p>
          <p class="text-gray-900 font-medium">{{ formatDateTime(schedule.created_at) }}</p>
        </div>
        <div>
          <p class="text-gray-600">Last Updated</p>
          <p class="text-gray-900 font-medium">{{ formatDateTime(schedule.updated_at) }}</p>
        </div>
        <div v-if="schedule.last_run_at">
          <p class="text-gray-600">Last Run</p>
          <p class="text-gray-900 font-medium">{{ formatDateTime(schedule.last_run_at) }}</p>
        </div>
        <div v-if="schedule.next_run_at">
          <p class="text-gray-600">Next Run</p>
          <p class="text-gray-900 font-medium">{{ formatDateTime(schedule.next_run_at) }}</p>
        </div>
      </div>
    </div>
  </div>

  <!-- Loading State -->
  <div v-else-if="isLoading" class="flex items-center justify-center py-12">
    <div class="text-center">
      <svg class="animate-spin h-12 w-12 text-blue-600 mx-auto" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
      <p class="mt-4 text-gray-600">Loading schedule details...</p>
    </div>
  </div>

  <!-- Error State -->
  <div v-else class="bg-red-50 border border-red-200 rounded-lg p-6">
    <div class="flex items-start gap-3">
      <svg class="w-6 h-6 text-red-600 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
      </svg>
      <div>
        <h3 class="text-sm font-semibold text-red-900">Failed to load schedule</h3>
        <p class="mt-1 text-sm text-red-700">Schedule not found or you don't have permission to view it.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, watch } from 'vue'
import { useScheduleStore } from '@/stores/scheduling'
import { useI18n } from 'vue-i18n'
import ScheduleStatusBadge from './components/ScheduleStatusBadge.vue'
import ExecutionHistory from './ExecutionHistory.vue'
import type { Schedule } from '@/types/scheduling/schedule.types'
import { formatDateTime as _formatDateTime, formatCalendarDate } from '@/utils/date'

const { t } = useI18n()

interface Props {
  scheduleId: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  (e: 'edit', scheduleId: string): void
  (e: 'deleted'): void
}>()

// Store
const scheduleStore = useScheduleStore()

// Local state
const schedule = ref<Schedule | null>(null)
const isLoading = ref(false)
const isActionInProgress = ref(false)
const isLoadingHistory = ref(false)

// Computed
const scheduleTypeName = computed(() => {
  if (!schedule.value?.schedule_definition_id) return 'Custom'
  const definition = scheduleStore.definitions.find(d => d.id === schedule.value?.schedule_definition_id)
  return definition?.name || 'Custom'
})

const cronDescription = computed(() => {
  // This would ideally use a cron description library
  // For now, return the expression itself
  return schedule.value?.cron_expression || 'N/A'
})

const formatNextRun = computed(() => {
  if (!schedule.value?.next_run_at) return 'Not scheduled'
  return formatDateTime(schedule.value.next_run_at)
})

const successRatePercentage = computed(() => {
  if (!schedule.value || schedule.value.total_runs === 0) return 0
  return Math.round((schedule.value.successful_runs / schedule.value.total_runs) * 100)
})

const successRateColor = computed(() => {
  const rate = successRatePercentage.value
  if (rate >= 95) return 'text-green-600'
  if (rate >= 80) return 'text-yellow-600'
  return 'text-red-600'
})

const successRateBarColor = computed(() => {
  const rate = successRatePercentage.value
  if (rate >= 95) return 'bg-green-500'
  if (rate >= 80) return 'bg-yellow-500'
  return 'bg-red-500'
})

// Methods
async function loadSchedule() {
  isLoading.value = true
  try {
    const result = await scheduleStore.fetchSchedule(props.scheduleId)
    if (result) {
      schedule.value = result
    }
  } catch (error) {
    console.error('Failed to load schedule:', error)
  } finally {
    isLoading.value = false
  }
}

async function handlePause() {
  if (!schedule.value) return

  isActionInProgress.value = true
  try {
    await scheduleStore.pauseSchedule(schedule.value.id)
    await loadSchedule()
  } catch (error) {
    console.error('Failed to pause schedule:', error)
  } finally {
    isActionInProgress.value = false
  }
}

async function handleResume() {
  if (!schedule.value) return

  isActionInProgress.value = true
  try {
    await scheduleStore.resumeSchedule(schedule.value.id)
    await loadSchedule()
  } catch (error) {
    console.error('Failed to resume schedule:', error)
  } finally {
    isActionInProgress.value = false
  }
}

async function handleRunNow() {
  if (!schedule.value) return

  isActionInProgress.value = true
  try {
    await scheduleStore.triggerSchedule(schedule.value.id)
    // Refresh to show updated metrics
    setTimeout(() => loadSchedule(), 1000)
  } catch (error) {
    console.error('Failed to trigger schedule:', error)
  } finally {
    isActionInProgress.value = false
  }
}

function handleEdit() {
  if (schedule.value) {
    emit('edit', schedule.value.id)
  }
}

async function handleDelete() {
  if (!schedule.value) return

  const confirmed = await confirmDialog({ message: t('common.confirmDialog.deleteSchedule', { name: schedule.value.name }), tone: 'danger' })
  if (!confirmed) return

  isActionInProgress.value = true
  try {
    await scheduleStore.deleteSchedule(schedule.value.id)
    emit('deleted')
  } catch (error) {
    console.error('Failed to delete schedule:', error)
  } finally {
    isActionInProgress.value = false
  }
}

async function refreshHistory() {
  isLoadingHistory.value = true
  try {
    // The ExecutionHistory component will handle its own refresh
    await loadSchedule()
  } finally {
    isLoadingHistory.value = false
  }
}

// Utility functions
const formatDateTime = (dateString: string) => _formatDateTime(dateString)

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function formatConfigKey(key: string): string {
  return key.replace(/_/g, ' ')
}

function formatConfigValue(value: any): string {
  if (typeof value === 'object') {
    return JSON.stringify(value, null, 2)
  }
  return String(value)
}

// Watchers
watch(() => props.scheduleId, () => {
  loadSchedule()
}, { immediate: true })

// Lifecycle
onMounted(() => {
  if (scheduleStore.definitions.length === 0) {
    scheduleStore.fetchDefinitions()
  }
})
</script>
