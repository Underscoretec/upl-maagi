<script setup lang="ts">
import { ref, computed, watch, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  Upload,
  Download,
  AlertCircle,
  CheckCircle,
  FileText,
  Loader2,
  Database,
  Users,
  Building2,
  UserRound,
  FileCheck,
  CalendarClock,
} from 'lucide-vue-next'
import { importApi, type ImportJobStatus, type EntityType, type ImportPreviewReport, type ImportJob } from '@/services/importApi'
import DatePicker from '@/components/ui/DatePicker.vue'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import { toast } from '@/utils/toast'

const props = withDefaults(
  defineProps<{
    isOpen: boolean
    /** When set, modal will pre-load this file (e.g. from drop on card). */
    initialFile?: File | null
  }>(),
  { initialFile: null }
)

const emit = defineEmits<{
  close: []
  success: [count: number]
}>()

const { t } = useTranslation()

const currentStep = ref<'upload' | 'preview' | 'importing' | 'complete'>('upload')
const selectedFile = ref<File | null>(null)
const isProcessing = ref(false)
const isValidating = ref(false)
const errorMessage = ref('')
const importJobId = ref<string | null>(null)

type PaymentScheduleMode = 'generateAll' | 'skip' | 'fromDate'
const paymentScheduleMode = ref<PaymentScheduleMode>('generateAll')
const scheduleFromDate = ref<string>('')
const importStatus = ref<{
  status: ImportJobStatus
  progress: number
  total_rows: number
  processed_rows: number
  successful_rows: number
  failed_rows: number
} | null>(null)

/**
 * Backend dry-run report. The entire preview step renders from this — the
 * client no longer parses or validates the CSV itself; the backend's dry-run
 * is the single source of truth for valid/invalid counts and rejection reasons.
 */
const previewReport = ref<ImportPreviewReport | null>(null)
const previewJobId = ref<string | null>(null)

const validRowCount = computed(() => previewReport.value?.valid_rows ?? 0)
const rejectedRowCount = computed(() => previewReport.value?.rejected_rows ?? 0)
const totalRowCount = computed(() => previewReport.value?.total_rows ?? 0)
const wouldCreateEntries = computed(() =>
  Object.entries(previewReport.value?.would_create ?? {}),
)
const wouldUseExistingEntries = computed(() =>
  Object.entries(previewReport.value?.would_use_existing ?? {}),
)
const rejectionReasonEntries = computed(() => {
  const r = previewReport.value?.rejection_reasons ?? {}
  return Object.entries(r).map(([reason, count]) => ({ reason, count }))
})
const previewWarnings = computed(() => previewReport.value?.warnings ?? [])
const paymentSchedulePreview = computed(() => previewReport.value?.payment_schedule)
const importResult = ref<{
  successful: number
  failed: number
  owners_created: number
  properties_created: number
  renters_created: number
  leases_created: number
  errors: Array<{ row: number; message: string }>
} | null>(null)

let pollingInterval: ReturnType<typeof setInterval> | null = null
let legacyImportRealtimeUnsub: (() => void) | null = null

const { connect, subscribe: subscribeRealtime } = useBulkImportRealtime()

const canProceed = computed(
  () => validRowCount.value > 0 && !isProcessing.value && !isValidating.value,
)

const statusLabel = computed(() => {
  const s = (importStatus.value?.status as string) || 'pending'
  const map: Record<string, string> = {
    pending: t('import.progress.pendingTitle', 'Pending'),
    validating: t('import.progress.validatingTitle', 'Validating'),
    processing: t('import.progress.processingTitle', 'Processing'),
    completed: t('import.progress.completedTitle', 'Completed'),
    failed: t('import.progress.failedTitle', 'Failed'),
    cancelled: t('import.progress.cancelledTitle', 'Cancelled'),
  }
  return map[s] ?? s
})

const handleFileSelect = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (!file) return

  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: 'toasts.import.invalidFile',
      fallback: 'Please select a CSV file',
    }, { timeout: 3000 })
    return
  }

  selectedFile.value = file
  await runDryRunPreview(file)
}

watch(
  () => [props.isOpen, props.initialFile] as const,
  async ([isOpen, file]) => {
    if (isOpen && file) {
      selectedFile.value = file
      await runDryRunPreview(file)
    }
  },
  { immediate: true }
)

/**
 * Submit the file to the backend in dry-run mode, poll until done, then
 * fetch the report. The preview UI binds to `previewReport`. This replaces
 * the previous client-side CSV parser + validator, which was producing
 * incorrect counts because its rules drifted from the backend processor.
 */
