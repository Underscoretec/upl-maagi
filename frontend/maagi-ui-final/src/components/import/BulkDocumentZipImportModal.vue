<script setup lang="ts">
/**
 * BulkDocumentZipImportModal — ZIP-archive import for documents.
 *
 * Ports the POC's "Bulk Documents" flow (maagi-ui/src/features/import) into
 * maagi-ui-final. The ZIP is expected to contain:
 *   - manifest.csv at the root (file_name, entity_type, entity_id, plus
 *     optional category/description/security_classification)
 *   - the binary attachments referenced by the manifest's `file_name` paths.
 *
 * Upload is delivered through the existing `/imports/jobs` endpoint with
 * entity_type='documents' so backend reuses the same job-tracking machinery
 * as CSV imports.
 */
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  Upload,
  FileArchive,
  AlertCircle,
  CheckCircle,
  Loader2,
  Download,
  FolderTree,
  FileSpreadsheet,
} from 'lucide-vue-next'
import { importApi, type ImportJob } from '@/services/importApi'
import { toast } from '@/utils/toast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'

const props = withDefaults(
  defineProps<{
    isOpen: boolean
    /** Pre-loaded ZIP file from a drop on the parent card. */
    initialFile?: File | null
  }>(),
  { initialFile: null },
)

const emit = defineEmits<{
  close: []
  success: [job: ImportJob | null]
}>()

const { t } = useTranslation()

/** 200 MB matches POC's BulkImportWizard.maxFileSize for ZIP-capable types. */
const MAX_BYTES = 200 * 1024 * 1024

const selectedFile = ref<File | null>(null)
const validationError = ref<string | null>(null)
const isUploading = ref(false)
const uploadProgress = ref(0)
const importJob = ref<ImportJob | null>(null)
const isComplete = computed(() => importJob.value?.status === 'completed')
const isFailed = computed(() => importJob.value?.status === 'failed')
const isProcessing = computed(
  () => importJob.value && (importJob.value.status === 'pending' || importJob.value.status === 'processing'),
)

const dragActive = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

let pollIntervalId: ReturnType<typeof setInterval> | null = null
let unsubscribeRealtime: (() => void) | null = null
const { connect, subscribe } = useBulkImportRealtime()

/** Format bytes as human-readable (e.g. "12.4 MB") for display. */
function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}

function isValidZip(file: File): boolean {
  return file.name.toLowerCase().endsWith('.zip') || file.type === 'application/zip' || file.type === 'application/x-zip-compressed'
}

function applyFile(file: File): void {
  validationError.value = null
  if (!isValidZip(file)) {
    validationError.value = t('common.import.zip.invalidType', 'Please upload a valid ZIP file (.zip)')
    selectedFile.value = null
    return
  }
  if (file.size > MAX_BYTES) {
    validationError.value = t('common.import.zip.fileTooLarge', 'ZIP exceeds the 200 MB limit')
    selectedFile.value = null
    return
  }
  selectedFile.value = file
}

function handleFileChange(event: Event): void {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (file) applyFile(file)
}

function handleDrop(event: DragEvent): void {
  event.preventDefault()
  dragActive.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file) applyFile(file)
}

function removeFile(): void {
  selectedFile.value = null
  validationError.value = null
  importJob.value = null
  uploadProgress.value = 0
}

