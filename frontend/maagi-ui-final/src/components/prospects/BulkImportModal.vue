<script setup lang="ts">
import { ref, computed } from 'vue'
import { Transition } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  Upload,
  Download,
  AlertCircle,
  CheckCircle,
  FileText,
  AlertTriangle,
  Loader2,
  CheckCircle2,
  XCircle,
} from 'lucide-vue-next'
import { importApi, type ImportJobStatus } from '@/services/importApi'
import { toast } from '@/utils/toast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import { onMounted, onUnmounted } from 'vue'

const { t } = useTranslation()

interface Props {
  isOpen: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'success'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const currentStep = ref<'upload' | 'preview' | 'importing' | 'complete'>('upload')
const selectedFile = ref<File | null>(null)
const isProcessing = ref(false)
const isValidating = ref(false)
const importJobId = ref<string | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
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

// Preview data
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

const canProceed = computed(() => selectedFile.value !== null && !isProcessing.value)

function handleClose() {
  if (!isProcessing.value) {
    resetModal()
    emit('close')
  }
}

function resetModal() {
  currentStep.value = 'upload'
  selectedFile.value = null
  isProcessing.value = false
  isValidating.value = false
  importJobId.value = null
  importStatus.value = null
  previewData.value = null
}

async function downloadTemplate() {
  try {
    const blob = await importApi.downloadTemplate('prospects')
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'prospect-import-template.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error({
      key: 'toasts.prospect.templateDownloadFailed',
      fallback: 'Failed to download template',
    }, { timeout: 3000 })
  }
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (!file) return

  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: 'toasts.prospect.invalidFile',
      fallback: 'Please select a CSV file',
    }, { timeout: 3000 })
    return
  }

  selectedFile.value = file
  // Automatically parse and validate when file is selected
  await parseAndValidateCSV(file)
}

