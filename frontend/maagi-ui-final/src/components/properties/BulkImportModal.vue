<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  X,
  Upload,
  Download,
  CheckCircle,
  Loader2,
  AlertCircle,
  FileText,
  AlertTriangle,
} from 'lucide-vue-next'
import { importApi, type ImportJobStatus } from '@/services/importApi'
import type { BulkPropertyImportRow } from '@/types/property'
import { toast } from '@/utils/toast'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'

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

// Legacy fields for compatibility (will be populated from previewData)
const validRows = computed(() => {
  if (!previewData.value) return []
  return previewData.value.rows
    .filter(r => r.isValid)
    .map(r => {
      // Convert to BulkPropertyImportRow format
      const row: unknown = {
        ...r.data,
        row_number: r.rowNumber,
      }
      return row as BulkPropertyImportRow
    })
})
const invalidRows = computed(() => {
  if (!previewData.value) return []
  return previewData.value.rows
    .filter(r => !r.isValid)
    .map(r => ({
      row: r.rowNumber,
      data: r.data,
      errors: r.errors.map(e => e.message),
    }))
})
const errorMessage = ref('')
const parseErrors = ref<Array<{ line: number; error: string }>>([])
const importResult = ref<{
  successful: number
  failed: number
  errors: Array<{ row: number; title: string; error: string }>
} | null>(null)

// WebSocket for real-time updates
const { connect, subscribe, isConnected } = useBulkImportRealtime()
let unsubscribe: (() => void) | null = null

const canProceed = computed(() => validRows.value.length > 0 && !isProcessing.value)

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
  errorMessage.value = ''
  isProcessing.value = false
  isValidating.value = false
}

async function downloadTemplate() {
  try {
    const blob = await importApi.downloadTemplate('properties')
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'property-import-template.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to download template:', error)
    toast.error({
      key: 'properties.bulkImport.templateDownloadFailed',
      fallback: 'Failed to download template',
    })
  }
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (!file) return

  if (!file.name.endsWith('.csv')) {
    toast.error({
      key: 'toasts.property.invalidFile',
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
  errorMessage.value = ''

  try {
    const text = await file.text()
    const lines = text.split(/\r?\n/)

    if (lines.length < 2) {
      throw new Error('CSV file must have at least a header row and one data row')
    }

    // Parse headers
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
        const value = values[index]?.replace(/^"|"$/g, '').trim() || ''
        rowData[header] = value
        if (headerMap[header] && headerMap[header] !== header) {
          rowData[headerMap[header]] = value
        }
      })

      // Validate row
      const validation = validatePropertyRowForPreview(rowData)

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
    const msg = error instanceof Error ? error.message : 'Failed to parse CSV file'
    errorMessage.value = msg
    toast.error({
      key: 'toasts.property.parseFailed',
      fallback: msg,
    }, { timeout: 5000 })
  } finally {
    isValidating.value = false
  }
}

