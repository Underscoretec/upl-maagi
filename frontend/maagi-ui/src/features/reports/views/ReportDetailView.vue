<template>
  <div class="p-6 max-w-5xl mx-auto">
    <!-- Back link -->
    <div class="mb-6">
      <router-link
        :to="{ name: 'analytics-reports' }"
        class="text-sm text-gray-500 hover:text-gray-700 flex items-center gap-1"
      >
        <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
        {{ t('reports.title') }}
      </router-link>
    </div>

    <!-- Loading -->
    <div v-if="store.isLoading && !store.activeJob" class="text-center py-16">
      <div
        class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary-600 mx-auto"
        aria-label="Loading"
      />
      <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
    </div>

    <!-- Error loading job -->
    <div v-else-if="store.error && !store.activeJob" class="text-center py-12 text-sm text-red-600" role="alert">
      {{ store.error }}
    </div>

    <!-- Job detail -->
    <template v-else-if="job">
      <!-- Header card (collapsible metadata) -->
      <div class="bg-white rounded-lg border p-6 mb-6">
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="text-xl font-bold text-gray-900" data-testid="detail-title">
              {{ resolveDisplayName(job.report_type) }}
            </h1>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('reports.list.column.submitted_at') }}: {{ formatDate(job.submitted_at) }}
            </p>
          </div>

          <div class="flex items-center gap-3 flex-shrink-0">
            <!-- Status badge -->
            <span
              class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm font-medium"
              :class="statusClass(job.status)"
              :data-testid="'job-status'"
            >
              <span
                v-if="job.status === 'running' || job.status === 'pending'"
                class="animate-spin h-3 w-3 border border-current border-t-transparent rounded-full"
                aria-hidden="true"
              />
              {{ t(`reports.status.${job.status}`) }}
            </span>

            <!-- Collapse toggle -->
            <button
              type="button"
              class="inline-flex items-center justify-center h-8 w-8 rounded-md text-gray-500 hover:bg-gray-100 hover:text-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500"
              :aria-label="metaExpanded ? t('common.collapse') || 'Collapse' : t('common.expand') || 'Expand'"
              :title="metaExpanded ? t('common.collapse') || 'Collapse' : t('common.expand') || 'Expand'"
              data-testid="meta-toggle"
              @click="metaExpanded = !metaExpanded"
            >
              <ChevronUpIcon v-if="metaExpanded" class="h-4 w-4" aria-hidden="true" />
              <ChevronDownIcon v-else class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- Metadata grid (collapsed by default) -->
        <dl v-if="metaExpanded" class="mt-4 grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
          <div v-if="job.format">
            <dt class="text-gray-600">{{ t('reports.list.column.format') }}</dt>
            <dd class="font-semibold uppercase text-gray-900">{{ job.format }}</dd>
          </div>
          <div v-if="job.granularity">
            <dt class="text-gray-600">{{ t('reports.submit.granularity_label') }}</dt>
            <dd class="font-semibold text-gray-900">{{ t(`reports.submit.granularity.${job.granularity}`) }}</dd>
          </div>
          <div v-if="job.started_at">
            <dt class="text-gray-600">{{ t('reports.detail.started') }}</dt>
            <dd class="font-semibold text-gray-900">{{ formatDate(job.started_at) }}</dd>
          </div>
          <div v-if="job.completed_at">
            <dt class="text-gray-600">{{ t('reports.detail.completed') }}</dt>
            <dd class="font-semibold text-gray-900">{{ formatDate(job.completed_at) }}</dd>
          </div>
          <div v-if="job.duration_ms !== undefined">
            <dt class="text-gray-600">{{ t('reports.list.column.duration') }}</dt>
            <dd class="font-semibold text-gray-900">{{ formatDuration(job.duration_ms) }}</dd>
          </div>
          <div v-if="job.row_count !== undefined">
            <dt class="text-gray-600">{{ t('reports.detail.rows') }}</dt>
            <dd class="font-semibold text-gray-900">{{ job.row_count.toLocaleString() }}</dd>
          </div>
          <div v-if="job.result_expires_at">
            <dt class="text-gray-600">{{ t('reports.detail.expires') }}</dt>
            <dd class="font-semibold text-gray-900">{{ formatDate(job.result_expires_at) }}</dd>
          </div>
        </dl>
      </div>

      <!-- IN PROGRESS state -->
      <div
        v-if="job.status === 'pending' || job.status === 'queued' || job.status === 'running'"
        class="bg-blue-50 border border-blue-200 rounded-lg p-6 text-center"
        data-testid="in-progress-block"
      >
        <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600 mx-auto" aria-hidden="true" />
        <p class="mt-4 text-sm text-blue-800">{{ t('reports.detail.in_progress') }}</p>
      </div>

      <!-- FAILED state -->
      <div
        v-else-if="job.status === 'failed'"
        class="bg-red-50 border border-red-200 rounded-lg p-6"
        role="alert"
        data-testid="failed-block"
      >
        <p class="text-sm text-red-700">
          {{ t('reports.detail.failed', { error: job.error_message ?? 'Unknown error' }) }}
        </p>
      </div>

      <!-- COMPLETED state -->
      <template v-else-if="job.status === 'completed'">

        <!-- CSV download button — repeatable. The backend returns a presigned
             URL valid until result_expires_at; we navigate via window.location
             so the browser downloads directly from Garage / S3. -->
        <div v-if="job.format === 'csv'" class="bg-white rounded-lg border p-6 mb-6" data-testid="csv-download-block">
          <p class="text-sm text-gray-700 mb-4">
            {{ t('reports.detail.csv_ready_repeatable') }}
          </p>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 bg-green-600 text-white text-sm font-medium rounded-md hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2 disabled:opacity-50"
            :disabled="store.isFetchingResult"
            data-testid="csv-download-btn"
            @click="handleCsvDownload"
          >
            <span
              v-if="store.isFetchingResult"
              class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full"
              aria-hidden="true"
            />
            <ArrowDownTrayIcon v-else class="h-4 w-4" aria-hidden="true" />
            {{ t('reports.action.download') }}
          </button>
        </div>

        <!-- Already-downloaded message (410) -->
        <div
          v-else-if="resultGone"
          class="bg-amber-50 border border-amber-200 rounded-lg p-6"
          role="alert"
          data-testid="result-gone-block"
        >
          <p class="text-sm text-amber-800">{{ t('reports.detail.already_downloaded') }}</p>
        </div>

        <!-- JSON result viewer -->
        <template v-else-if="job.format === 'json'">
          <!-- Load result on first view -->
          <div v-if="store.isFetchingResult" class="text-center py-10">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto" aria-hidden="true" />
            <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
          </div>

          <!-- Result: renter_balances -->
          <RenterBalancesResultView
            v-else-if="job.report_type === 'renter_balances' && renterResult"
            :result="renterResult"
          />

          <!-- Result: owner_disbursements -->
          <OwnerDisbursementsResultView
            v-else-if="job.report_type === 'owner_disbursements' && ownerResult"
            :result="ownerResult"
          />

          <!-- Result: expenses_by_bearer -->
          <ExpensesBearerResultView
            v-else-if="job.report_type === 'expenses_by_bearer' && expensesResult"
            :result="expensesResult"
          />
        </template>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ChevronLeftIcon, ChevronDownIcon, ChevronUpIcon, ArrowDownTrayIcon } from '@heroicons/vue/24/outline'
