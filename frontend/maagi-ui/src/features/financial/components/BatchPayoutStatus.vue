<template>
  <div class="space-y-4" data-testid="batch-status">
    <!-- Header row -->
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold text-gray-900">
        {{ t('paymentCenter.batch.runStatus') }}
      </h2>
      <span
        class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
        :class="statusBadgeClass"
        data-testid="batch-status-badge"
      >
        {{ statusLabel }}
      </span>
    </div>

    <!-- Progress bar -->
    <div v-if="batch" class="space-y-1">
      <div class="flex justify-between text-xs text-gray-500">
        <span data-testid="progress-text">
          {{ t('paymentCenter.batch.runStatusProgress', {
            done: batch.succeeded_rows + batch.failed_rows,
            total: batch.total_rows
          }) }}
        </span>
        <span>{{ progressPercent }}%</span>
      </div>
      <div class="w-full bg-gray-200 rounded-full h-2">
        <div
          class="h-2 rounded-full transition-all duration-300"
          :class="progressBarClass"
          :style="{ width: `${progressPercent}%` }"
          data-testid="progress-bar"
        />
      </div>
    </div>

    <!-- Loading state (before first fetch) -->
    <div v-if="!batch && !fetchError" class="py-8 text-center text-sm text-gray-500" data-testid="status-loading">
      <svg class="mx-auto h-5 w-5 animate-spin text-blue-500" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
      </svg>
    </div>

    <!-- Fetch error -->
    <div v-if="fetchError" class="rounded-md bg-red-50 p-3 text-sm text-red-700" data-testid="status-error">
      {{ t('paymentCenter.batch.errorLoading') }}
    </div>

    <!-- Per-owner status table -->
    <div v-if="batch && batch.rows.length > 0" class="overflow-x-auto rounded-lg border border-gray-200">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('paymentCenter.batch.columnOwner') }}
            </th>
            <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('paymentCenter.batch.columnAmount') }}
            </th>
            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
              {{ t('common.status') }}
            </th>
          </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-100">
          <tr
            v-for="row in batch.rows"
            :key="row.owner_id"
            data-testid="status-row"
          >
            <td class="px-4 py-3 text-sm font-medium text-gray-900">{{ row.owner_name }}</td>
            <td class="px-4 py-3 text-sm text-right text-gray-700">
              {{ row.amount ? formatMoney(row.amount) : '—' }}
            </td>
            <td class="px-4 py-3 text-sm text-center">
              <span
                class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                :class="rowStateBadgeClass(row.state)"
                :data-testid="`row-state-${row.state}`"
              >
                {{ rowStateLabel(row.state) }}
              </span>
              <span v-if="row.error_code" class="ml-2 text-xs text-red-500">
                {{ row.error_code }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- P7: statements-generated summary (shown when batch is completed and statements were generated) -->
    <div
      v-if="batch && batch.status === 'completed' && batch.statements_generated > 0"
      class="rounded-md bg-green-50 border border-green-200 p-3 text-sm text-green-800"
      data-testid="statements-summary"
    >
      {{ t('paymentCenter.batch.statementsGeneratedSummary', {
        generated: batch.statements_generated,
        delivered: batch.statements_delivered,
        pending: batch.statements_generated - batch.statements_delivered
      }) }}
    </div>

    <!-- Retry failed rows button -->
    <div
      v-if="batch && canRetry"
      class="flex items-center justify-between rounded-md bg-amber-50 border border-amber-200 p-3"
      data-testid="retry-section"
    >
      <span class="text-sm text-amber-800">
        {{ t('paymentCenter.batch.retryFailed') }}
        ({{ batch.failed_rows }})
      </span>
      <button
        type="button"
        data-testid="retry-btn"
        :disabled="retrying"
        :title="t('paymentCenter.batch.retryFailedTooltip')"
        class="rounded-md bg-amber-600 px-3 py-1.5 text-sm font-semibold text-white shadow-sm hover:bg-amber-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-amber-600 disabled:opacity-50 disabled:cursor-not-allowed"
        @click="handleRetry"
      >
        <span v-if="retrying" class="inline-flex items-center">
          <svg class="animate-spin -ml-1 mr-1.5 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
          </svg>
        </span>
        {{ t('paymentCenter.batch.retryFailedConfirm') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import ownerPaymentService from '@/services/ownerPaymentService'
import type { PaymentBatchDetail, BatchRowState } from '@/types/ownerFinancial'

interface Props {
  batchId: string
}

const props = defineProps<Props>()

const { t } = useI18n()

// ===== STATE =====

const batch = ref<PaymentBatchDetail | null>(null)
const fetchError = ref(false)
const retrying = ref(false)
let pollTimer: ReturnType<typeof setTimeout> | null = null

const POLL_INTERVAL_MS = 3000

// ===== COMPUTED =====

const progressPercent = computed(() => {
  if (!batch.value || batch.value.total_rows === 0) return 0
  const done = batch.value.succeeded_rows + batch.value.failed_rows
  return Math.round((done / batch.value.total_rows) * 100)
})

const progressBarClass = computed(() => {
  if (!batch.value) return 'bg-blue-500'
  switch (batch.value.status) {
    case 'completed': return 'bg-green-500'
    case 'failed': return 'bg-red-500'
    default: return 'bg-blue-500'
  }
})

const statusBadgeClass = computed(() => {
  if (!batch.value) return 'bg-gray-100 text-gray-600'
  const map: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    running: 'bg-blue-100 text-blue-800',
    completed: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800'
  }
  return map[batch.value.status] ?? 'bg-gray-100 text-gray-600'
})

const statusLabel = computed(() => {
  if (!batch.value) return ''
  const map: Record<string, string> = {
    pending: t('paymentCenter.batch.statusQueued'),
    running: t('paymentCenter.batch.statusRunning'),
    completed: t('paymentCenter.batch.statusSucceeded'),
    failed: t('paymentCenter.batch.statusFailed')
  }
  return map[batch.value.status] ?? batch.value.status
})

/** True when batch is done (completed or failed) and has at least one failed row. */
const canRetry = computed(() =>
  batch.value !== null &&
  (batch.value.status === 'completed' || batch.value.status === 'failed') &&
  batch.value.failed_rows > 0
)

// ===== HELPERS =====

function rowStateLabel(state: BatchRowState): string {
  const map: Record<BatchRowState, string> = {
    queued: t('paymentCenter.batch.statusQueued'),
    running: t('paymentCenter.batch.statusRunning'),
    succeeded: t('paymentCenter.batch.statusSucceeded'),
    failed: t('paymentCenter.batch.statusFailed')
  }
  return map[state] ?? state
}

function rowStateBadgeClass(state: BatchRowState): string {
  const map: Record<BatchRowState, string> = {
    queued: 'bg-gray-100 text-gray-700',
    running: 'bg-blue-100 text-blue-800',
    succeeded: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800'
  }
  return map[state] ?? 'bg-gray-100 text-gray-600'
}

// ===== POLLING =====

function isTerminal(status: string): boolean {
  return status === 'completed' || status === 'failed'
}

async function fetchStatus(): Promise<void> {
  try {
    fetchError.value = false
    batch.value = await ownerPaymentService.getPaymentBatchDetail(props.batchId)
  } catch {
    fetchError.value = true
  }
}

function schedulePoll(): void {
  if (pollTimer !== null) return
  pollTimer = setTimeout(async () => {
    pollTimer = null
    await fetchStatus()
    if (batch.value && !isTerminal(batch.value.status)) {
      schedulePoll()
    }
  }, POLL_INTERVAL_MS)
}

function stopPolling(): void {
  if (pollTimer !== null) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
}

// ===== RETRY =====

async function handleRetry(): Promise<void> {
  if (retrying.value) return
  retrying.value = true
  try {
    await ownerPaymentService.retryFailedBatchRows(props.batchId)
    // Re-fetch immediately then resume polling
    await fetchStatus()
    if (batch.value && !isTerminal(batch.value.status)) {
      schedulePoll()
    }
  } finally {
    retrying.value = false
  }
}

// ===== LIFECYCLE =====

onMounted(async () => {
  await fetchStatus()
  if (batch.value && !isTerminal(batch.value.status)) {
    schedulePoll()
  }
})

onUnmounted(() => {
  stopPolling()
})

// If batch ID changes while mounted (edge case), restart
watch(() => props.batchId, async () => {
  stopPolling()
  batch.value = null
  fetchError.value = false
  await fetchStatus()
  const current = batch.value
  if (current !== null && !isTerminal(current.status)) {
    schedulePoll()
  }
})
</script>
