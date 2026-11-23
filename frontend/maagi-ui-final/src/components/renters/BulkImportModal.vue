<script setup lang="ts">
import { ref, computed, watch, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { X, Upload, Download, CheckCircle, CheckCircle2, XCircle, Loader2 } from 'lucide-vue-next'
import { importApi, type ImportJobStatus } from '@/services/importApi'
import type { BulkRenterImportRow } from '@/types/renter'
import { toast } from '@/utils/toast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'

const { t } = useTranslation()

interface Props {
  isOpen: boolean
  /** When set, modal will pre-load this file (e.g. from drop on card). */
  initialFile?: File | null
}

interface Emits {
  (e: 'close'): void
  (e: 'success'): void
}

const props = withDefaults(defineProps<Props>(), { initialFile: null })
const emit = defineEmits<Emits>()

const currentStep = ref<'upload' | 'preview' | 'importing' | 'complete'>('upload')
const selectedFile = ref<File | null>(null)
const isProcessing = ref(false)
const isValidating = ref(false)
const importResult = ref<{
  successful: number
  failed: number
  errors: Array<{ row: number; email: string; error: string }>
} | null>(null)

// Preview data (matching prospects structure)
const previewData = ref<{
  headers: string[]
  rows: Array<{
    rowNumber: number
    data: Record<string, string>
    isValid: boolean
    errors: Array<{ field: string; message: string }>
  }>
  summary: {
    total: number
    valid: number
    invalid: number
  }
} | null>(null)

// Legacy fields for compatibility
const validRows = computed(() => {
  if (!previewData.value) return []
  return previewData.value.rows
    .filter(r => r.isValid)
    .map(r => {
      const row: Record<string, unknown> = {}
      Object.keys(r.data).forEach(key => {
        row[key] = r.data[key]
      })
      return row as unknown as BulkRenterImportRow
    })
})
const parseErrors = ref<Array<{ line: number; error: string }>>([])
const importJobId = ref<string | null>(null)
const importStatus = ref<{
  status: ImportJobStatus
  progress: number
  total_rows: number
  processed_rows: number
  successful_rows: number
  failed_rows: number
} | null>(null)

// WebSocket for real-time updates
const { connect, subscribe, isConnected } = useBulkImportRealtime()
let unsubscribe: (() => void) | null = null

const canProceed = computed(() => validRows.value.length > 0 && !isProcessing.value)

// Computed properties kept for potential future use
// const prospectCount = computed(
//   () => validRows.value.filter((r) => r.is_prospect || r.status === 'prospect').length,
// )
// const activeCount = computed(() => validRows.value.filter((r) => r.status === 'active').length)

function handleClose() {
  if (!isProcessing.value) {
    resetModal()
    emit('close')
  }
}

function resetModal() {
  currentStep.value = 'upload'
  selectedFile.value = null
  previewData.value = null
  parseErrors.value = []
  importResult.value = null
  importJobId.value = null
  importStatus.value = null
  isProcessing.value = false
  isValidating.value = false
  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
}

async function downloadTemplate() {
  try {
    const { importApi } = await import('@/services/importApi')
    const blob = await importApi.downloadTemplate('renters')
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'renter-import-template.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error({
      key: 'renters.bulkImport.templateDownloadFailed',
      fallback: 'Failed to download template. Please try again or contact support.',
    })
  }
}

function handleFileInputClick() {
  const input = document.getElementById('file-input-renters') as HTMLInputElement
  input?.click()
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (!file) return

  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: 'toasts.renter.invalidFile',
      fallback: 'Please select a CSV file',
    }, { timeout: 3000 })
    return
  }

  selectedFile.value = file
  await parseAndValidateCSV(file)
}

watch(
  () => [props.isOpen, props.initialFile] as const,
  async ([isOpen, file]) => {
    if (isOpen && file) {
      selectedFile.value = file
      await parseAndValidateCSV(file)
    }
  },
  { immediate: true }
)