import { useReportsStore } from '@/stores/reports'
import { useReportNotifications } from '@/composables/useReportNotifications'
import type {
  ReportStatus,
  ReportType,
  RenterBalancesResult,
  OwnerDisbursementsResult,
  ExpensesByBearerResult,
} from '@/types/reports'

// Lazy inline sub-components to keep this file manageable
import RenterBalancesResultView from '../components/RenterBalancesResultView.vue'
import OwnerDisbursementsResultView from '../components/OwnerDisbursementsResultView.vue'
import ExpensesBearerResultView from '../components/ExpensesBearerResultView.vue'

const { t } = useI18n()
const route = useRoute()
const store = useReportsStore()

// Route prop: the job ID
const jobId = computed(() => route.params.id as string)

// `resultGone` is a defensive fallback for older backends that may still
// return 410 — the current backend (post-2026-05-09) treats CSV downloads as
// repeatable until result_expires_at fires.
const resultGone = ref(false)
// Metadata grid is collapsed by default — totals + table are the headline.
const metaExpanded = ref(false)

const job = computed(() => store.activeJob)

// Derived typed result views — store.activeResult IS the rollup payload
// directly (the API service returns the rollup unwrapped per
// CLAUDE-API-GUIDELINES). The narrowing cast picks the right shape based
// on the job's report_type.
const renterResult = computed(() =>
  store.activeResult as RenterBalancesResult | undefined
)
const ownerResult = computed(() =>
  store.activeResult as OwnerDisbursementsResult | undefined
)
const expensesResult = computed(() =>
  store.activeResult as ExpensesByBearerResult | undefined
)