function downloadManifestTemplate(): void {
  // Minimal sample manifest — covers required + optional columns the backend
  // expects for the documents importer.
  const manifest = `file_name,entity_type,entity_id,category,description,security_classification
documents/invoice_001.pdf,property,REPLACE-WITH-PROPERTY-UUID,invoice,Initial billing,internal
documents/contract_002.pdf,lease,REPLACE-WITH-LEASE-UUID,contract,Signed lease,confidential
documents/owner_id_card.pdf,owner,REPLACE-WITH-OWNER-UUID,identity,National ID,confidential
`
  const blob = new Blob([manifest], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'manifest.csv'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

/**
 * Stream-friendly progress simulation so the bar feels responsive even
 * before the server returns the job id. Real per-record progress comes
 * from the realtime/poll updates once the job is created.
 */
function simulateUploadProgress(): void {
  uploadProgress.value = 5
  const id = setInterval(() => {
    uploadProgress.value = Math.min(uploadProgress.value + 7, 90)
    if (uploadProgress.value >= 90) clearInterval(id)
  }, 120)
}

function stopPolling(): void {
  if (pollIntervalId) {
    clearInterval(pollIntervalId)
    pollIntervalId = null
  }
  if (unsubscribeRealtime) {
    unsubscribeRealtime()
    unsubscribeRealtime = null
  }
}

function startTracking(jobId: string): void {
  // Try realtime first; fall back to polling if updates do not arrive.
  // The realtime composable emits a BulkImportStatusUpdate (different shape
  // from ImportJob), so we map the fields explicitly rather than spreading.
  try {
    connect()
    unsubscribeRealtime = subscribe(jobId, (update) => {
      const status = update?.new_status as ImportJob['status'] | undefined
      if (!status) return
      importJob.value = {
        ...(importJob.value ?? ({ id: jobId } as ImportJob)),
        id: jobId,
        status,
        processed_records: update.processed_records ?? importJob.value?.processed_records,
        total_rows: update.total_rows ?? importJob.value?.total_rows ?? 0,
        successful_records: update.successful_records ?? importJob.value?.successful_records,
        failed_records: update.failed_records ?? importJob.value?.failed_records,
      } as ImportJob
      if (status === 'completed' || status === 'failed' || status === 'cancelled') {
        stopPolling()
        handleTerminalState()
      }
    })
  } catch {
    // realtime not available — polling path handles it
  }

  pollIntervalId = setInterval(async () => {
    try {
      const res = await importApi.getImportJobStatus(jobId)
      if (res?.data) {
        importJob.value = res.data
        if (
          res.data.status === 'completed' ||
          res.data.status === 'failed' ||
          res.data.status === 'cancelled'
        ) {
          stopPolling()
          handleTerminalState()
        }
      }
    } catch {
      // keep polling — transient errors should not abort tracking
    }
  }, 3000)
}

function handleTerminalState(): void {
  uploadProgress.value = 100
  if (importJob.value?.status === 'completed') {
    toast.success({
      key: 'common.import.zip.completedTitle',
      fallback: 'Import completed',
    })
    emit('success', importJob.value)
  } else if (importJob.value?.status === 'failed') {
    toast.error({
      key: 'common.import.zip.failedTitle',
      fallback: 'Import failed',
    })
  }
}

async function startUpload(): Promise<void> {
  if (!selectedFile.value || isUploading.value) return
  isUploading.value = true
  uploadProgress.value = 0
  importJob.value = null
  simulateUploadProgress()

  try {
    const res = await importApi.createImportJob(selectedFile.value, 'documents', {
      skipDuplicates: true,
      continueOnError: true,
    })
    // Backend response can be wrapped (`data.job`) or flat — handle both.
    const job = (res?.data?.job ?? (res as unknown as ImportJob)) as ImportJob | undefined
    const jobId = job?.id ?? res?.id
    if (!jobId) {
      throw new Error('Missing job id in server response')
    }
    importJob.value = job ?? { id: jobId, status: 'pending' } as ImportJob
    uploadProgress.value = 95
    startTracking(jobId)
  } catch (err) {
    isUploading.value = false
    uploadProgress.value = 0
    validationError.value = (err as Error)?.message || 'Upload failed'
    toast.error({
      key: 'common.import.zip.failedTitle',
      fallback: 'Import failed',
    })
  }
}

function close(): void {
  stopPolling()
  isUploading.value = false
  uploadProgress.value = 0
  importJob.value = null
  selectedFile.value = null
  validationError.value = null
  emit('close')
}

watch(
  () => [props.isOpen, props.initialFile] as const,
  ([open, file]) => {
    if (open && file) applyFile(file)
    if (!open) {
      stopPolling()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => stopPolling())

const completedMessage = computed(() => {
  const j = importJob.value
  if (!j) return ''
  return t('common.import.zip.completedMessage', {
    successful: j.successful_records ?? 0,
    total: j.total_rows ?? 0,
    defaultValue: `${j.successful_records ?? 0} of ${j.total_rows ?? 0} documents imported successfully.`,
  })
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/40 backdrop-blur-sm p-4 sm:p-8"
      @click.self="close"
    >
      <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl w-full max-w-3xl my-8">
        <!-- Header -->
        <div class="flex items-start justify-between gap-4 px-6 py-4 border-b border-border">
          <div class="flex items-start gap-3 min-w-0">
            <div class="w-10 h-10 rounded-lg bg-violet-50 dark:bg-violet-900/30 flex items-center justify-center shrink-0">
              <FileArchive class="w-5 h-5 text-violet-600 dark:text-violet-300" />
            </div>
            <div class="min-w-0">
              <h2 class="text-lg font-semibold text-foreground">{{ t('common.import.zip.modalTitle', 'Import Documents from ZIP') }}</h2>
              <p class="text-sm text-muted-foreground">{{ t('common.import.zip.modalSubtitle', 'Bulk-attach files (PDFs, images) to existing entities.') }}</p>
            </div>
          </div>
          <button
            type="button"
            class="text-muted-foreground hover:text-foreground transition-colors"
            :aria-label="t('common.import.zip.close', 'Close')"
            @click="close"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <div class="p-6 space-y-6">
          <!-- Instructions -->
          <section class="rounded-lg border border-border bg-secondary/40 p-4">
            <div class="flex items-center gap-2 mb-2">
              <FolderTree class="w-4 h-4 text-primary" />
              <h3 class="text-sm font-semibold text-foreground">{{ t('common.import.zip.instructionsTitle', 'How to prepare your ZIP archive') }}</h3>
            </div>
            <p class="text-sm text-muted-foreground mb-3">{{ t('common.import.zip.instructionsDescription', 'Create a ZIP file containing your documents and a manifest.csv that maps each file to an entity.') }}</p>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <!-- Structure -->
              <div>
                <p class="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-1">{{ t('common.import.zip.structureTitle', 'ZIP structure') }}</p>
                <pre class="text-xs bg-white dark:bg-background border border-border rounded p-3 font-mono whitespace-pre overflow-x-auto">{{ t('common.import.zip.structureExample') }}</pre>
              </div>
              <!-- Manifest -->
              <div>
                <p class="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-1">{{ t('common.import.zip.manifestTitle', 'Manifest columns') }}</p>
                <ul class="text-xs text-foreground space-y-1.5 list-disc pl-4">
                  <li>{{ t('common.import.zip.requiredColumns') }}</li>
                  <li>{{ t('common.import.zip.optionalColumns') }}</li>
                  <li>{{ t('common.import.zip.entityTypes') }}</li>
                  <li class="text-muted-foreground">{{ t('common.import.zip.maxSize') }}</li>
                </ul>
                <button
                  type="button"
                  class="mt-3 inline-flex items-center gap-1.5 text-xs font-medium text-primary hover:underline"
                  @click="downloadManifestTemplate"
                >
                  <FileSpreadsheet class="w-3.5 h-3.5" />
                  {{ t('common.import.zip.downloadManifest', 'Download manifest template') }}
                </button>
              </div>
            </div>
          </section>

          <!-- Drop zone (hidden when actively processing) -->
          <section v-if="!importJob || isFailed">
            <input
              ref="fileInput"
              type="file"
              accept=".zip,application/zip"
              class="hidden"
              @change="handleFileChange"
            />
            <div
              class="relative border-2 border-dashed rounded-xl p-8 text-center transition-colors cursor-pointer"
              :class="[
                dragActive
                  ? 'border-primary bg-primary-50/30 dark:bg-primary-700/10'
                  : 'border-border hover:border-primary/60',
              ]"
              role="button"
              tabindex="0"
              :aria-label="t('common.import.zip.dropZoneTitle', 'Drop your ZIP file here')"
              @click="fileInput?.click()"
              @keydown.enter="fileInput?.click()"
              @keydown.space.prevent="fileInput?.click()"
              @dragover.prevent="dragActive = true"
              @dragleave="dragActive = false"
              @drop="handleDrop"
            >
              <Upload class="w-8 h-8 mx-auto text-muted-foreground mb-2" />
              <p class="text-sm font-semibold text-foreground">{{ t('common.import.zip.dropZoneTitle', 'Drop your ZIP file here') }}</p>
              <p class="text-xs text-muted-foreground mt-1">{{ t('common.import.zip.dropZoneSubtitle', 'or click to browse') }}</p>
              <p class="text-[10px] text-muted-foreground/80 mt-3">{{ t('common.import.zip.acceptedFormats', 'ZIP files only (.zip)') }}</p>
            </div>

            <!-- Selected file -->
            <div
              v-if="selectedFile"
              class="mt-4 flex items-center justify-between gap-4 rounded-lg border border-border bg-white dark:bg-background px-4 py-3"
            >
              <div class="flex items-center gap-3 min-w-0">
                <FileArchive class="w-5 h-5 text-violet-600 shrink-0" />
                <div class="min-w-0">
                  <p class="text-sm font-medium text-foreground truncate">{{ selectedFile.name }}</p>
                  <p class="text-xs text-muted-foreground">{{ formatBytes(selectedFile.size) }}</p>
                </div>
              </div>
              <button
                type="button"
                class="text-xs font-medium text-muted-foreground hover:text-foreground"
                @click="removeFile"
              >
                {{ t('common.import.zip.removeFile', 'Remove file') }}
              </button>
            </div>

            <!-- Validation error -->
            <div
              v-if="validationError"
              class="mt-3 flex items-start gap-2 rounded-lg border border-red-200 dark:border-red-800/40 bg-red-50 dark:bg-red-900/20 p-3"
            >
              <AlertCircle class="w-4 h-4 text-red-600 mt-0.5 shrink-0" />
              <p class="text-sm text-red-700 dark:text-red-300">{{ validationError }}</p>
            </div>
          </section>

          <!-- Progress -->
          <section
            v-if="isUploading || isProcessing"
            class="rounded-lg border border-border bg-white dark:bg-background p-4"
          >
            <div class="flex items-center gap-2 mb-2">
              <Loader2 class="w-4 h-4 text-primary animate-spin" />
              <p class="text-sm font-medium text-foreground">
                {{ isProcessing && !isUploading ? t('common.import.zip.processing', 'Processing on the server…') : t('common.import.zip.uploading', 'Uploading…') }}
              </p>
            </div>
            <div class="h-2 rounded-full bg-secondary overflow-hidden">
              <div
                class="h-full bg-primary transition-all duration-300 ease-out"
                :style="{ width: `${uploadProgress}%` }"
              />
            </div>
            <p
              v-if="importJob && (importJob.processed_records || importJob.total_rows)"
              class="text-xs text-muted-foreground mt-2"
            >
              {{ importJob.processed_records ?? 0 }} / {{ importJob.total_rows ?? '—' }}
            </p>
          </section>

          <!-- Completed -->
          <section
            v-if="isComplete"
            class="rounded-lg border border-green-200 dark:border-green-800/40 bg-green-50 dark:bg-green-900/20 p-4"
          >
            <div class="flex items-start gap-2">
              <CheckCircle class="w-5 h-5 text-green-600 mt-0.5 shrink-0" />
              <div>
                <p class="text-sm font-semibold text-green-800 dark:text-green-200">{{ t('common.import.zip.completedTitle', 'Import completed') }}</p>
                <p class="text-sm text-green-700 dark:text-green-300 mt-0.5">{{ completedMessage }}</p>
              </div>
            </div>
          </section>

          <!-- Failed -->
          <section
            v-if="isFailed"
            class="rounded-lg border border-red-200 dark:border-red-800/40 bg-red-50 dark:bg-red-900/20 p-4"
          >
            <div class="flex items-start gap-2">
              <AlertCircle class="w-5 h-5 text-red-600 mt-0.5 shrink-0" />
              <div>
                <p class="text-sm font-semibold text-red-800 dark:text-red-200">{{ t('common.import.zip.failedTitle', 'Import failed') }}</p>
                <p class="text-sm text-red-700 dark:text-red-300 mt-0.5">{{ t('common.import.zip.failedMessage', 'The ZIP could not be processed. Please review the manifest and try again.') }}</p>
              </div>
            </div>
          </section>
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-end gap-2 px-6 py-4 border-t border-border bg-secondary/30 rounded-b-xl">
          <button
            type="button"
            class="inline-flex items-center h-9 px-4 rounded-lg border border-border bg-white dark:bg-card text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition"
            @click="close"
          >
            {{ isComplete ? t('common.import.zip.close', 'Close') : t('common.import.zip.cancel', 'Cancel') }}
          </button>
          <button
            v-if="!isComplete"
            type="button"
            class="inline-flex items-center gap-2 h-9 px-4 rounded-lg bg-primary text-white text-sm font-medium hover:bg-primary-700 transition disabled:opacity-60 disabled:cursor-not-allowed"
            :disabled="!selectedFile || !!validationError || isUploading || !!isProcessing"
            @click="startUpload"
          >
            <Loader2 v-if="isUploading || isProcessing" class="w-4 h-4 animate-spin" />
            <Upload v-else class="w-4 h-4" />
            {{ t('common.import.zip.startUpload', 'Start upload') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