async function parseAndValidateCSV(file: File) {
  isValidating.value = true

  try {
    const text = await file.text()
    // Split by newlines but keep empty lines for now (we'll filter them later)
    const lines = text.split(/\r?\n/)

    if (lines.length < 2) {
      throw new Error('CSV file must have at least a header row and one data row')
    }

    // Parse headers - normalize by trimming and removing quotes, and convert to lowercase for matching
    const firstLine = lines[0]
    if (!firstLine) {
      throw new Error('CSV file is empty')
    }
    const rawHeaders = firstLine.split(',').map(h => h.trim().replace(/^"|"$/g, ''))
    const headers = rawHeaders.map(h => h.toLowerCase().trim())

    // Create a mapping from normalized headers to original headers for display
    const headerMap: Record<string, string> = {}
    rawHeaders.forEach((orig, idx) => {
      const headerKey = headers[idx]
      if (headerKey) {
        headerMap[headerKey] = orig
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
      // Skip completely empty lines
      if (!line || !line.trim()) continue

      // Parse CSV row (handling quoted values properly)
      const values: string[] = []
      let current = ''
      let inQuotes = false

      for (let j = 0; j < line.length; j++) {
        const char = line[j]
        if (char === '"') {
          // Handle escaped quotes ("")
          if (j + 1 < line.length && line[j + 1] === '"') {
            current += '"'
            j++ // Skip next quote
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
      // Add the last value
      values.push(current.trim())

      // Check if this is an empty row (all values are empty)
      const isEmptyRow = values.every(v => !v.trim().replace(/^"|"$/g, ''))
      if (isEmptyRow) continue

      // Map values to headers (using normalized lowercase headers)
      const rowData: Record<string, string> = {}
      headers.forEach((header, index) => {
        const value = values[index]?.replace(/^"|"$/g, '').trim() || ''
        // Store with original header name for display, but also support lowercase lookup
        rowData[header] = value
        // Also store with original header name if different
        if (headerMap[header] && headerMap[header] !== header) {
          rowData[headerMap[header]] = value
        }
      })

      // Validate row (validation expects lowercase field names)
      const validation = validateRow(rowData, i + 1) // +1 because row numbers are 1-based

      rows.push({
        rowNumber: i + 1, // +1 for 1-based row numbers
        data: rowData,
        isValid: validation.isValid,
        errors: validation.errors,
      })
    }

    if (rows.length === 0) {
      throw new Error('No valid rows found in the CSV file. Please ensure the file contains data rows with at least email, first_name, and last_name.')
    }

    // Calculate summary
    const valid = rows.filter(r => r.isValid).length
    const invalid = rows.filter(r => !r.isValid).length

    previewData.value = {
      headers: rawHeaders, // Use original headers for display
      rows,
      summary: {
        total: rows.length,
        valid,
        invalid,
      },
    }

    // Move to preview step
    currentStep.value = 'preview'
  } catch (error: any) {
    console.error('Failed to parse CSV:', error)
    toast.error({
      key: 'toasts.prospect.parseFailed',
      fallback: error.message || 'Failed to parse CSV file',
    }, { timeout: 5000 })
  } finally {
    isValidating.value = false
  }
}

function validateRow(rowData: Record<string, string>, rowNumber: number): {
  isValid: boolean
  errors: Array<{ field: string; message: string }>
} {
  const errors: Array<{ field: string; message: string }> = []

  // Normalize field names (case-insensitive lookup)
  const getField = (name: string): string => {
    const lowerName = name.toLowerCase()
    // Try exact match first
    if (rowData[name]) return String(rowData[name])
    // Try lowercase match
    if (rowData[lowerName]) return String(rowData[lowerName])
    // Try case-insensitive match
    const key = Object.keys(rowData).find(k => k.toLowerCase() === lowerName)
    return key ? String(rowData[key] || '') : ''
  }

  // Required fields - check both original and normalized names
  const email = getField('email') || rowData['Email'] || rowData['EMAIL']
  if (!email || !email.trim()) {
    errors.push({ field: 'email', message: 'Email is required' })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
    errors.push({ field: 'email', message: 'Invalid email format' })
  }

  const firstName = getField('first_name') || rowData['First Name'] || rowData['first name'] || rowData['First Name']
  if (!firstName || !firstName.trim()) {
    errors.push({ field: 'first_name', message: 'First name is required' })
  }

  const lastName = getField('last_name') || rowData['Last Name'] || rowData['last name'] || rowData['Last Name']
  if (!lastName || !lastName.trim()) {
    errors.push({ field: 'last_name', message: 'Last name is required' })
  }

  // Optional field validations
  const source = getField('source') || rowData['Source']
  if (source && source.trim()) {
    const allowedSources = ['website', 'agent', 'referral', 'walk_in', 'social_media', 'advertisement', 'unknown']
    if (!allowedSources.includes(source.toLowerCase().trim())) {
      errors.push({ field: 'source', message: `Source must be one of: ${allowedSources.join(', ')}` })
    }
  }

  return {
    isValid: errors.length === 0,
    errors,
  }
}

async function handleImport() {
  if (!selectedFile.value) return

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
      'prospects',
      {
        skipDuplicates: true,
        continueOnError: true,
        validateOnly: false,
      }
    )

    // Extract job ID from response
    const jobId = createResponse.data?.job?.id || createResponse.id || (createResponse as any).job?.id
    if (!jobId) {
      throw new Error('Failed to get job ID from import response')
    }

    importJobId.value = jobId

    // Get initial job data from create response
    const initialJob = createResponse.data?.job || (createResponse as any).job
    if (initialJob) {
      const progress = initialJob.total_rows > 0
        ? Math.round((initialJob.processed_records || 0) / initialJob.total_rows * 100)
        : 0

      importStatus.value = {
        status: initialJob.status as ImportJobStatus,
        progress,
        total_rows: initialJob.total_rows || 0,
        processed_rows: initialJob.processed_records || 0,
        successful_rows: initialJob.successful_records || 0,
        failed_rows: initialJob.failed_records || 0,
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
        currentStep.value = 'complete'
        isProcessing.value = false

        if (update.new_status === 'completed') {
          emit('success')
          toast.success({
            key: 'toasts.prospect.importComplete',
            fallback: `Successfully imported ${update.successful_records || update.success_count || 0} prospects`,
          })
        } else if (update.new_status === 'failed') {
          toast.error({
            key: 'toasts.prospect.importFailed',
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
  } catch (error: any) {
    console.error('Bulk import failed:', error)
    toast.error({
      key: 'toasts.prospect.importFailed',
      fallback: error?.message || 'Failed to import prospects',
    }, { timeout: 5000 })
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
    importJobId.value = null
    importStatus.value = null
  }
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4"
    @click.self="handleClose"
  >
    <div class="bg-card border border-zinc-200/60 rounded-2xl max-w-5xl w-full max-h-[90vh] overflow-y-auto">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-border">
        <h2 class="text-xl font-bold text-foreground">{{ t('prospects.bulkImport.title', 'Bulk Import Prospects') }}</h2>
        <button
          @click="handleClose"
          :disabled="isProcessing"
          class="p-2 rounded-md hover:bg-accent transition-colors disabled:opacity-50"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Content -->
      <div class="p-6">
        <!-- Upload Step -->
        <div v-if="currentStep === 'upload'">
          <div class="mb-6">
            <p class="text-sm text-muted-foreground mb-4">
              {{ t('prospects.bulkImport.uploadDescription', 'Upload a CSV file to import prospects in bulk. The file will be validated before import.') }}
            </p>
            <button
              @click="downloadTemplate"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium mb-4"
            >
              <Download class="w-4 h-4" />
              {{ t('common.import.downloadTemplate', 'Download Template') }}
            </button>
          </div>

          <div
            class="border-2 border-dashed border-border rounded-2xl p-8 text-center hover:border-primary transition-colors cursor-pointer"
            @click="fileInput?.click()"
          >
            <input
              ref="fileInput"
              type="file"
              accept=".csv"
              class="hidden"
              @change="handleFileSelect"
            />
            <Upload v-if="!isValidating" class="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <Loader2 v-else class="w-12 h-12 text-primary mx-auto mb-4 animate-spin" />
            <p class="text-sm font-medium text-foreground mb-2">
              {{ isValidating ? t('common.import.validatingFile', 'Validating file...') : selectedFile ? selectedFile.name : t('common.import.clickToUploadCsv', 'Click to upload CSV file') }}
            </p>
            <p class="text-xs text-muted-foreground">{{ t('common.import.csvFilesOnly', 'CSV files only') }}</p>
          </div>
        </div>

        <!-- Preview Step -->
        <div v-if="currentStep === 'preview' && previewData">
          <div class="mb-6">
            <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('common.import.previewValidation', 'Preview & Validation') }}</h3>
            <p class="text-sm text-muted-foreground mb-4">
              {{ t('common.import.previewValidationHint', 'Review the data below. Invalid rows are highlighted and will be skipped during import.') }}
            </p>

            <!-- Summary Stats -->
            <div class="grid grid-cols-3 gap-4 mb-6">
              <div class="bg-muted/50 rounded-2xl p-4 border border-border">
                <div class="text-2xl font-bold text-foreground">{{ previewData.summary.total }}</div>
                <div class="text-sm text-muted-foreground">{{ t('common.import.totalRows', 'Total Rows') }}</div>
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
            <div class="border border-border rounded-2xl overflow-hidden max-h-[400px] overflow-y-auto">
              <table class="w-full text-sm">
                <thead class="bg-muted sticky top-0">
                  <tr>
                    <th class="px-4 py-3 text-left font-semibold text-foreground border-b border-border">{{ t('common.import.row', 'Row') }}</th>
                    <th class="px-4 py-3 text-left font-semibold text-foreground border-b border-border">{{ t('common.status', 'Status') }}</th>
                    <th
                      v-for="header in previewData.headers"
                      :key="header"
                      class="px-4 py-3 text-left font-semibold text-foreground border-b border-border"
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
                      'border-b border-border',
                      row.isValid ? 'bg-background' : 'bg-red-50 dark:bg-red-900/10',
                    ]"
                  >
                    <td class="px-4 py-3 text-muted-foreground font-medium">{{ row.rowNumber }}</td>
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
                      class="px-4 py-3 text-foreground"
                    >
                      {{ row.data[header] || '-' }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Importing Step -->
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

        <!-- Complete Step -->
        <Transition name="fade-slide" appear>
          <div v-if="currentStep === 'complete'" class="text-center">
            <div v-if="importStatus?.status === 'completed'" class="mb-6">
              <Transition name="zoom" appear>
                <CheckCircle class="w-16 h-16 text-primary dark:text-primary-400 mx-auto mb-4" />
              </Transition>
              <Transition name="fade-slide" appear>
                <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('common.import.importCompleted', 'Import Completed!') }}</h3>
              </Transition>
              <Transition name="fade-slide" appear>
                <p class="text-sm text-muted-foreground mb-4">
                  {{ t('prospects.bulkImport.successMessage', { count: importStatus?.successful_rows }) }}
                </p>
              </Transition>
              <Transition name="fade-slide" appear>
                <div v-if="importStatus && importStatus.failed_rows > 0" class="mt-4">
                  <AlertTriangle class="w-8 h-8 text-amber-600 dark:text-amber-400 mx-auto mb-2" />
                  <p class="text-sm text-muted-foreground">
                    {{ t('common.import.rowsSkipped', { count: importStatus.failed_rows }) }}
                  </p>
                </div>
              </Transition>
            </div>

            <div v-else class="mb-6">
              <Transition name="zoom" appear>
                <AlertCircle class="w-16 h-16 text-red-600 dark:text-red-400 mx-auto mb-4" />
              </Transition>
              <Transition name="fade-slide" appear>
                <h3 class="text-lg font-semibold text-foreground mb-2">{{ t('common.import.importFailed', 'Import Failed') }}</h3>
              </Transition>
              <Transition name="fade-slide" appear>
                <p class="text-sm text-muted-foreground">
                  {{ t('common.import.importFailedMessage', 'The import process encountered an error. Please try again.') }}
                </p>
              </Transition>
            </div>
          </div>
        </Transition>
      </div>

      <!-- Footer -->
      <div class="flex justify-between items-center gap-3 p-6 border-t border-border">
        <button
          v-if="currentStep === 'preview'"
          @click="handleBack"
          class="px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium"
        >
          {{ t('common.buttons.back', 'Back') }}
        </button>
        <div class="flex gap-3 ml-auto">
          <button
            v-if="currentStep === 'upload'"
            @click="handleClose"
            class="px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            v-if="currentStep === 'preview'"
            @click="handleImport"
            :disabled="!previewData || previewData.summary.valid === 0 || isProcessing"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ t('common.import.validImport', { count: previewData?.summary.valid || 0 }) }}
          </button>
          <button
            v-if="currentStep === 'complete'"
            @click="handleClose"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
          >
            {{ t('common.buttons.close', 'Close') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.5s ease-out;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(1rem);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-1rem);
}

.zoom-enter-active,
.zoom-leave-active {
  transition: all 0.7s ease-out;
}

.zoom-enter-from {
  opacity: 0;
  transform: scale(0.5);
}

.zoom-leave-to {
  opacity: 0;
  transform: scale(0.5);
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
</style>

