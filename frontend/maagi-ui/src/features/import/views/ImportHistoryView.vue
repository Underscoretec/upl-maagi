<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-8">
      <h1 class="page-title">
        {{ $t('import.history.title') }}
      </h1>
      <p class="mt-2 text-sm text-gray-500">
        {{ $t('import.history.description') }}
      </p>
    </div>

    <!-- Filters -->
    <div class="mb-6 flex flex-col sm:flex-row gap-4">
      <div class="flex-1">
        <label for="type-filter" class="sr-only">{{ $t('import.history.filterByType') }}</label>
        <select
          id="type-filter"
          v-model="filters.type"
          @change="fetchJobs"
          class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="">{{ $t('import.history.allTypes') }}</option>
          <option value="owners">{{ $t('import.types.owners.label') }}</option>
          <option value="properties">{{ $t('import.types.properties.label') }}</option>
          <option value="properties_with_units">{{ $t('import.types.properties_with_units.label') }}</option>
          <option value="leases">{{ $t('import.types.leases.label') }}</option>
          <option value="lease_onboarding">{{ $t('import.types.lease_onboarding.label') }}</option>
          <option value="prospects">{{ $t('import.types.prospects.label') }}</option>
          <option value="renters">{{ $t('import.types.renters.label') }}</option>
          <option value="tax_records">{{ $t('import.types.tax_records.label') }}</option>
          <option value="renter_payments">{{ $t('import.types.renter_payments.label') }}</option>
          <option value="owner_disbursements">{{ $t('import.types.owner_disbursements.label') }}</option>
          <option value="expenses">{{ $t('import.types.expenses.label') }}</option>
          <option value="documents">{{ $t('import.types.documents.label') }}</option>
        </select>
      </div>

      <div class="flex-1">
        <label for="status-filter" class="sr-only">{{ $t('import.history.filterByStatus') }}</label>
        <select
          id="status-filter"
          v-model="filters.status"
          @change="fetchJobs"
          class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 dark:text-white shadow-sm focus:border-primary-500 focus:ring-primary-500"
        >
          <option value="">{{ $t('import.history.allStatuses') }}</option>
          <option value="pending">{{ $t('import.status.pending') }}</option>
          <option value="processing">{{ $t('import.status.processing') }}</option>
          <option value="completed">{{ $t('import.status.completed') }}</option>
          <option value="failed">{{ $t('import.status.failed') }}</option>
        </select>
      </div>

      <button
        type="button"
        @click="clearFilters"
        class="btn-secondary whitespace-nowrap"
      >
        {{ $t('import.history.clearFilters') }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="importStore.isLoadingJobs" class="text-center py-12">
      <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-primary-100 dark:bg-primary-900/20">
        <svg
          class="animate-spin h-8 w-8 text-primary-600 dark:text-primary-400"
          xmlns="http://www.w3.org/2000/svg"
          fill="none"
          viewBox="0 0 24 24"
        >
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </div>
      <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
        {{ $t('import.history.loading') }}
      </p>
    </div>

    <!-- Empty State -->
    <div v-else-if="!importStore.hasJobs" class="text-center py-12">
      <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" aria-hidden="true" />
      <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">
        {{ $t('import.history.noJobs') }}
      </h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ $t('import.history.noJobsDescription') }}
      </p>
    </div>

    <!-- Jobs Table -->
    <div v-else class="bg-white shadow-sm rounded-lg overflow-hidden border border-gray-200">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.date') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.type') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.fileName') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.records') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('import.history.table.progress') }}
              </th>
              <th scope="col" class="relative px-6 py-3">
                <span class="sr-only">{{ $t('import.history.table.actions') }}</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="job in importStore.jobs"
              :key="job.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDate(job.createdAt) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  {{ getTypeLabel(job.type) }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-gray-500">
                <div class="max-w-xs truncate">
                  {{ job.fileName }}
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    getStatusClasses(job.status)
                  ]"
                >
                  {{ getStatusLabel(job.status) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                <div class="text-xs">
                  <div class="text-green-600">✓ {{ job.successfulRecords }}</div>
                  <div v-if="job.failedRecords > 0" class="text-red-600">✗ {{ job.failedRecords }}</div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                <div class="flex items-center">
                  <div class="flex-1 w-16 bg-gray-200 rounded-full h-2 mr-2">
                    <div
                      :class="[
                        'h-2 rounded-full',
                        job.status === 'completed' ? 'bg-green-600' : job.status === 'failed' ? 'bg-red-600' : 'bg-blue-600'
                      ]"
                      :style="{ width: `${getProgress(job)}%` }"
                    ></div>
                  </div>
                  <span class="text-xs">{{ getProgress(job) }}%</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button
                  type="button"
                  @click="viewJobDetails(job)"
                  class="text-primary-600 hover:text-primary-900"
                >
                  {{ $t('import.history.table.viewDetails') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Job Details Modal -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div v-if="showDetailsModal" class="fixed inset-0 z-50">
          <!-- Backdrop -->
          <div
            class="fixed inset-0 bg-gray-900/50 backdrop-blur-sm"
            @click="showDetailsModal = false"
          />

          <!-- Modal Content -->
          <div class="fixed inset-0 overflow-y-auto">
            <div class="flex min-h-full items-center justify-center p-4">
              <div
                class="relative w-full max-w-2xl transform overflow-hidden rounded-xl bg-white shadow-2xl border border-gray-200"
                @click.stop
              >
                <!-- Modal Header -->
                <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
                  <h3 class="text-lg font-semibold text-gray-900">
                    {{ $t('import.history.detailsTitle') }}
                  </h3>
                </div>

                <!-- Modal Body -->
                <div class="p-6">
                  <div v-if="selectedJob" class="space-y-4">
                    <!--
                      For dry-runs: show ONLY the preview report. The standard
                      ImportProgress section is hidden because its "X records
                      imported successfully" copy is misleading — no records
                      were actually written.
                    -->
                    <ImportPreviewReport
                      v-if="selectedJobPreview"
                      :preview="selectedJobPreview"
                    />
                    <ImportProgress
                      v-else
                      :job="selectedJob"
                      @download-error-report="handleDownloadErrorReport"
                      @download-skipped-report="handleDownloadSkippedReport"
                    />
                  </div>
                </div>

                <!-- Modal Footer -->
                <div class="px-6 py-4 border-t border-gray-200 bg-gray-50 flex justify-end">
                  <button
                    type="button"
                    @click="showDetailsModal = false"
                    class="btn-secondary"
                  >
                    {{ $t('common.close') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { DocumentTextIcon } from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import { useImportStore } from '@/stores/import'
import ImportProgress from '../components/ImportProgress.vue'
import ImportPreviewReport from '../components/ImportPreviewReport.vue'
import type { ImportJob, ImportPreviewReport as ImportPreviewReportType } from '@/types/import'

const { t } = useI18n()
const importStore = useImportStore()

// Component state
const filters = ref({
  type: '',
  status: ''
})
const showDetailsModal = ref(false)
const selectedJob = ref<ImportJob | null>(null)
const selectedJobPreview = ref<ImportPreviewReportType | null>(null)

// Methods
async function fetchJobs() {
  const filterParams: any = {}

  if (filters.value.type) filterParams.entityType = filters.value.type
  if (filters.value.status) filterParams.status = filters.value.status

  await importStore.fetchJobs(filterParams)
}

function clearFilters() {
  filters.value = {
    type: '',
    status: ''
  }
  fetchJobs()
}

async function viewJobDetails(job: ImportJob) {
  selectedJob.value = job
  selectedJobPreview.value = null
  showDetailsModal.value = true

  // Attempt to load the report to surface the preview section (if it exists).
  // Errors are intentionally swallowed — the modal still shows job progress data.
  try {
    const report = await importStore.getJobReport(job.id)
    if (report?.preview) {
      selectedJobPreview.value = report.preview
    }
    // Surface per-row skips in the ImportProgress skipped-details table (the
    // same way processingErrors drives the error-details table).
    selectedJob.value = { ...job, skippedRows: report?.skipped ?? [] }
  } catch {
    // Report not available yet — silently ignore
  }
}

function getTypeLabel(type: string): string {
  if (!type) return t('common.unknown')
  const key = `import.types.${type}.label`
  const translated = t(key)
  // If translation key not found, vue-i18n returns the key itself
  return translated === key ? type : translated
}

function getStatusLabel(status: string): string {
  return t(`import.status.${status}`)
}

function getStatusClasses(status: string): string {
  const classes: Record<string, string> = {
    pending: 'bg-gray-100 text-gray-800',
    validating: 'bg-blue-100 text-blue-800',
    processing: 'bg-blue-100 text-blue-800',
    completed: 'bg-green-100 text-green-800',
    failed: 'bg-red-100 text-red-800'
  }
  return classes[status] || classes.pending
}

function getProgress(job: ImportJob): number {
  if (job.totalRecords === 0) return 0
  return Math.round((job.processedRecords / job.totalRecords) * 100)
}

function formatDate(dateString: string): string {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

async function handleDownloadErrorReport() {
  if (!selectedJob.value) return

  try {
    const report = await importStore.getJobReport(selectedJob.value.id)

    // Build CSV from error entries
    const errors = report.errors || []
    if (errors.length === 0) {
      return
    }

    const csvRows = ['Row,Column,Value,Message']
    for (const err of errors) {
      const row = err.row ?? ''
      const col = (err.column || err.field || '').replace(/"/g, '""')
      const val = (err.value || '').replace(/"/g, '""')
      const msg = (err.message || '').replace(/"/g, '""')
      csvRows.push(`${row},"${col}","${val}","${msg}"`)
    }

    const blob = new Blob([csvRows.join('\n')], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `error-report-${selectedJob.value.id.slice(0, 8)}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download error report:', error)
  }
}

async function handleDownloadSkippedReport() {
  if (!selectedJob.value) return

  try {
    const report = await importStore.getJobReport(selectedJob.value.id)

    // Build CSV from skipped entries (duplicates / already-exists / policy-resolved).
    const skipped = report.skipped || []
    if (skipped.length === 0) {
      return
    }

    const csvRows = ['Row,Identifier,Reason']
    for (const s of skipped) {
      const row = s.row ?? ''
      const identifier = (s.identifier || '').replace(/"/g, '""')
      const reason = (s.reason || '').replace(/"/g, '""')
      csvRows.push(`${row},"${identifier}","${reason}"`)
    }

    const blob = new Blob([csvRows.join('\n')], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `skipped-report-${selectedJob.value.id.slice(0, 8)}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download skipped report:', error)
  }
}

// Lifecycle
onMounted(() => {
  fetchJobs()
})
</script>

<style scoped>
.page-title {
  @apply text-2xl font-bold text-gray-800;
}

.btn-secondary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2;
}
</style>