async function parseAndValidateCSV(file: File) {
  isValidating.value = true

  try {
    const text = await file.text()
    const lines = text.split(/\r?\n/)

    if (lines.length < 2) {
      throw new Error('CSV file must have at least a header row and one data row')
    }

    // Parse headers
    const headerLine = lines[0]
    if (!headerLine) {
      throw new Error('CSV file must have a header row')
    }
    const rawHeaders = headerLine.split(',').map(h => h.trim().replace(/^"|"$/g, ''))
    const headers = rawHeaders.map(h => h.toLowerCase().trim())

    const headerMap: Record<string, string> = {}
    rawHeaders.forEach((orig, idx) => {
      const header = headers[idx]
      if (header) {
        headerMap[header] = orig
      }
    })

    // Parse rows
    const rows: Array<{
      rowNumber: number
      data: Record<string, string>
      isValid: boolean
      errors: Array<{ field: string; message: string }>
    }> = []

    for (let i = 1; i < lines.length; i++) {
      const line = lines[i]
      if (!line || !line.trim()) continue

      // Parse CSV row (handling quoted values properly)
      const values: string[] = []
      let current = ''
      let inQuotes = false

      for (let j = 0; j < line.length; j++) {
        const char = line[j]
        if (char === '"') {
          if (j + 1 < line.length && line[j + 1] === '"') {
            current += '"'
            j++
          } else {
            inQuotes = !inQuotes
          }
        } else if (char === ',' && !inQuotes) {
          values.push(current.trim())
          current = ''
        } else {
          current += char
        }
      }
      values.push(current.trim())

      const isEmptyRow = values.every(v => !v.trim().replace(/^"|"$/g, ''))
      if (isEmptyRow) continue

      // Map values to headers
      const rowData: Record<string, string> = {}
      headers.forEach((header, index) => {
        if (header) {
          const value = values[index]?.replace(/^"|"$/g, '').trim() || ''
          rowData[header] = value
          if (headerMap[header] && headerMap[header] !== header) {
            rowData[headerMap[header]] = value
          }
        }
      })

      // Validate row
      const validation = validateRenterRowForPreview(rowData)

      rows.push({
        rowNumber: i + 1,
        data: rowData,
        isValid: validation.isValid,
        errors: validation.errors,
      })
    }

    if (rows.length === 0) {
      throw new Error('No valid rows found in the CSV file.')
    }

    // Calculate summary
    const valid = rows.filter(r => r.isValid).length
    const invalid = rows.filter(r => !r.isValid).length

    previewData.value = {
      headers: rawHeaders,
      rows,
      summary: {
        total: rows.length,
        valid,
        invalid,
      },
    }

    // Move to preview step
    currentStep.value = 'preview'
  } catch (error: unknown) {
    console.error('Failed to parse CSV:', error)
    const errorMessage = error instanceof Error ? error.message : 'Failed to parse CSV file'
    toast.error({
      key: 'toasts.renter.parseFailed',
      fallback: errorMessage,
    }, { timeout: 5000 })
  } finally {
    isValidating.value = false
  }
}

function validateRenterRowForPreview(rowData: Record<string, string>): {
  isValid: boolean
  errors: Array<{ field: string; message: string }>
} {
  const errors: Array<{ field: string; message: string }> = []

  // Normalize field names (case-insensitive lookup)
  const getField = (name: string): string => {
    const lowerName = name.toLowerCase()
    if (rowData[name]) return rowData[name] || ''
    if (rowData[lowerName]) return rowData[lowerName] || ''
    const key = Object.keys(rowData).find(k => k.toLowerCase() === lowerName)
    return key && rowData[key] ? rowData[key] : ''
  }

  // Required fields
  const firstName = getField('first_name')
  if (!firstName || !firstName.trim()) {
    errors.push({ field: 'first_name', message: 'First name is required' })
  }

  const lastName = getField('last_name')
  if (!lastName || !lastName.trim()) {
    errors.push({ field: 'last_name', message: 'Last name is required' })
  }

  const email = getField('email')
  if (!email || !email.trim()) {
    errors.push({ field: 'email', message: 'Email is required' })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
    errors.push({ field: 'email', message: 'Invalid email format' })
  }

  const phone = getField('phone')
  if (!phone || !phone.trim()) {
    errors.push({ field: 'phone', message: 'Phone is required' })
  }

  return {
    isValid: errors.length === 0,
    errors,
  }
}