// Subscribe to SSE for reactive updates
useReportNotifications()

onMounted(async () => {
  store.clearActiveJob()
  await store.fetchJob(jobId.value)
  await store.fetchCatalogue()
})

onUnmounted(() => {
  store.clearActiveJob()
})

// Track in-flight result fetches so the watch and the SSE-driven re-render
// can't race into a second call (which would trip the once-only 410 guard).
let resultFetchInitiated = false

// Fires immediately on mount AND when the SSE event flips status to completed.
// `immediate: true` covers the case where fetchJob() above already populated
// activeJob with status='completed' before this watcher registered.
watch(
  () => store.activeJob?.status,
  async (status) => {
    if (
      status === 'completed' &&
      store.activeJob?.format === 'json' &&
      !store.activeResult &&
      !resultFetchInitiated &&
      !store.activeJob?.first_downloaded_at
    ) {
      resultFetchInitiated = true
      await fetchJsonResult()
    }
  },
  { immediate: true }
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function resolveDisplayName(type: ReportType): string {
  const key = `reports.agency.${type}.display_name`
  return t(key) !== key ? t(key) : type
}

function formatDate(iso?: string): string {
  if (!iso) return '—'
  return new Date(iso).toLocaleString()
}

function formatDuration(ms?: number): string {
  if (ms === undefined || ms === null) return '—'
  if (ms < 1000) return `${ms} ms`
  return `${(ms / 1000).toFixed(1)} s`
}

function statusClass(status: ReportStatus): string {
  const map: Record<ReportStatus, string> = {
    pending: 'bg-gray-100 text-gray-700',
    queued: 'bg-gray-100 text-gray-700',
    running: 'bg-blue-100 text-blue-700',
    completed: 'bg-green-100 text-green-700',
    failed: 'bg-red-100 text-red-700',
  }
  return map[status] ?? 'bg-gray-100 text-gray-600'
}

async function fetchJsonResult(): Promise<void> {
  try {
    await store.fetchResult(jobId.value)
  } catch (err: unknown) {
    const anyErr = err as { status?: number }
    if (anyErr?.status === 410) {
      resultGone.value = true
    }
  }
}

async function handleCsvDownload(): Promise<void> {
  try {
    // Backend returns { download_url, format, ... } for storage-backed results.
    // Open the presigned URL via window.location so the browser navigates
    // straight to Garage / S3 — an axios XHR would trigger a CORS preflight
    // that the storage bucket rejects. The result endpoint no longer enforces
    // a one-shot policy, so this is safe to retry.
    const result = (await store.fetchResult(jobId.value)) as { download_url?: string }
    if (result.download_url) {
      window.location.href = result.download_url
    }
  } catch (err: unknown) {
    const anyErr = err as { status?: number }
    if (anyErr?.status === 410) {
      // Legacy fallback for older backends that still enforced once-only on
      // CSV. The current backend does not return 410 on the result endpoint.
      resultGone.value = true
    }
  }
}
</script>
