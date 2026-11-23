<template>
  <div class="execution-history">
    <!-- Loading State -->
    <div v-if="isLoading && !executions.length" class="flex items-center justify-center py-8">
      <div class="text-center">
        <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <p class="mt-2 text-sm text-gray-600">Loading execution history...</p>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!executions.length" class="text-center py-8">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
      </svg>
      <p class="mt-2 text-sm text-gray-600">No execution history available</p>
      <p class="text-xs text-gray-500">This schedule hasn't run yet</p>
    </div>

    <!-- Executions Table -->
    <div v-else class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Execution Time
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Status
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Duration
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Items
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              Details
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
          <tr
            v-for="execution in executions"
            :key="execution.id"
            class="hover:bg-gray-50 transition-colors"
          >
            <!-- Execution Time -->
            <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-900">
              <div>
                {{ formatDate(execution.executed_at) }}
              </div>
              <div class="text-xs text-gray-500">
                {{ formatTime(execution.executed_at) }}
              </div>
            </td>

            <!-- Status -->
            <td class="px-4 py-4 whitespace-nowrap">
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="getStatusClasses(execution.status)"
              >
                <svg
                  v-if="execution.status === 'completed'"
                  class="w-3 h-3 mr-1"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                </svg>
                <svg
                  v-else-if="execution.status === 'failed'"
                  class="w-3 h-3 mr-1"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                <svg
                  v-else-if="execution.status === 'processing'"
                  class="w-3 h-3 mr-1 animate-spin"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ capitalize(execution.status) }}
              </span>
            </td>

            <!-- Duration -->
            <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-900">
              <span v-if="execution.duration_ms">
                {{ formatDuration(execution.duration_ms) }}
              </span>
              <span v-else class="text-gray-400">
                -
              </span>
            </td>

            <!-- Items Processed -->
            <td class="px-4 py-4 whitespace-nowrap text-sm">
              <div class="flex flex-col gap-1">
                <div class="text-gray-900">
                  {{ execution.items_processed }} total
                </div>
                <div class="flex items-center gap-2 text-xs">
                  <span class="text-green-600">
                    ✓ {{ execution.items_successful }}
                  </span>
                  <span v-if="execution.items_failed > 0" class="text-red-600">
                    ✗ {{ execution.items_failed }}
                  </span>
                </div>
              </div>
            </td>

            <!-- Details -->
            <td class="px-4 py-4 text-sm">
              <div class="flex items-center gap-2">
                <!-- Error message if failed -->
                <button
                  v-if="execution.error_message"
                  @click="showErrorDetails(execution)"
                  class="text-red-600 hover:text-red-700 font-medium transition-colors"
                  title="View error details"
                >
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </button>

                <!-- Event reference -->
                <span v-if="execution.event_id" class="text-xs text-gray-500 font-mono">
                  Event: {{ execution.event_id.substring(0, 8) }}...
                </span>

                <!-- View full details -->
                <button
                  @click="showFullDetails(execution)"
                  class="text-blue-600 hover:text-blue-700 transition-colors"
                  title="View full execution details"
                >
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Pagination Controls (if needed) -->
      <div v-if="hasMore" class="px-4 py-3 bg-gray-50 border-t border-gray-200 flex items-center justify-between">
        <div class="text-sm text-gray-700">
          Showing {{ executions.length }} of {{ totalCount }} executions
        </div>
        <button
          @click="loadMore"
          :disabled="isLoading"
          class="px-4 py-2 text-sm font-medium text-blue-600 hover:text-blue-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          Load More
        </button>
      </div>
    </div>

    <!-- Error Details Modal -->
    <div
      v-if="selectedExecution"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="closeDetails"
    >
      <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity"></div>
      <div class="flex min-h-screen items-center justify-center p-4">
        <div
          class="relative w-full max-w-3xl bg-white rounded-lg shadow-xl transform transition-all"
          @click.stop
        >
          <!-- Modal Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
            <h3 class="text-lg font-semibold text-gray-900">
              Execution Details
            </h3>
            <button
              @click="closeDetails"
              class="text-gray-400 hover:text-gray-600 transition-colors"
            >
              <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <!-- Modal Content -->
          <div class="px-6 py-4 space-y-4 max-h-96 overflow-y-auto">
            <!-- Execution Summary -->
            <div class="grid grid-cols-2 gap-4">
              <div>
                <p class="text-sm font-medium text-gray-600">Execution Time</p>
                <p class="mt-1 text-sm text-gray-900">{{ formatDateTime(selectedExecution.executed_at) }}</p>
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600">Status</p>
                <p class="mt-1">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getStatusClasses(selectedExecution.status)"
                  >
                    {{ capitalize(selectedExecution.status) }}
                  </span>
                </p>
              </div>
              <div v-if="selectedExecution.duration_ms">
                <p class="text-sm font-medium text-gray-600">Duration</p>
                <p class="mt-1 text-sm text-gray-900">{{ formatDuration(selectedExecution.duration_ms) }}</p>
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600">Items Processed</p>
                <p class="mt-1 text-sm text-gray-900">
                  {{ selectedExecution.items_processed }} ({{ selectedExecution.items_successful }} successful, {{ selectedExecution.items_failed }} failed)
                </p>
              </div>
            </div>

            <!-- Error Message -->
            <div v-if="selectedExecution.error_message" class="p-4 bg-red-50 border border-red-200 rounded-lg">
              <p class="text-sm font-medium text-red-900 mb-2">Error Message</p>
              <pre class="text-xs text-red-800 font-mono whitespace-pre-wrap">{{ selectedExecution.error_message }}</pre>
            </div>

            <!-- Execution Errors -->
            <div v-if="selectedExecution.execution_errors && selectedExecution.execution_errors.length > 0" class="space-y-2">
              <p class="text-sm font-medium text-gray-900">Detailed Errors ({{ selectedExecution.execution_errors.length }})</p>
              <div class="space-y-2 max-h-48 overflow-y-auto">
                <div
                  v-for="(error, index) in selectedExecution.execution_errors"
                  :key="index"
                  class="p-3 bg-red-50 border border-red-200 rounded text-xs font-mono"
                >
                  {{ typeof error === 'string' ? error : JSON.stringify(error, null, 2) }}
                </div>
              </div>
            </div>

            <!-- Event Reference -->
            <div v-if="selectedExecution.event_id">
              <p class="text-sm font-medium text-gray-600">Event ID</p>
              <p class="mt-1 text-sm text-gray-900 font-mono">{{ selectedExecution.event_id }}</p>
            </div>

            <!-- Metadata -->
            <div v-if="selectedExecution.metadata && Object.keys(selectedExecution.metadata).length > 0">
              <p class="text-sm font-medium text-gray-900 mb-2">Metadata</p>
              <pre class="text-xs text-gray-800 bg-gray-50 border border-gray-200 rounded p-3 overflow-x-auto">{{ JSON.stringify(selectedExecution.metadata, null, 2) }}</pre>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="px-6 py-4 border-t border-gray-200 flex justify-end">
            <button
              @click="closeDetails"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useScheduleStore } from '@/stores/scheduling'