async function runDryRunPreview(file: File): Promise<void> {
  isValidating.value = true
  errorMessage.value = ''
  previewReport.value = null
  previewJobId.value = null
  currentStep.value = 'preview'

  try {
    const response = await importApi.createImportJob(file, 'legacy_combo', {
      skipDuplicates: true,
      continueOnError: true,
      dryRun: true,
      skipPaymentSchedule: paymentScheduleMode.value === 'skip',
      generateScheduleFromDate:
        paymentScheduleMode.value === 'fromDate' && scheduleFromDate.value
          ? scheduleFromDate.value
          : undefined,
    })

    const r = response as unknown as {
      data?: { job?: { id?: string } }
      id?: string
      job?: { id?: string }
    }
    const jobId = r.data?.job?.id || r.id || r.job?.id
    if (!jobId) throw new Error('Failed to get job ID from dry-run response')

    previewJobId.value = jobId
    const finalJob = await pollJobUntilDone(jobId)
    if (finalJob.status === 'failed' || finalJob.status === 'cancelled') {
      throw new Error(t('common.import.legacy.previewFailed', 'Dry-run preview failed on the backend.'))
    }

    const report = await importApi.getImportJobReport(jobId)
    if (!report.preview) {
      throw new Error(t('common.import.legacy.previewMissing', 'Backend did not return a preview report.'))
    }
    previewReport.value = report.preview
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    console.error('Dry-run preview failed:', err)
    errorMessage.value = msg
    toast.error({
      key: 'toasts.import.previewFailed',
      fallback: msg || 'Failed to generate preview',
    })
    currentStep.value = 'upload'
  } finally {
    isValidating.value = false
  }
}

async function pollJobUntilDone(jobId: string): Promise<ImportJob> {
  const maxIterations = 150 // ~5 min at 2s
  for (let i = 0; i < maxIterations; i++) {
    await new Promise((r) => setTimeout(r, 2000))
    const status = await importApi.getImportJobStatus(jobId)
    const job = status.data
    if (['completed', 'failed', 'cancelled'].includes(job.status)) return job
  }
  throw new Error('Preview timed out — please retry.')
}

const downloadTemplate = async () => {
  try {
    const entityType: EntityType = 'legacy_combo'
    const blob = await importApi.downloadTemplate(entityType)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'legacy-combo-import-template.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error({
      key: 'import.errors.downloadTemplateFailed',
      fallback: 'Failed to download template',
    })
  }
}