function validatePropertyRowForPreview(rowData: Record<string, string>): {
  isValid: boolean
  errors: Array<{ field: string; message: string }>
} {
  const errors: Array<{ field: string; message: string }> = []

  // Normalize field names (case-insensitive lookup)
  const getField = (name: string): string => {
    const lowerName = name.toLowerCase()
    if (rowData[name]) return String(rowData[name])
    if (rowData[lowerName]) return String(rowData[lowerName])
    const key = Object.keys(rowData).find(k => k.toLowerCase() === lowerName)
    return key ? String(rowData[key] || '') : ''
  }

  // Required fields
  const title = getField('title')
  if (!title || !title.trim()) {
    errors.push({ field: 'title', message: 'Title is required' })
  }

  const propertyType = getField('property_type')
  if (!propertyType || !propertyType.trim()) {
    errors.push({ field: 'property_type', message: 'Property type is required' })
  } else {
    const validTypes = ['residential', 'apartment', 'house', 'commercial', 'land', 'office', 'warehouse', 'retail']
    if (!validTypes.includes(propertyType.toLowerCase().trim())) {
      errors.push({ field: 'property_type', message: `Property type must be one of: ${validTypes.join(', ')}` })
    }
  }

  const addressStreet = getField('address_street')
  if (!addressStreet || !addressStreet.trim()) {
    errors.push({ field: 'address_street', message: 'Address street is required' })
  }

  const addressCity = getField('address_city')
  if (!addressCity || !addressCity.trim()) {
    errors.push({ field: 'address_city', message: 'Address city is required' })
  }

  const totalArea = getField('total_area')
  if (!totalArea || !totalArea.trim()) {
    errors.push({ field: 'total_area', message: 'Total area is required' })
  }

  const ownerEmail = getField('owner_email')
  if (!ownerEmail || !ownerEmail.trim()) {
    errors.push({ field: 'owner_email', message: 'Owner email is required' })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(ownerEmail.trim())) {
    errors.push({ field: 'owner_email', message: 'Invalid email format' })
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
      'properties',
      {
        skipDuplicates: true,
        continueOnError: true,
        validateOnly: false,
      }
    )

    // Extract job ID from response
    const jobId = createResponse.data?.job?.id || createResponse.id || (createResponse as { job?: { id: string } }).job?.id
    if (!jobId) {
      throw new Error('Failed to get job ID from import response')
    }

    importJobId.value = jobId

    // Get initial job data from create response
    const initialJob = createResponse.data?.job || (createResponse as { job?: { id: string } }).job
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
            key: 'properties.bulkImport.importComplete',
            fallback: `Successfully imported ${update.successful_records || update.success_count || 0} properties`,
          })
        } else if (update.new_status === 'failed') {
          toast.error({
            key: 'properties.bulkImport.importFailed',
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
    console.error('Bulk import failed:', (error as Error).message)
    importResult.value = {
      successful: 0,
      failed: previewData.value?.rows.length || 0,
      errors: [
        {
          row: 0,
          title: '',
          error: (error as Error).message || (error as { response?: { data?: { message: string } } }).response?.data?.message || 'Import failed',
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
    importJobId.value = null
    importStatus.value = null
  }
}
</script>

<template>
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        @click.self="handleClose"
      >
        <div
          class="bg-card border border-zinc-200/60 rounded-2xl shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col"
        >
          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-border">
            <h2 class="text-xl font-semibold text-foreground">
              {{ t('features.properties.bulkImport.title') }}
            </h2>
            <button @click="handleClose" class="text-muted-foreground hover:text-foreground transition-colors">
              <X class="w-6 h-6" />
            </button>
          </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <!-- Step 1: Upload (same layout as owners) -->
        <div v-if="currentStep === 'upload'" class="text-center">
          <Upload class="w-16 h-16 text-zinc-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-zinc-900 dark:text-zinc-100 mb-2">
            {{ t('features.properties.bulkImport.uploadCSV') }}
          </h3>
          <p class="text-sm text-zinc-600 dark:text-zinc-400 mb-6">
            {{ t('features.properties.bulkImport.uploadDescription') }}
          </p>

          <!-- Download Template Button -->
          <button
            @click="downloadTemplate"
            class="inline-flex items-center px-4 py-2 mb-6 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
          >
            <Download class="w-4 h-4 mr-2" />
            {{ t('features.properties.bulkImport.downloadTemplate') }}
          </button>

          <!-- File Upload Area -->
          <div class="border-2 border-dashed border-border rounded-2xl p-8 hover:border-primary transition-colors">
            <input
              ref="fileInput"
              type="file"
              accept=".csv"
              class="hidden"
              id="csv-upload-properties"
              @change="handleFileSelect"
            />
            <label
              for="csv-upload-properties"
              class="cursor-pointer inline-flex items-center px-6 py-3 text-sm font-medium text-primary-foreground bg-primary rounded-2xl hover:bg-primary/90 transition-colors"
            >
              <FileText class="w-5 h-5 mr-2" />
              {{ t('features.properties.bulkImport.selectFile') }}
            </label>
            <p v-if="selectedFile" class="mt-4 text-sm text-muted-foreground">
              {{ selectedFile.name }}
            </p>
          </div>

          <!-- Error Message -->
          <div v-if="errorMessage" class="mt-4 p-4 bg-card border border-zinc-200/60 rounded-2xl">
            <div class="flex items-start">
              <AlertCircle class="w-5 h-5 text-muted-foreground mt-0.5 mr-3 shrink-0" />
              <p class="text-sm text-foreground">{{ errorMessage }}</p>
            </div>
          </div>
        </div>

        <!-- Step 2: Preview (same layout as owners) -->
        <div v-if="currentStep === 'preview' && previewData" class="mb-6">
          <h3 class="text-lg font-medium text-foreground mb-4">
            {{ t('features.properties.bulkImport.preview') }}
          </h3>

          <!-- Summary Cards - same as owners (green + red) -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <div class="bg-primary-50 dark:bg-primary-700/20 border border-primary-200 dark:border-primary-800 rounded-2xl p-5">
              <div class="flex items-center gap-3">
                <div class="shrink-0">
                  <CheckCircle class="w-10 h-10 text-primary dark:text-primary-400" />
                </div>
                <div>
                  <p class="text-sm font-medium text-primary-700 dark:text-primary-100 mb-1">
                    {{ t('features.properties.bulkImport.validRows') }}
                  </p>
                  <p class="text-3xl font-bold text-primary-700 dark:text-primary-300">{{ validRows.length }}</p>
                </div>
              </div>
            </div>

            <div
              v-if="invalidRows.length > 0"
              class="bg-red-50 dark:bg-red-950/20 border border-red-200 dark:border-red-800 rounded-2xl p-5"
            >
              <div class="flex items-center gap-3">
                <div class="shrink-0">
                  <AlertCircle class="w-10 h-10 text-red-600 dark:text-red-400" />
                </div>
                <div>
                  <p class="text-sm font-medium text-red-900 dark:text-red-100 mb-1">
                    {{ t('features.properties.bulkImport.invalidRows') }}
                  </p>
                  <p class="text-3xl font-bold text-red-700 dark:text-red-300">{{ invalidRows.length }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Valid Rows Table - Ready to Import -->
          <div v-if="validRows.length > 0" class="mb-6">
            <h4 class="text-sm font-medium text-foreground mb-3">
              {{ t('features.properties.bulkImport.readyToImport') }}
            </h4>
            <div class="border border-zinc-200/60 rounded-2xl overflow-hidden">
              <div class="overflow-x-auto max-h-64">
                <table class="min-w-full divide-y divide-border">
                  <thead class="bg-muted/50">
                    <tr>
                      <th
                        v-for="header in previewData.headers"
                        :key="header"
                        class="px-4 py-2 text-left text-xs font-medium text-muted-foreground uppercase"
                      >
                        {{ header }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-card divide-y divide-border">
                    <tr
                      v-for="(row, index) in validRows"
                      :key="(row as unknown as { row_number?: number }).row_number ?? index"
                      class="hover:bg-accent/50"
                    >
                      <td
                        v-for="header in previewData.headers"
                        :key="header"
                        class="px-4 py-2 text-sm text-muted-foreground"
                        :class="{ 'font-medium text-foreground': header === previewData.headers[0] }"
                      >
                        {{ (row as unknown as Record<string, string>)[header] || '-' }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- Invalid Rows - same as owners -->
          <div v-if="invalidRows.length > 0" class="mb-6">
            <div class="flex items-center gap-2 mb-4">
              <AlertCircle class="w-5 h-5 text-red-600 dark:text-red-400" />
              <h4 class="text-base font-semibold text-foreground">
                {{ t('features.properties.bulkImport.invalidRowsDetail') }}
              </h4>
            </div>
            <div class="space-y-3">
              <div
                v-for="invalid in invalidRows"
                :key="invalid.row"
                class="bg-red-50 dark:bg-red-950/20 border border-red-200 dark:border-red-800 rounded-2xl p-4"
              >
                <p class="text-sm font-semibold text-red-900 dark:text-red-100 mb-2">
                  Row {{ invalid.row }}: {{
                    previewData.headers[0] ? (invalid.data as Record<string, string>)[previewData.headers[0]] || 'No identifier' : 'No identifier'
                  }}
                </p>
                <ul class="space-y-1">
                  <li
                    v-for="(error, idx) in invalid.errors"
                    :key="idx"
                    class="text-sm text-red-700 dark:text-red-300 flex items-start gap-2"
                  >
                    <span class="text-red-500 mt-1">•</span>
                    <span>{{ error }}</span>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <!-- Parse Errors -->
          <div v-if="parseErrors.length > 0" class="mb-6">
            <h4 class="text-sm font-medium text-foreground mb-3 flex items-center gap-2">
              <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400" />
              {{ t('features.properties.bulkImport.fileErrors') }}
            </h4>
            <div class="space-y-2">
              <div
                v-for="err in parseErrors"
                :key="err.line"
                class="bg-card border border-zinc-200/60 rounded-2xl p-3"
              >
                <p class="text-sm text-muted-foreground">
                  {{ t('features.properties.bulkImport.row') }} {{ err.line }}: {{ err.error }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 3: Importing (same layout as owners) -->
        <div v-if="currentStep === 'importing'" class="text-center py-12">
          <Loader2 class="w-16 h-16 text-primary-600 mx-auto mb-4 animate-spin" />
          <h3 class="text-lg font-medium text-foreground mb-2">
            {{ t('features.properties.bulkImport.importing') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-4">
            {{ t('features.properties.bulkImport.importingDescription') }}
          </p>
          <div v-if="importStatus" class="mt-6 space-y-4">
            <div>
              <div class="flex justify-between text-sm mb-2">
                <span class="text-muted-foreground">Progress</span>
                <span class="text-foreground font-medium">
                  <template v-if="importStatus.total_rows > 0">
                    {{ importStatus.processed_rows }} / {{ importStatus.total_rows }} rows
                  </template>
                  <template v-else>
                    Initializing...
                  </template>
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
                <span class="text-muted-foreground">Successful:</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.successful_rows || 0 }}
                </span>
              </div>
              <div>
                <span class="text-muted-foreground">Failed:</span>
                <span class="ml-2 text-foreground font-medium">
                  {{ importStatus.failed_rows || 0 }}
                </span>
              </div>
            </div>

            <div class="text-sm">
              <span class="text-muted-foreground">Status:</span>
              <span class="ml-2 text-foreground font-medium capitalize">
                {{ importStatus.status || 'pending' }}
              </span>
            </div>
          </div>
          <div v-else class="text-center py-8">
            <Loader2 class="w-8 h-8 text-primary-600 mx-auto mb-2 animate-spin" />
            <p class="text-sm text-muted-foreground">Starting import...</p>
          </div>
        </div>

        <!-- Step 4: Complete (same layout as owners) -->
        <Transition name="fade-slide" appear>
          <div v-if="currentStep === 'complete' && importResult" class="text-center py-8">
            <Transition name="zoom" appear>
              <CheckCircle class="w-16 h-16 text-primary dark:text-primary-400 mx-auto mb-4" />
            </Transition>
            <Transition name="fade-slide" appear>
              <h3 class="text-lg font-medium text-foreground mb-2">
                {{ t('features.properties.bulkImport.importComplete') }}
              </h3>
            </Transition>

            <div class="mt-6 space-y-4">
              <Transition name="slide-left" appear>
                <div class="bg-card border border-zinc-200/60 rounded-2xl p-4">
                  <p class="text-sm text-foreground">
                    <span class="font-medium">{{ importResult.successful }}</span>
                    {{ t('features.properties.bulkImport.successfulImports') }}
                  </p>
                </div>
              </Transition>

              <Transition name="slide-right" appear>
                <div
                  v-if="importResult.failed > 0"
                  class="bg-card border border-zinc-200/60 rounded-2xl p-4"
                >
                  <p class="text-sm text-foreground mb-2">
                    <span class="font-medium">{{ importResult.failed }}</span>
                    {{ t('features.properties.bulkImport.failedImports') }}
                  </p>
                  <ul class="text-xs text-muted-foreground text-left list-disc list-inside">
                    <li
                      v-for="(error, idx) in importResult.errors"
                      :key="idx"
                      class="opacity-0 animate-[fadeIn_0.3s_ease-in-out_forwards]"
                      :style="{ animationDelay: `${(idx + 1) * 100}ms` }"
                    >
                      {{ t('features.properties.bulkImport.row') }} {{ error.row }}: {{ error.error }}
                    </li>
                  </ul>
                </div>
              </Transition>
            </div>
          </div>
        </Transition>
      </div>

      <!-- Footer (same as owners) -->
      <div class="flex items-center justify-between px-6 py-4 border-t border-border bg-muted/50">
        <button
          v-if="currentStep === 'preview'"
          @click="handleBack"
          class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
        >
          {{ t('common.buttons.back') }}
        </button>
        <div v-else></div>

        <div class="flex items-center gap-3">
          <button
            @click="handleClose"
            class="px-4 py-2 text-sm font-medium text-foreground bg-card border border-zinc-200/60 rounded-2xl hover:bg-accent transition-colors"
          >
            {{ currentStep === 'complete' ? t('common.buttons.close') : t('common.buttons.cancel') }}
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
            {{ t('features.properties.bulkImport.import') }} ({{ validRows.length }})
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

.slide-left-enter-active,
.slide-left-leave-active {
  transition: all 0.5s ease-out;
}

.slide-left-enter-from {
  opacity: 0;
  transform: translateX(-2rem);
}

.slide-left-leave-to {
  opacity: 0;
  transform: translateX(-2rem);
}

.slide-right-enter-active,
.slide-right-leave-active {
  transition: all 0.5s ease-out;
}

.slide-right-enter-from {
  opacity: 0;
  transform: translateX(2rem);
}

.slide-right-leave-to {
  opacity: 0;
  transform: translateX(2rem);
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