async function handleImport() {
  if (!canProceed.value || !selectedFile.value) return

  isProcessing.value = true
  currentStep.value = 'importing'

  // Initialize status with default values to show loading state
  importStatus.value = {
    status: 'pending' as ImportJobStatus,
    progress: 0,
    total_rows: 0,
    processed_rows: 0,
    successful_rows: 0,
    failed_rows: 0,
  }

  try {
    // Ensure WebSocket is connected
    if (!isConnected.value) {
      connect()
    }

    // Create import job (returns immediately with job ID)
    const createResponse = await importApi.createImportJobAndWait(
      selectedFile.value,
      'renters',
      {
        skipDuplicates: true,
        continueOnError: true,
        validateOnly: false,
      }
    )

    // Extract job ID from response
    const jobId = createResponse.data?.job?.id || createResponse.id || (createResponse as { job?: { id?: string } }).job?.id
    if (!jobId) {
      throw new Error('Failed to get job ID from import response')
    }

    importJobId.value = jobId

    // Get initial job data from create response
    const initialJob = createResponse.data?.job || (createResponse as { job?: unknown }).job
    if (initialJob && typeof initialJob === 'object') {
      const job = initialJob as {
        total_rows?: number
        processed_records?: number
        successful_records?: number
        failed_records?: number
        status?: string
      }
      const progress = job.total_rows && job.total_rows > 0
        ? Math.round((job.processed_records || 0) / job.total_rows * 100)
        : 0

      importStatus.value = {
        status: (job.status as ImportJobStatus) || 'pending',
        progress,
        total_rows: job.total_rows || 0,
        processed_rows: job.processed_records || 0,
        successful_rows: job.successful_records || 0,
        failed_rows: job.failed_records || 0,
      }
    }

    // Subscribe to WebSocket updates for this job
    unsubscribe = subscribe(jobId, (update) => {

      const progress = update.total_rows && update.total_rows > 0
        ? Math.round((update.processed_records || 0) / update.total_rows * 100)
        : 0

      importStatus.value = {
        status: update.new_status as ImportJobStatus,
        progress,
        total_rows: update.total_rows || 0,
        processed_rows: update.processed_records || 0,
        successful_rows: update.successful_records || update.success_count || 0,
        failed_rows: update.failed_records || update.failed_count || 0,
      }

      // Handle completion
      if (update.new_status === 'completed' || update.new_status === 'failed' || update.new_status === 'cancelled') {
        importResult.value = {
          successful: update.successful_records || update.success_count || 0,
          failed: update.failed_records || update.failed_count || 0,
          errors: [],
        }

        currentStep.value = 'complete'
        isProcessing.value = false

        if (update.new_status === 'completed') {
          emit('success')
          toast.success({
            key: 'renters.bulkImport.importComplete',
            fallback: `Successfully imported ${update.successful_records || update.success_count || 0} renters`,
          })
        } else if (update.new_status === 'failed') {
          toast.error({
            key: 'renters.bulkImport.importFailed',
            fallback: update.message || 'Import job failed',
          })
        }

        // Unsubscribe when done
        if (unsubscribe) {
          unsubscribe()
          unsubscribe = null
        }
      }
    })
  } catch (error: unknown) {
    console.error('Bulk import failed:', error)
    const errorMessage = (error as { response?: { data?: { message?: string } } })?.response?.data?.message || 'Import failed'
    importResult.value = {
      successful: 0,
      failed: validRows.value.length,
      errors: [
        {
          row: 0,
          email: '',
          error: errorMessage,
        },
      ],
    }
    currentStep.value = 'preview'
    isProcessing.value = false

    if (unsubscribe) {
      unsubscribe()
      unsubscribe = null
    }
  }
}