const handleImport = async () => {
  if (!canProceed.value || !selectedFile.value) return

  isProcessing.value = true
  currentStep.value = 'importing'
  errorMessage.value = ''

  importStatus.value = {
    status: 'processing' as ImportJobStatus,
    progress: 0,
    total_rows: 0,
    processed_rows: 0,
    successful_rows: 0,
    failed_rows: 0,
  }

  try {
    // Create import job using the standard import API. Preview already ran on
    // upload as a dry-run, so this is always a real commit (dryRun: false).
    const response = await importApi.createImportJob(selectedFile.value, 'legacy_combo', {
      skipDuplicates: true,
      continueOnError: true,
      dryRun: false,
      skipPaymentSchedule: paymentScheduleMode.value === 'skip',
      generateScheduleFromDate:
        paymentScheduleMode.value === 'fromDate' && scheduleFromDate.value
          ? scheduleFromDate.value
          : undefined,
    })

    // Extract job ID from response
    const jobId = response.data?.job?.id || response.id || (response as { job?: { id?: string } }).job?.id
    if (!jobId) {
      throw new Error('Failed to get job ID from import response')
    }

    importJobId.value = jobId

    // Background completion: subscribe to WebSocket so user can close and still get notified
    connect()
    let unsubRealtime: (() => void) | null = null
    unsubRealtime = subscribeRealtime(jobId, (update) => {
      if (!['completed', 'failed', 'cancelled'].includes(update.new_status)) return
      if (unsubRealtime) {
        unsubRealtime()
        unsubRealtime = null
        legacyImportRealtimeUnsub = null
      }
      const successCount = update.successful_records ?? update.success_count ?? 0
      const failedCount = update.failed_records ?? update.failed_count ?? 0
      if (update.new_status === 'completed' && successCount > 0) {
        const fileName = selectedFile.value?.name ?? ''
        if (failedCount > 0) {
          toast.warning({
            key: 'import.toast.importCompletedWithErrors',
            fallback: `${successCount} records imported, ${failedCount} failed`,
            params: { successCount, failedCount, fileName },
          })
        } else {
          toast.success({
            key: 'import.toast.importCompleted',
            fallback: `Successfully imported ${successCount} records from ${fileName}`,
            params: { count: successCount, fileName },
          })
        }
        emit('success', successCount)
      } else if (update.new_status === 'failed') {
        toast.error({
          key: 'import.toast.importFailed',
          fallback: update.message || 'Legacy import failed',
        })
      } else if (update.new_status === 'cancelled') {
        toast.info({
          key: 'import.toast.importCancelled',
          fallback: 'Legacy import was cancelled',
        })
      }
    })
    legacyImportRealtimeUnsub = unsubRealtime

    toast.success({
      key: 'import.toast.importStarted',
      fallback: `Import of ${selectedFile.value?.name ?? 'file'} (${t('common.import.page.jobTypes.legacySystem', 'Legacy system')}) has started and will be processed in the background.`,
      params: {
        fileName: selectedFile.value?.name ?? '',
        entityType: t('common.import.page.jobTypes.legacySystem', 'Legacy system'),
      },
    })

    // Poll for status updates (only while modal is open; background completion is via WebSocket)
    pollingInterval = setInterval(async () => {
      try {
        const statusResponse = await importApi.getImportJobStatus(jobId)
        const job = statusResponse.data

        importStatus.value = {
          status: job.status,
          progress: job.total_rows > 0 ? Math.round((job.processed_records || 0) / job.total_rows * 100) : 0,
          total_rows: job.total_rows || 0,
          processed_rows: job.processed_records || 0,
          successful_rows: job.successful_records || 0,
          failed_rows: job.failed_records || 0,
        }

        if (job.status === 'completed' || job.status === 'failed' || job.status === 'cancelled') {
          if (pollingInterval) {
            clearInterval(pollingInterval)
            pollingInterval = null
          }
          if (legacyImportRealtimeUnsub) {
            legacyImportRealtimeUnsub()
            legacyImportRealtimeUnsub = null
          }

          importResult.value = {
            successful: job.successful_records || 0,
            failed: job.failed_records || 0,
            owners_created: 0, // Backend doesn't provide detailed counts
            properties_created: 0,
            renters_created: 0,
            leases_created: 0,
            errors: [],
          }

          currentStep.value = 'complete'
          isProcessing.value = false

          if (job.status === 'completed' && (job.successful_records || 0) > 0) {
            emit('success', job.successful_records || 0)
            const successCount = job.successful_records || 0
            const failedCount = job.failed_records || 0
            const fileName = selectedFile.value?.name ?? ''
            if (failedCount > 0) {
              toast.warning({
                key: 'import.toast.importCompletedWithErrors',
                fallback: `${successCount} records imported, ${failedCount} failed`,
                params: { successCount, failedCount, fileName },
              })
            } else {
              toast.success({
                key: 'import.toast.importCompleted',
                fallback: `Successfully imported ${successCount} records from ${fileName}`,
                params: { count: successCount, fileName },
              })
            }
          } else if (job.status === 'failed') {
            toast.error({
              key: 'import.toast.importFailed',
              fallback: 'Import failed',
            })
          }
        }
      } catch (pollError) {
        console.error('Error polling job status:', pollError)
      }
    }, 2000)

  } catch (error: unknown) {
    console.error('Bulk import failed:', error)

    const errorObj = error as Error
    const errorMessageText = errorObj?.message || 'Import failed'

    errorMessage.value = errorMessageText
    currentStep.value = 'preview'
    isProcessing.value = false

    importStatus.value = {
      status: 'failed' as ImportJobStatus,
      progress: 0,
      total_rows: 0,
      processed_rows: 0,
      successful_rows: 0,
      failed_rows: 0,
    }

    toast.error({
      key: 'import.toast.importFailed',
      fallback: errorMessageText,
    })

    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }
}

onUnmounted(() => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
})

const handleClose = () => {
  // Always allow close; import continues in background and user gets a toast when done
  resetModal()
  emit('close')
}

const resetModal = () => {
  currentStep.value = 'upload'
  selectedFile.value = null
  previewReport.value = null
  previewJobId.value = null
  importResult.value = null
  errorMessage.value = ''
  importJobId.value = null
  importStatus.value = null
  paymentScheduleMode.value = 'generateAll'
  scheduleFromDate.value = ''

  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
}

const goBack = () => {
  if (currentStep.value === 'preview') {
    currentStep.value = 'upload'
    selectedFile.value = null
    previewReport.value = null
    previewJobId.value = null
  }
}

const rowsCountText = computed(() => {
  if (!importStatus.value || importStatus.value.total_rows <= 0) return t('common.import.legacy.initializing', 'Initializing...')
  return t('common.import.legacy.rowsCount', '{{processed}} / {{total}} rows', {
    processed: importStatus.value.processed_rows,
    total: importStatus.value.total_rows,
  })
})

/**
 * Friendly label for backend entity keys in `would_create` / `would_use_existing`.
 * Falls back to the raw key when an entry isn't translated.
 */
