<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6 flex items-center justify-between">
      <h1 class="text-2xl font-bold text-gray-900" data-testid="reports-title">
        {{ t('reports.title') }}
      </h1>
      <div class="flex items-center gap-3">
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-2 text-sm text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
          :disabled="store.isLoading"
          data-testid="refresh-btn"
          @click="refresh"
        >
          <ArrowPathIcon
            class="h-4 w-4"
            :class="{ 'animate-spin': store.isLoading }"
            aria-hidden="true"
          />
          {{ t('common.refresh') || 'Refresh' }}
        </button>
        <router-link
          :to="{ name: 'insights-reports-submit' }"
          class="inline-flex items-center gap-2 px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-md hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
          data-testid="submit-report-link"
        >
          <PlusIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('reports.submit_button') }}
        </router-link>
      </div>
    </div>

    <!-- Other report families — linked, not duplicated. -->
    <section class="mb-6" aria-labelledby="more-reports-title" data-testid="more-reports">
      <h2 id="more-reports-title" class="text-sm font-semibold text-gray-700 mb-3">
        {{ t('reports.more.title') }}
      </h2>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <router-link
          :to="{ name: 'owner-financial-reports' }"
          class="block bg-white rounded-lg border p-4 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="more-owner-reports"
        >
          <p class="text-sm font-medium text-gray-900">{{ t('reports.more.owner_title') }}</p>
          <p class="text-sm text-gray-500">{{ t('reports.more.owner_description') }}</p>
        </router-link>
        <router-link
          v-if="canViewTaxReports"
          :to="{ name: 'property-tax-reports' }"
          class="block bg-white rounded-lg border p-4 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="more-tax-reports"
        >
          <p class="text-sm font-medium text-gray-900">{{ t('reports.more.tax_title') }}</p>
          <p class="text-sm text-gray-500">{{ t('reports.more.tax_description') }}</p>
        </router-link>
      </div>
    </section>

    <!-- KPI cards. Total comes from the server pagination envelope (every page);
         the status breakdowns are computed from the currently loaded page —
         the backend doesn't expose per-status aggregates yet. -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6" data-testid="kpi-block">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900">{{ store.totalJobs }}</p>
        <p class="text-sm text-gray-500">{{ t('reports.list.kpi.total') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-green-600">{{ kpis.ready }}</p>
        <p class="text-sm text-gray-500">{{ t('reports.list.kpi.ready_page') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-red-600">{{ kpis.failed }}</p>
        <p class="text-sm text-gray-500">{{ t('reports.list.kpi.failed_page') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-blue-600">{{ kpis.running }}</p>
        <p class="text-sm text-gray-500">{{ t('reports.list.kpi.running_page') }}</p>
      </div>
    </div>

    <!-- Loading skeleton -->
    <div v-if="store.isLoading && store.jobs.length === 0" class="text-center py-12">
      <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary-600 mx-auto" aria-label="Loading" />
      <p class="mt-3 text-sm text-gray-500">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div
      v-else-if="store.error"
      class="text-center py-12 text-sm text-red-600"
      role="alert"
    >
      {{ store.error }}
    </div>

    <!-- Empty state -->
    <div
      v-else-if="store.jobs.length === 0"
      class="text-center py-16 bg-white rounded-lg border border-dashed border-gray-300"
    >
      <DocumentChartBarIcon class="mx-auto h-12 w-12 text-gray-300" aria-hidden="true" />
      <p class="mt-4 text-sm text-gray-500" data-testid="empty-state">
        {{ t('reports.list.empty') }}
      </p>
      <router-link
        :to="{ name: 'insights-reports-submit' }"
        class="mt-4 inline-flex items-center gap-2 text-sm text-primary-600 hover:text-primary-800"
      >
        {{ t('reports.submit_button') }}
      </router-link>
    </div>

    <!-- Filters + table -->
    <template v-else>
      <!-- Search + status filter — operates on the currently loaded page. -->
      <div class="bg-white rounded-lg border px-4 py-3 mb-4 flex items-center gap-3 flex-wrap" data-testid="filter-bar">
        <div class="relative flex-1 min-w-64">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" aria-hidden="true" />
          <input
            v-model="searchQuery"
            type="text"
            class="w-full pl-9 pr-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
            :placeholder="t('reports.list.search_placeholder')"
            data-testid="search-input"
          />
        </div>
        <select
          v-model="statusFilter"
          class="text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          data-testid="filter-status"
        >
          <option value="">{{ t('reports.list.filter_status_all') }}</option>
          <option value="completed">{{ t('reports.status.completed') }}</option>
          <option value="failed">{{ t('reports.status.failed') }}</option>
          <option value="pending">{{ t('reports.status.pending') }}</option>
          <option value="running">{{ t('reports.status.running') }}</option>
        </select>
        <span class="text-xs text-gray-500" data-testid="filter-count">
          {{ t('reports.list.matching_count', { count: filteredJobs.length, total: store.jobs.length }) }}
        </span>
      </div>

      <div class="bg-white rounded-lg border">
        <!-- Top pagination summary — same chip as the footer, surfaced here
             so users don't have to scroll past 20 rows to discover that
             more pages exist. -->
        <div class="px-6 py-3 border-b border-gray-200 flex items-center justify-between bg-gray-50 rounded-t-lg flex-wrap gap-2">
          <span class="text-sm text-gray-700">
            <span class="font-medium">{{ t('common.page') }} {{ store.currentPage }} {{ t('common.of') }} {{ totalPages }}</span>
            <span class="text-gray-500 ml-2">
              ({{ paginationStart }}–{{ paginationEnd }} / {{ store.totalJobs }})
            </span>
          </span>
          <div class="flex items-center gap-2">
            <button type="button" class="px-2 py-1 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage === 1" :aria-label="t('common.previous')" @click="goToPage(store.currentPage - 1)">
              <ChevronLeftIcon class="h-4 w-4" />
            </button>
            <button type="button" class="px-2 py-1 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage >= totalPages" :aria-label="t('common.next')" @click="goToPage(store.currentPage + 1)">
              <ChevronRightIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200" role="table">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.report_type') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.submitted_at') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.status') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.duration') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.format') }}
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider whitespace-nowrap">
                  {{ t('reports.list.column.action') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="job in filteredJobs"
                :key="job.job_id"
                class="hover:bg-gray-50"
                :data-testid="`job-row-${job.job_id}`"
              >
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                  {{ resolveDisplayName(job.report_type) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatDate(job.submitted_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="statusClass(job.status)"
                    :data-testid="`job-status-${job.job_id}`"
                  >
                    <span
                      v-if="job.status === 'running' || job.status === 'pending'"
                      class="animate-spin h-3 w-3 border border-current border-t-transparent rounded-full"
                      aria-hidden="true"
                    />
                    {{ t(`reports.status.${job.status}`) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatDuration(job.duration_ms) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 uppercase">
                  {{ job.format }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                  <div class="flex justify-end items-center gap-1">
                    <router-link
                      :to="{ name: 'insights-reports-detail', params: { id: job.job_id } }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.action.view')"
                      :aria-label="`${t('reports.action.view')} — ${resolveDisplayName(job.report_type)}`"
                    >
                      <EyeIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <template v-if="job.status === 'completed' && job.format === 'csv'">
                      <button
                        type="button"
                        class="inline-flex items-center justify-center h-8 w-8 rounded-md text-green-600 hover:bg-green-50 hover:text-green-800 focus:outline-none focus:ring-2 focus:ring-green-500"
                        :title="t('reports.action.download')"
                        :aria-label="`${t('reports.action.download')} — ${resolveDisplayName(job.report_type)}`"
                        :data-testid="`download-btn-${job.job_id}`"
                        @click="triggerDownload(job)"
                      >
                        <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
                      </button>
                    </template>
                    <button
                      type="button"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-red-600 hover:bg-red-50 hover:text-red-800 focus:outline-none focus:ring-2 focus:ring-red-500 disabled:opacity-50 disabled:cursor-not-allowed"
                      :title="t('reports.action.delete')"
                      :aria-label="`${t('reports.action.delete')} — ${resolveDisplayName(job.report_type)}`"
                      :data-testid="`delete-btn-${job.job_id}`"
                      :disabled="deletingJobId === job.job_id"
                      @click="openDeleteDialog(job)"
                    >
                      <TrashIcon class="h-4 w-4" aria-hidden="true" />
                    </button>
                  </div>
                </td>
              </tr>
              <tr v-if="filteredJobs.length === 0">
                <td colspan="6" class="px-6 py-8 text-center text-sm text-gray-500">
                  {{ t('reports.list.no_match') }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination footer — always rendered so the Page X of Y info and
             the page-size controls are accessible regardless of how many
             results fit on a single page. -->
        <div
          class="px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg flex-wrap gap-3"
        >
          <div class="flex items-center space-x-2">
            <span class="text-sm font-medium text-gray-700">
              {{ t('common.page') }} {{ store.currentPage }} {{ t('common.of') }} {{ totalPages }}
            </span>
            <span class="text-sm text-gray-500">
              ({{ paginationStart }}–{{ paginationEnd }} / {{ store.totalJobs }})
            </span>
          </div>
          <div class="flex items-center space-x-2">
            <button type="button" class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage === 1" @click="goToPage(1)">{{ t('common.first') }}</button>
            <button type="button" class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage === 1" :aria-label="t('common.previous')" @click="goToPage(store.currentPage - 1)">
              <ChevronLeftIcon class="h-4 w-4" />
            </button>
            <div class="flex items-center space-x-1">
              <button
                v-for="page in visiblePages"
                :key="page"
                type="button"
                :class="[
                  'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                  page === store.currentPage
                    ? 'bg-primary-600 text-white shadow-sm'
                    : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
                ]"
                @click="goToPage(page)"
              >{{ page }}</button>
            </div>
            <button type="button" class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage >= totalPages" :aria-label="t('common.next')" @click="goToPage(store.currentPage + 1)">
              <ChevronRightIcon class="h-4 w-4" />
            </button>
            <button type="button" class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="store.currentPage >= totalPages" @click="goToPage(totalPages)">{{ t('common.last') }}</button>
          </div>
        </div>
      </div>
    </template>

    <!-- Delete confirmation modal -->
    <ConfirmationModal
      v-if="jobToDelete"
      :title="t('reports.action.delete_confirm_title')"
      :message="t('reports.action.delete_confirm', { name: resolveDisplayName(jobToDelete.report_type) })"
      :confirm-text="t('reports.action.delete')"
      :cancel-text="t('common.no') || 'Cancel'"
      is-destructive
      :is-loading="deletingJobId === jobToDelete.job_id"
      @confirm="performDelete"
      @cancel="closeDeleteDialog"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ArrowPathIcon,
  PlusIcon,
  DocumentChartBarIcon,
  EyeIcon,
  TrashIcon,
  ArrowDownTrayIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  MagnifyingGlassIcon,
} from '@heroicons/vue/24/outline'
import { useReportsStore } from '@/stores/reports'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useReportNotifications } from '@/composables/useReportNotifications'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import type { ReportJob, ReportStatus, ReportType } from '@/types/reports'

const { t } = useI18n()
const store = useReportsStore()
const router = useRouter()
const { hasPermission } = useRolePermissions()
const canViewTaxReports = computed(() => hasPermission('tax', 'view'))

useReportNotifications()

const deletingJobId = ref<string | null>(null)
const jobToDelete = ref<ReportJob | null>(null)
const searchQuery = ref('')
const statusFilter = ref<'' | ReportStatus>('')

onMounted(() => {
  store.fetchCatalogue()
  store.fetchJobs()
})

// ---------------------------------------------------------------------------
// KPIs (computed from the loaded page; total comes from server pagination)
// ---------------------------------------------------------------------------

const kpis = computed(() => {
  const out = { ready: 0, failed: 0, running: 0 }
  for (const j of store.jobs) {
    if (j.status === 'completed') out.ready++
    else if (j.status === 'failed') out.failed++
    else if (j.status === 'pending' || j.status === 'queued' || j.status === 'running') out.running++
  }
  return out
})

// ---------------------------------------------------------------------------
// Search + status filter (client-side over the currently loaded page)
// ---------------------------------------------------------------------------

const filteredJobs = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return store.jobs.filter((j) => {
    if (statusFilter.value && j.status !== statusFilter.value) return false
    if (!q) return true
    const name = resolveDisplayName(j.report_type).toLowerCase()
    if (name.includes(q)) return true
    if (matchesSearch(j.format, q)) return true
    if (matchesSearch(j.status, q)) return true
    return false
  })
})

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

const totalPages = computed(() =>
  store.pageSize > 0 ? Math.max(1, Math.ceil(store.totalJobs / store.pageSize)) : 1
)
const paginationStart = computed(() =>
  store.totalJobs === 0 ? 0 : (store.currentPage - 1) * store.pageSize + 1
)
const paginationEnd = computed(() =>
  Math.min(store.currentPage * store.pageSize, store.totalJobs)
)
const visiblePages = computed(() => {
  const pages: number[] = []
  const total = totalPages.value
  const current = store.currentPage
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)
  if (end - start < 4) start = Math.max(1, end - 4)
  for (let i = start; i <= end; i++) pages.push(i)
  return pages
})
function goToPage(page: number): void {
  if (page < 1 || page > totalPages.value || page === store.currentPage) return
  store.fetchJobs(page)
}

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

async function triggerDownload(job: ReportJob): Promise<void> {
  try {
    const result = (await store.fetchResult(job.job_id)) as { download_url?: string }
    if (result.download_url) {
      // Same approach as useExportCsv: hidden <a download> instead of
      // window.location.href so we don't tear down the SPA mid-download.
      const a = document.createElement('a')
      a.href = result.download_url
      a.rel = 'noopener'
      a.download = ''
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
    }
  } catch (err: unknown) {
    const anyErr = err as { status?: number }
    if (anyErr?.status === 410) {
      router.push({ name: 'insights-reports-detail', params: { id: job.job_id } })
    }
  }
}

// ---------------------------------------------------------------------------
// Delete (modal-driven)
// ---------------------------------------------------------------------------

function openDeleteDialog(job: ReportJob): void {
  jobToDelete.value = job
}

function closeDeleteDialog(): void {
  if (deletingJobId.value) return // don't close mid-flight
  jobToDelete.value = null
}

async function performDelete(): Promise<void> {
  if (!jobToDelete.value) return
  const job = jobToDelete.value
  deletingJobId.value = job.job_id
  try {
    await store.deleteJob(job.job_id)
    if (store.jobs.length === 0 && store.currentPage > 1) {
      await store.fetchJobs(store.currentPage - 1)
    }
    jobToDelete.value = null
  } finally {
    deletingJobId.value = null
  }
}

function refresh(): void {
  store.fetchJobs(store.currentPage)
}
</script>