import type { ScheduleExecution } from '@/types/scheduling/schedule.types'
import { formatTimestamp, formatCalendarDate } from '@/utils/date'

interface Props {
  scheduleId: string
  limit?: number
  autoRefresh?: boolean
  refreshInterval?: number
}

const props = withDefaults(defineProps<Props>(), {
  limit: 10,
  autoRefresh: false,
  refreshInterval: 30000, // 30 seconds
})

// Store
const scheduleStore = useScheduleStore()

// Local state
const executions = ref<ScheduleExecution[]>([])
const isLoading = ref(false)
const selectedExecution = ref<ScheduleExecution | null>(null)
const hasMore = ref(false)
const totalCount = ref(0)
const currentPage = ref(1)
let refreshTimer: NodeJS.Timeout | null = null

// Methods
async function loadExecutions() {
  isLoading.value = true
  try {
    const result = await scheduleStore.fetchExecutionHistory(props.scheduleId, {
      limit: props.limit,
      offset: 0,
    })

    executions.value = result.executions
    totalCount.value = result.total
    hasMore.value = result.total > props.limit
  } catch (error) {
    console.error('Failed to load execution history:', error)
  } finally {
    isLoading.value = false
  }
}

async function loadMore() {
  isLoading.value = true
  try {
    const offset = executions.value.length
    const result = await scheduleStore.fetchExecutionHistory(props.scheduleId, {
      limit: props.limit,
      offset,
    })

    executions.value.push(...result.executions)
    hasMore.value = executions.value.length < result.total
  } catch (error) {
    console.error('Failed to load more executions:', error)
  } finally {
    isLoading.value = false
  }
}

function showErrorDetails(execution: ScheduleExecution) {
  selectedExecution.value = execution
}

function showFullDetails(execution: ScheduleExecution) {
  selectedExecution.value = execution
}

function closeDetails() {
  selectedExecution.value = null
}

function getStatusClasses(status: string): string {
  switch (status) {
    case 'completed':
      return 'bg-green-100 text-green-800'
    case 'failed':
      return 'bg-red-100 text-red-800'
    case 'processing':
      return 'bg-blue-100 text-blue-800'
    case 'triggered':
      return 'bg-gray-100 text-gray-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function formatDateTime(dateString: string): string {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' } })
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

function formatTime(dateString: string): string {
  return formatTimestamp(dateString, { format: { hour: '2-digit', minute: '2-digit', second: '2-digit' } })
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  const minutes = Math.floor(ms / 60000)
  const seconds = ((ms % 60000) / 1000).toFixed(0)
  return `${minutes}m ${seconds}s`
}

function capitalize(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1)
}

function startAutoRefresh() {
  if (props.autoRefresh && !refreshTimer) {
    refreshTimer = setInterval(() => {
      loadExecutions()
    }, props.refreshInterval)
  }
}

function stopAutoRefresh() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

// Watchers
watch(() => props.scheduleId, () => {
  loadExecutions()
})

watch(() => props.autoRefresh, (newValue) => {
  if (newValue) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
})

// Lifecycle
onMounted(() => {
  loadExecutions()
  if (props.autoRefresh) {
    startAutoRefresh()
  }
})

// Cleanup
import { onUnmounted } from 'vue'
onUnmounted(() => {
  stopAutoRefresh()
})
</script>