function entityLabel(key: string): string {
  const labels: Record<string, string> = {
    owner: t('common.import.legacy.entities.owner', 'Owners'),
    owners: t('common.import.legacy.entities.owner', 'Owners'),
    property: t('common.import.legacy.entities.property', 'Properties'),
    properties: t('common.import.legacy.entities.property', 'Properties'),
    renter: t('common.import.legacy.entities.renter', 'Renters'),
    renters: t('common.import.legacy.entities.renter', 'Renters'),
    lease: t('common.import.legacy.entities.lease', 'Leases'),
    leases: t('common.import.legacy.entities.lease', 'Leases'),
    unit: t('common.import.legacy.entities.unit', 'Units'),
    units: t('common.import.legacy.entities.unit', 'Units'),
    payment: t('common.import.legacy.entities.payment', 'Payments'),
    payments: t('common.import.legacy.entities.payment', 'Payments'),
  }
  return labels[key.toLowerCase()] || key
}

function formatMoney(money: { amount: number; currency: string } | undefined): string {
  if (!money) return '—'
  return `${money.amount.toLocaleString()} ${money.currency}`
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    @click.self="handleClose"
  >
    <div
      class="bg-card border border-[#F1F5F9] dark:border-slate-700 rounded-xl shadow-xl w-full max-w-5xl max-h-[90vh] overflow-hidden flex flex-col"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-border bg-gradient-to-r from-rose-50 to-pink-50 dark:from-rose-950/20 dark:to-pink-950/20">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-rose-100 dark:bg-rose-900/30 flex items-center justify-center">
            <Database class="w-5 h-5 text-rose-600 dark:text-rose-400" />
          </div>
          <div>
            <h2 class="text-xl font-semibold text-foreground">
              {{ t('common.import.legacy.title', 'Legacy System Import') }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{ t('common.import.legacy.description', 'Import owners, properties, renters & leases from a legacy system') }}
            </p>
          </div>
        </div>
        <button @click="handleClose" class="text-muted-foreground hover:text-foreground transition-colors">
          <X class="w-6 h-6" />
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <!-- Step 1: Upload -->
        <div v-if="currentStep === 'upload'">
          <div class="text-center">
            <Upload class="w-16 h-16 text-zinc-400 mx-auto mb-4" />
            <h3 class="text-lg font-medium text-zinc-900 dark:text-zinc-100 mb-2">
              {{ t('common.import.legacy.uploadTitle', 'Upload Your CSV File') }}
            </h3>
            <p class="text-sm text-zinc-600 dark:text-zinc-400 mb-6 max-w-lg mx-auto">
              {{ t('common.import.legacy.uploadDescription', 'Upload a CSV file containing owners, properties, units, renters, and leases from your legacy system. The importer will automatically detect record types and create entities in the correct order.') }}
            </p>

            <!-- Feature Highlights -->
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
              <div class="bg-primary-50 dark:bg-primary-700/20 rounded-2xl p-3">
                <Users class="w-6 h-6 text-primary dark:text-primary-400 mx-auto mb-2" />
                <p class="text-xs font-medium text-primary-700 dark:text-primary-200">{{ t('common.import.legacy.owners', 'Owners') }}</p>
              </div>
              <div class="bg-primary-50 dark:bg-primary-700/20 rounded-2xl p-3">
                <Building2 class="w-6 h-6 text-primary dark:text-primary-400 mx-auto mb-2" />
                <p class="text-xs font-medium text-primary-700 dark:text-primary-200">{{ t('common.import.legacy.propertiesAndUnits', 'Properties & Units') }}</p>
              </div>
              <div class="bg-amber-50 dark:bg-amber-950/20 rounded-2xl p-3">
                <UserRound class="w-6 h-6 text-amber-600 dark:text-amber-400 mx-auto mb-2" />
                <p class="text-xs font-medium text-amber-800 dark:text-amber-200">{{ t('common.import.legacy.renters', 'Renters') }}</p>
              </div>
              <div class="bg-purple-50 dark:bg-purple-950/20 rounded-2xl p-3">
                <FileCheck class="w-6 h-6 text-purple-600 dark:text-purple-400 mx-auto mb-2" />
                <p class="text-xs font-medium text-purple-800 dark:text-purple-200">{{ t('common.import.legacy.leases', 'Leases') }}</p>
              </div>
            </div>

            <!-- Download Template Button -->
            <button
              @click="downloadTemplate"
              class="inline-flex items-center px-4 py-2 mb-6 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
            >
              <Download class="w-4 h-4 mr-2" />
              {{ t('common.import.legacy.downloadTemplate', 'Download Template') }}
            </button>

            <!-- File Upload Area -->
            <div
              class="border-2 border-dashed border-border rounded-2xl p-8 hover:border-primary transition-colors"
            >
              <input
                type="file"
                accept=".csv"
                @change="handleFileSelect"
                class="hidden"
                id="legacy-csv-upload"
              />
              <label
                for="legacy-csv-upload"
                class="cursor-pointer inline-flex items-center px-6 py-3 text-sm font-medium text-primary-foreground bg-primary rounded-2xl hover:bg-primary/90 transition-colors"
              >
                <FileText class="w-5 h-5 mr-2" />
                {{ t('common.import.legacy.browseFiles', 'Browse Files') }}
              </label>
              <p v-if="selectedFile" class="mt-4 text-sm text-muted-foreground">
                {{ selectedFile.name }}
              </p>
              <p v-if="isValidating" class="mt-4 text-sm text-muted-foreground flex items-center justify-center">
                <Loader2 class="w-4 h-4 mr-2 animate-spin" />
                {{ t('common.import.legacy.analyzing', 'Analyzing file...') }}
              </p>
            </div>

            <!-- Error Message -->
            <div v-if="errorMessage" class="mt-4 p-4 bg-red-50 dark:bg-red-950/20 border border-red-200 dark:border-red-800 rounded-2xl">
              <div class="flex items-start">
                <AlertCircle class="w-5 h-5 text-red-600 dark:text-red-400 mt-0.5 mr-3 shrink-0" />
                <p class="text-sm text-red-800 dark:text-red-200">{{ errorMessage }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 2: Preview (powered by backend dry-run) -->
        <div v-if="currentStep === 'preview'">
          <!-- Loading state while dry-run runs on the backend -->
          <div v-if="isValidating" class="py-16 text-center">
            <Loader2 class="w-12 h-12 text-primary mx-auto mb-4 animate-spin" />
            <p class="text-base font-medium text-foreground mb-1">
              {{ t('common.import.legacy.previewing', 'Generating preview…') }}
            </p>
            <p class="text-sm text-muted-foreground">
              {{ t('common.import.legacy.previewingHint', 'The server is validating your file. Larger files take longer.') }}
            </p>
          </div>

          <div v-else-if="previewReport" class="mb-6">
            <h3 class="text-lg font-medium text-foreground mb-4">
              {{ t('common.import.legacy.validationTitle', 'Validation Results') }}
            </h3>

            <!-- Summary Cards (backend-sourced) -->
            <div class="grid grid-cols-2 md:grid-cols-3 gap-3 mb-6">
              <div class="bg-card border border-zinc-200/60 rounded-2xl p-4 text-center">
                <p class="text-2xl font-bold text-foreground tabular-nums">{{ totalRowCount.toLocaleString() }}</p>
                <p class="text-xs text-muted-foreground">{{ t('common.import.legacy.totalRows', 'Total Rows') }}</p>
              </div>
              <div class="bg-primary-50 dark:bg-primary-700/20 border border-primary-200 dark:border-primary-800 rounded-2xl p-4 text-center">
                <p class="text-2xl font-bold text-primary-700 dark:text-primary-300 tabular-nums">{{ validRowCount.toLocaleString() }}</p>
                <p class="text-xs text-primary dark:text-primary-400">{{ t('common.import.legacy.valid', 'Valid') }}</p>
              </div>
              <div
                :class="[
                  'border rounded-2xl p-4 text-center',
                  rejectedRowCount > 0
                    ? 'bg-rose-50 dark:bg-rose-950/20 border-rose-200 dark:border-rose-800'
                    : 'bg-card border-zinc-200/60',
                ]"
              >
                <p
                  :class="[
                    'text-2xl font-bold tabular-nums',
                    rejectedRowCount > 0 ? 'text-rose-700 dark:text-rose-300' : 'text-muted-foreground',
                  ]"
                >
                  {{ rejectedRowCount.toLocaleString() }}
                </p>
                <p class="text-xs text-muted-foreground">{{ t('common.import.legacy.rejected', 'Rejected') }}</p>
              </div>
            </div>

            <!-- "Would create" (entity counts the backend would persist) -->
            <div v-if="wouldCreateEntries.length > 0" class="mb-6">
              <h4 class="text-sm font-medium text-foreground mb-3 flex items-center gap-2">
                <CheckCircle class="w-4 h-4 text-primary" />
                {{ t('common.import.legacy.wouldCreate', 'Will be created') }}
              </h4>
              <dl class="grid grid-cols-2 sm:grid-cols-4 gap-3">
                <div
                  v-for="[key, count] in wouldCreateEntries"
                  :key="`create-${key}`"
                  class="bg-card border border-zinc-200/60 rounded-xl px-4 py-3 flex items-center justify-between"
                >
                  <dt class="text-sm text-muted-foreground">{{ entityLabel(key) }}</dt>
                  <dd class="text-base font-semibold text-foreground tabular-nums">{{ Number(count).toLocaleString() }}</dd>
                </div>
              </dl>
            </div>

            <!-- "Would use existing" (deduped against existing tenant data) -->
            <div v-if="wouldUseExistingEntries.length > 0" class="mb-6">
              <h4 class="text-sm font-medium text-foreground mb-3">
                {{ t('common.import.legacy.wouldUseExisting', 'Will match existing records') }}
              </h4>
              <dl class="grid grid-cols-2 sm:grid-cols-4 gap-3">
                <div
                  v-for="[key, count] in wouldUseExistingEntries"
                  :key="`existing-${key}`"
                  class="bg-muted/40 border border-zinc-200/60 rounded-xl px-4 py-3 flex items-center justify-between"
                >
                  <dt class="text-sm text-muted-foreground">{{ entityLabel(key) }}</dt>
                  <dd class="text-base font-semibold text-foreground tabular-nums">{{ Number(count).toLocaleString() }}</dd>
                </div>
              </dl>
            </div>

            <!-- Payment schedule preview -->
            <div v-if="paymentSchedulePreview" class="mb-6 rounded-2xl border border-zinc-200/60 bg-card overflow-hidden">
              <div class="px-5 py-3 border-b border-zinc-200/60 bg-muted/30 flex items-center gap-2">
                <CalendarClock class="w-4 h-4 text-primary" />
                <h4 class="text-sm font-semibold text-foreground">
                  {{ t('import.wizard.preview.paymentSchedule', 'Payment schedule') }}
                </h4>
              </div>
              <dl class="divide-y divide-zinc-200/60">
                <div class="flex justify-between px-5 py-3 text-sm">
                  <dt class="text-muted-foreground">{{ t('import.wizard.preview.totalPayments', 'Total payments') }}</dt>
                  <dd class="font-medium text-foreground tabular-nums">{{ paymentSchedulePreview.total_payments.toLocaleString() }}</dd>
                </div>
                <div class="flex justify-between px-5 py-3 text-sm">
                  <dt class="text-muted-foreground">{{ t('import.wizard.preview.totalAmount', 'Total amount') }}</dt>
                  <dd class="font-medium text-foreground tabular-nums">{{ formatMoney(paymentSchedulePreview.total_amount) }}</dd>
                </div>
                <div v-if="paymentSchedulePreview.earliest_due_date" class="flex justify-between px-5 py-3 text-sm">
                  <dt class="text-muted-foreground">{{ t('import.wizard.preview.earliestDueDate', 'Earliest due date') }}</dt>
                  <dd class="font-medium text-foreground">{{ paymentSchedulePreview.earliest_due_date }}</dd>
                </div>
                <div v-if="paymentSchedulePreview.latest_due_date" class="flex justify-between px-5 py-3 text-sm">
                  <dt class="text-muted-foreground">{{ t('import.wizard.preview.latestDueDate', 'Latest due date') }}</dt>
                  <dd class="font-medium text-foreground">{{ paymentSchedulePreview.latest_due_date }}</dd>
                </div>
                <div v-if="paymentSchedulePreview.suppressed_leases > 0" class="flex justify-between px-5 py-3 text-sm">
                  <dt class="text-amber-700 dark:text-amber-400">{{ t('import.wizard.preview.suppressedLeases', 'Leases without schedule') }}</dt>
                  <dd class="font-medium text-amber-700 dark:text-amber-300 tabular-nums">{{ paymentSchedulePreview.suppressed_leases.toLocaleString() }}</dd>
                </div>
              </dl>
            </div>

            <!-- Payment Schedule + Dry-run options -->
            <div class="mb-6 rounded-2xl border border-zinc-200/60 bg-card overflow-hidden">
              <div class="px-5 py-4 border-b border-zinc-200/60 bg-muted/30">
                <div class="flex items-center gap-2">
                  <div class="w-8 h-8 rounded-lg bg-primary-50 dark:bg-primary-700/20 flex items-center justify-center">
                    <CalendarClock class="w-4 h-4 text-primary" />
                  </div>
                  <h4 class="text-sm font-semibold text-foreground">
                    {{ t('import.wizard.legacyCombo.paymentScheduleHeading', 'Payment schedule generation') }}
                  </h4>
                </div>
              </div>

              <div class="px-5 py-4 space-y-2">
                <fieldset>
                  <legend class="sr-only">{{ t('import.wizard.legacyCombo.paymentScheduleHeading', 'Payment schedule generation') }}</legend>

                  <label
                    :class="[
                      'flex cursor-pointer items-start gap-3 rounded-xl border p-3 transition-colors',
                      paymentScheduleMode === 'generateAll'
                        ? 'border-primary bg-primary-50/60 dark:bg-primary-700/15'
                        : 'border-transparent hover:bg-muted/40',
                    ]"
                  >
                    <input
                      type="radio"
                      name="legacy-payment-schedule-mode"
                      value="generateAll"
                      :checked="paymentScheduleMode === 'generateAll'"
                      class="mt-0.5 h-4 w-4 flex-shrink-0 border-zinc-300 text-primary focus:ring-primary"
                      @change="paymentScheduleMode = 'generateAll'"
                    />
                    <span class="text-sm text-foreground">
                      {{ t('import.wizard.legacyCombo.paymentScheduleGenerateAll', 'Generate full schedule (default)') }}
                    </span>
                  </label>

                  <label
                    :class="[
                      'flex cursor-pointer items-start gap-3 rounded-xl border p-3 transition-colors',
                      paymentScheduleMode === 'skip'
                        ? 'border-primary bg-primary-50/60 dark:bg-primary-700/15'
                        : 'border-transparent hover:bg-muted/40',
                    ]"
                  >
                    <input
                      type="radio"
                      name="legacy-payment-schedule-mode"
                      value="skip"
                      :checked="paymentScheduleMode === 'skip'"
                      class="mt-0.5 h-4 w-4 flex-shrink-0 border-zinc-300 text-primary focus:ring-primary"
                      @change="paymentScheduleMode = 'skip'"
                    />
                    <div class="flex-1 min-w-0">
                      <span class="text-sm text-foreground">
                        {{ t('import.wizard.legacyCombo.paymentScheduleSkip', 'Skip — I will provide payments separately') }}
                      </span>
                      <p v-if="paymentScheduleMode === 'skip'" class="mt-1 text-xs text-muted-foreground">
                        {{ t('import.wizard.legacyCombo.paymentScheduleHelpSkip', 'Use this when you will import payment history via the Renter Payments flow afterwards.') }}
                      </p>
                    </div>
                  </label>

                  <label
                    :class="[
                      'flex cursor-pointer items-start gap-3 rounded-xl border p-3 transition-colors',
                      paymentScheduleMode === 'fromDate'
                        ? 'border-primary bg-primary-50/60 dark:bg-primary-700/15'
                        : 'border-transparent hover:bg-muted/40',
                    ]"
                  >
                    <input
                      type="radio"
                      name="legacy-payment-schedule-mode"
                      value="fromDate"
                      :checked="paymentScheduleMode === 'fromDate'"
                      class="mt-0.5 h-4 w-4 flex-shrink-0 border-zinc-300 text-primary focus:ring-primary"
                      @change="paymentScheduleMode = 'fromDate'"
                    />
                    <div class="flex-1 min-w-0">
                      <span class="text-sm text-foreground">
                        {{ t('import.wizard.legacyCombo.paymentScheduleFromDate', 'Generate from a specific date') }}
                      </span>
                      <div v-if="paymentScheduleMode === 'fromDate'" class="mt-2 space-y-2">
                        <p class="text-xs text-muted-foreground">
                          {{ t('import.wizard.legacyCombo.paymentScheduleHelpFromDate', 'Use this for a hybrid migration: legacy payments before the date, MAAGI-managed after.') }}
                        </p>
                        <div>
                          <label for="legacy-combo-schedule-from-date" class="block text-xs font-medium text-foreground mb-1">
                            {{ t('import.wizard.legacyCombo.paymentScheduleFromDateLabel', 'Generate payments starting from') }}
                          </label>
                          <DatePicker
                            id="legacy-combo-schedule-from-date"
                            v-model="scheduleFromDate"
                            size="sm"
                            class="w-48"
                            :placeholder="t('import.wizard.legacyCombo.paymentScheduleFromDateLabel', 'Generate payments starting from')"
                          />
                        </div>
                      </div>
                    </div>
                  </label>
                </fieldset>
              </div>

            </div>

            <!-- Rejection reasons (aggregated by backend) -->
            <div v-if="rejectionReasonEntries.length > 0" class="mb-6">
              <div class="flex items-center gap-2 mb-3">
                <AlertCircle class="w-5 h-5 text-rose-600 dark:text-rose-400" />
                <h4 class="text-base font-semibold text-foreground">
                  {{ t('common.import.legacy.rejectionReasonsTitle', 'Why rows were rejected') }}
                </h4>
              </div>
              <ul class="rounded-2xl border border-rose-200 dark:border-rose-800 bg-rose-50/60 dark:bg-rose-950/15 divide-y divide-rose-200 dark:divide-rose-800">
                <li
                  v-for="entry in rejectionReasonEntries"
                  :key="entry.reason"
                  class="flex items-start justify-between gap-4 px-5 py-3"
                >
                  <span class="text-sm text-rose-800 dark:text-rose-200">{{ entry.reason }}</span>
                  <span class="text-sm font-semibold text-rose-700 dark:text-rose-300 tabular-nums shrink-0">
                    {{ entry.count.toLocaleString() }} {{ t('common.import.legacy.rowsLabel', 'rows') }}
                  </span>
                </li>
              </ul>
            </div>

            <!-- Warnings -->
            <div v-if="previewWarnings.length > 0" class="mb-6">
              <h4 class="text-sm font-medium text-amber-700 dark:text-amber-300 mb-2 flex items-center gap-2">
                <AlertCircle class="w-4 h-4" />
                {{ t('common.import.legacy.warningsTitle', 'Warnings') }} ({{ previewWarnings.length }})
              </h4>
              <ul class="space-y-1 max-h-48 overflow-y-auto">
                <li
                  v-for="(w, idx) in previewWarnings.slice(0, 50)"
                  :key="idx"
                  class="text-xs text-muted-foreground"
                >
                  <span class="font-medium text-foreground">{{ t('common.import.legacy.headerRow', 'Row') }} {{ w.row }}:</span>
                  {{ w.message }}
                </li>
              </ul>
            </div>
          </div>

          <!-- Error fallback when preview fails -->
          <div v-else-if="errorMessage" class="rounded-xl border border-rose-200 dark:border-rose-800 bg-rose-50/60 dark:bg-rose-950/20 p-4">
            <div class="flex items-start gap-3">
              <AlertCircle class="w-5 h-5 text-rose-600 dark:text-rose-400 mt-0.5 shrink-0" />
              <p class="text-sm text-rose-800 dark:text-rose-200">{{ errorMessage }}</p>
            </div>
          </div>
        </div>

        <!-- Step 3: Importing (runs in background; user can close and will be notified) -->
        <div v-if="currentStep === 'importing'" class="text-center py-12">
          <Loader2 class="w-16 h-16 text-primary-600 mx-auto mb-4 animate-spin" />
          <h3 class="text-lg font-medium text-foreground mb-2">
            {{ t('common.import.legacy.importInProgress', 'Import in Progress') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('common.import.legacy.backgroundSubtitle', "You can close this window — we'll notify you when it's done.") }}
          </p>
          <div v-if="importStatus" class="mt-6 space-y-4 max-w-md mx-auto">
            <div>
              <div class="flex justify-between text-sm mb-2">
                <span class="text-muted-foreground">{{ t('common.import.legacy.progressLabel', 'Progress') }}</span>
                <span class="text-foreground font-medium">
                  {{ rowsCountText }}
                </span>
              </div>
              <div class="w-full bg-zinc-200 rounded-full h-2.5">
                <div
                  class="bg-primary-700 h-2.5 rounded-full transition-all duration-300"
                  :style="{ width: `${Math.max(importStatus.progress, 5)}%` }"
                ></div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span class="text-muted-foreground">{{ t('common.import.legacy.successfulLabel', 'Successful:') }}</span>
                <span class="ml-2 text-foreground font-medium">{{ importStatus.successful_rows || 0 }}</span>
              </div>
              <div>
                <span class="text-muted-foreground">{{ t('common.import.legacy.failedLabel', 'Failed:') }}</span>
                <span class="ml-2 text-foreground font-medium">{{ importStatus.failed_rows || 0 }}</span>
              </div>
            </div>

            <div class="text-sm">
              <span class="text-muted-foreground">{{ t('common.import.legacy.statusLabel', 'Status:') }}</span>
              <span class="ml-2 text-foreground font-medium">{{ statusLabel }}</span>
            </div>
          </div>
        </div>

        <!-- Step 4: Complete -->
        <div v-if="currentStep === 'complete'" class="text-center py-8">
          <CheckCircle class="w-16 h-16 text-primary dark:text-primary-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-foreground mb-2">
            {{ t('common.import.legacy.importCompleted', 'Import Completed Successfully') }}
          </h3>

          <div v-if="importResult" class="mt-6 space-y-4 max-w-md mx-auto">
            <div class="bg-primary-50 dark:bg-primary-700/20 border border-primary-200 dark:border-primary-800 rounded-2xl p-4">
              <p class="text-lg font-bold text-primary-700 dark:text-primary-300">
                {{ importResult.successful }} {{ t('common.import.legacy.recordsImported', 'records imported successfully') }}
              </p>
            </div>

            <div v-if="importResult.failed > 0" class="bg-amber-50 dark:bg-amber-950/20 border border-amber-200 dark:border-amber-800 rounded-2xl p-4">
              <p class="text-sm text-amber-800 dark:text-amber-200">
                {{ importResult.failed }} {{ t('common.import.legacy.recordsFailed', 'records failed to import') }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-between px-6 py-4 border-t border-border bg-muted/50">
        <button
          v-if="currentStep === 'preview'"
          @click="goBack"
          class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
        >
          {{ t('common.buttons.back', 'Back') }}
        </button>
        <div v-else></div>

        <div class="flex items-center gap-3">
          <button
            @click="handleClose"
            class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
          >
            {{ currentStep === 'complete' ? t('common.buttons.close', 'Close') : (currentStep === 'importing' ? t('common.buttons.close', 'Close') : t('common.buttons.cancel', 'Cancel')) }}
          </button>

          <button
            v-if="currentStep === 'preview'"
            @click="handleImport"
            :disabled="!canProceed"
            :class="[
              'px-6 py-2 text-sm font-medium text-primary-foreground rounded-2xl transition-colors',
              canProceed ? 'bg-primary hover:bg-primary/90' : 'bg-muted cursor-not-allowed opacity-50',
            ]"
          >
            {{ t('common.import.legacy.startImport', 'Start Import') }} ({{ validRowCount.toLocaleString() }})
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