// Cleanup on unmount
onUnmounted(() => {
  if (unsubscribe) {
    unsubscribe()
    unsubscribe = null
  }
})

function handleBack() {
  if (currentStep.value === 'preview') {
    currentStep.value = 'upload'
  } else if (currentStep.value === 'importing' && !isProcessing.value) {
    currentStep.value = 'preview'
  }
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    @click.self="handleClose"
  >
    <div
      class="bg-white dark:bg-card border border-[#F1F5F9] dark:border-slate-700 rounded-xl shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-zinc-200 dark:border-slate-700">
        <h2 class="text-xl font-semibold text-foreground">
          {{ t('renters.bulkImport.title') }}
        </h2>
        <button @click="handleClose" class="p-2 text-muted-foreground hover:text-foreground hover:bg-zinc-100 dark:hover:bg-slate-700 rounded-2xl transition-colors">
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <!-- Step 1: Upload -->
        <div v-if="currentStep === 'upload'">
          <div class="mb-6">
            <h3 class="text-lg font-medium text-zinc-900 mb-2">
              {{ t('renters.bulkImport.uploadInstructions') }}
            </h3>
            <p class="text-sm text-zinc-600">
              {{ t('renters.bulkImport.uploadDescription') }}
            </p>
          </div>

          <!-- Download Template -->
          <button
            @click="downloadTemplate"
            class="mb-6 flex items-center gap-2 h-10 px-4 rounded-2xl border border-zinc-200 dark:border-slate-600 bg-white dark:bg-card text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition-colors"
          >
            <Download class="w-4 h-4" />
            {{ t('renters.bulkImport.downloadTemplate') }}
          </button>

          <!-- File Upload Area -->
          <div
            class="border-2 border-dashed border-zinc-300 rounded-2xl p-8 text-center hover:border-zinc-400 transition-colors cursor-pointer"
            @click="handleFileInputClick"
          >
            <input
              id="file-input-renters"
              type="file"
              accept=".csv"
              class="hidden"
              @change="handleFileSelect"
            />
            <Upload v-if="!isValidating" class="w-12 h-12 text-zinc-400 mx-auto mb-4" />
            <Loader2 v-else class="w-12 h-12 text-primary mx-auto mb-4 animate-spin" />
            <p class="text-sm font-medium text-zinc-900 mb-2">
              {{ isValidating ? t('common.import.validatingFile', 'Validating file...') : selectedFile ? selectedFile.name : t('common.import.clickToUploadCsv', 'Click to upload CSV file') }}
            </p>
            <p class="text-xs text-zinc-500">{{ t('common.import.csvFilesOnly', 'CSV files only') }}</p>
          </div>
        </div>

        <!-- Step 2: Preview -->
        <div v-if="currentStep === 'preview' && previewData">
          <div class="mb-6">
            <h3 class="text-lg font-semibold text-zinc-900 mb-2">{{ t('common.import.previewValidation', 'Preview & Validation') }}</h3>
            <p class="text-sm text-zinc-600 mb-4">
              {{ t('common.import.previewValidationHint', 'Review the data below. Invalid rows are highlighted and will be skipped during import.') }}
            </p>

            <!-- Summary Stats -->
            <div class="grid grid-cols-3 gap-4 mb-6">
              <div class="bg-zinc-50 rounded-2xl p-4 border border-zinc-200">
                <div class="text-2xl font-bold text-zinc-900">{{ previewData.summary.total }}</div>
                <div class="text-sm text-zinc-600">{{ t('common.import.totalRows', 'Total Rows') }}</div>
              </div>
              <div class="bg-primary-50 dark:bg-primary-700/20 rounded-2xl p-4 border border-primary-200 dark:border-primary-800">
                <div class="text-2xl font-bold text-primary dark:text-primary-400">{{ previewData.summary.valid }}</div>
                <div class="text-sm text-primary-700 dark:text-primary-300">{{ t('common.import.validRows', 'Valid Rows') }}</div>
              </div>
              <div class="bg-red-50 dark:bg-red-900/20 rounded-2xl p-4 border border-red-200 dark:border-red-800">
                <div class="text-2xl font-bold text-red-600 dark:text-red-400">{{ previewData.summary.invalid }}</div>
                <div class="text-sm text-red-700 dark:text-red-300">{{ t('common.import.invalidRows', 'Invalid Rows') }}</div>
              </div>
            </div>

            <!-- Preview Table -->
            <div class="border border-zinc-200 rounded-2xl overflow-hidden max-h-[400px] overflow-y-auto">
              <table class="w-full text-sm">
                <thead class="bg-zinc-50 sticky top-0">
                  <tr>
                    <th class="px-4 py-3 text-left font-semibold text-zinc-900 border-b border-zinc-200">{{ t('common.import.row', 'Row') }}</th>
                    <th class="px-4 py-3 text-left font-semibold text-zinc-900 border-b border-zinc-200">{{ t('common.status', 'Status') }}</th>
                    <th
                      v-for="header in previewData.headers"
                      :key="header"
                      class="px-4 py-3 text-left font-semibold text-zinc-900 border-b border-zinc-200"
                    >
                      {{ header }}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="row in previewData.rows"
                    :key="row.rowNumber"
                    :class="[
                      'border-b border-zinc-200',
                      row.isValid ? 'bg-white' : 'bg-red-50 dark:bg-red-900/10',
                    ]"
                  >
                    <td class="px-4 py-3 text-zinc-600 font-medium">{{ row.rowNumber }}</td>
                    <td class="px-4 py-3">
                      <div class="flex items-center gap-2">
                        <CheckCircle2
                          v-if="row.isValid"
                          class="w-4 h-4 text-primary dark:text-primary-400"
                        />
                        <XCircle
                          v-else
                          class="w-4 h-4 text-red-600 dark:text-red-400"
                        />
                        <span
                          :class="[
                            'text-xs font-medium',
                            row.isValid ? 'text-primary dark:text-primary-400' : 'text-red-600 dark:text-red-400',
                          ]"
                        >
                          {{ row.isValid ? t('common.import.valid', 'Valid') : t('common.import.invalid', 'Invalid') }}
                        </span>
                      </div>
                      <div v-if="!row.isValid && row.errors.length > 0" class="mt-1">
                        <div
                          v-for="error in row.errors"
                          :key="error.field"
                          class="text-xs text-red-600 dark:text-red-400"
                        >
                          {{ error.field }}: {{ error.message }}
                        </div>
                      </div>
                    </td>
                    <td
                      v-for="header in previewData.headers"
                      :key="header"
                      class="px-4 py-3 text-zinc-900"
                    >
                      {{ row.data[header] || '-' }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Step 3: Importing -->
        <div v-if="currentStep === 'importing'">
          <div class="text-center mb-6">
            <Loader2 class="w-12 h-12 text-primary mx-auto mb-4 animate-spin" />
            <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('common.import.importing', 'Importing...') }}</h3>
            <p class="text-sm text-muted-foreground">{{ t('common.import.pleaseWait', 'Please wait while we process your file') }}</p>
          </div>

          <div v-if="importStatus" class="space-y-4">
            <div>
              <div class="flex justify-between text-sm mb-2">
                <span class="text-muted-foreground">{{ t('common.import.progress', 'Progress') }}</span>
                <span class="text-foreground font-medium">
                  <template v-if="importStatus.total_rows > 0">
                    {{ importStatus.processed_rows }} / {{ importStatus.total_rows }} rows
                  </template>
                  <template v-else>
                    {{ t('common.import.initializing', 'Initializing...') }}
                  </template>
                </span>
              </div>
              <div class="w-full bg-muted rounded-full h-2">
                <div
                  class="bg-primary h-2 rounded-full transition-all duration-300"
                  :style="{ width: `${Math.max(importStatus.progress, 5)}%` }"
                ></div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span class="text-muted-foreground">{{ t('common.import.successful', 'Successful:') }}</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.successful_rows || 0 }}
                </span>
              </div>
              <div>
                <span class="text-muted-foreground">{{ t('common.import.failed', 'Failed:') }}</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.failed_rows || 0 }}
                </span>
              </div>
            </div>

            <div class="text-sm">
              <span class="text-muted-foreground">{{ t('common.status', 'Status:') }}</span>
              <span class="ml-2 text-foreground font-medium capitalize">
                {{ importStatus.status || 'pending' }}
              </span>
            </div>
          </div>
          <div v-else class="text-center py-8">
            <Loader2 class="w-8 h-8 text-primary mx-auto mb-2 animate-spin" />
            <p class="text-sm text-muted-foreground">Starting import...</p>
          </div>
        </div>

        <!-- Step 4: Complete -->
        <div v-if="currentStep === 'complete'" class="text-center py-8">
          <CheckCircle class="w-16 h-16 text-primary mx-auto mb-4" />
          <h3 class="text-lg font-medium text-zinc-900 mb-6">
            {{ t('renters.bulkImport.importComplete') }}
          </h3>

          <div v-if="importResult" class="mt-6 space-y-4">
            <div class="bg-primary-50 border border-primary-200 rounded-2xl p-4">
              <p class="text-sm text-primary-700">
                <span class="font-medium">{{ importResult.successful }}</span>
                {{ t('renters.bulkImport.successfulImports') }}
              </p>
            </div>

            <div
              v-if="importResult.failed > 0"
              class="bg-red-50 border border-red-200 rounded-2xl p-4"
            >
              <p class="text-sm text-red-700 mb-2">
                <span class="font-medium">{{ importResult.failed }}</span>
                {{ t('renters.bulkImport.failedImports') }}
              </p>
              <ul class="text-xs text-red-600 space-y-1">
                <li v-for="error in importResult.errors" :key="error.row">
                  {{ t('renters.bulkImport.row') }} {{ error.row }}: {{ error.email }} -
                  {{ error.error }}
                </li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-between px-6 py-4 border-t border-zinc-200 dark:border-slate-700 bg-zinc-50 dark:bg-slate-800/50">
        <button
          v-if="currentStep === 'preview'"
          type="button"
          @click="handleBack"
          class="h-10 px-4 rounded-2xl border border-zinc-200 dark:border-slate-600 bg-white dark:bg-card text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition-colors"
        >
          {{ t('common.buttons.back') }}
        </button>
        <div v-else></div>

        <div class="flex gap-3 ml-auto">
          <button
            v-if="currentStep === 'upload'"
            type="button"
            @click="handleClose"
            class="h-10 px-4 rounded-2xl border border-zinc-200 dark:border-slate-600 bg-white dark:bg-card text-sm font-medium text-foreground hover:bg-zinc-50 dark:hover:bg-slate-800/50 transition-colors"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            v-if="currentStep === 'preview'"
            type="button"
            @click="handleImport"
            :disabled="!previewData || previewData.summary.valid === 0 || isProcessing"
            class="h-10 px-4 rounded-2xl bg-primary dark:bg-primary text-white text-sm font-medium hover:bg-primary-700 dark:hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ t('common.import.validImport', { count: previewData?.summary.valid || 0 }) }}
          </button>
          <button
            v-if="currentStep === 'complete'"
            type="button"
            @click="handleClose"
            class="h-10 px-4 rounded-2xl bg-primary dark:bg-primary text-white text-sm font-medium hover:bg-primary-700 dark:hover:bg-primary/90 transition-colors"
          >
            {{ t('common.buttons.close', 'Close') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
